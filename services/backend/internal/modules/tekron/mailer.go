package tekron

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nst-sdc/nst--events/services/backend/internal/config"
	"github.com/nst-sdc/nst--events/services/backend/internal/database"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
)

const (
	welcomeSubject = "Complete your Tekron 3.0 profile"
	signInSubject  = "Your Tekron 3.0 sign-in link"

	smtpDialTimeout = 2 * time.Second
	smtpSendTimeout = 10 * time.Second
	queuePollEvery  = 30 * time.Second
)

// Edit the files in templates/ to change email copy. Placeholders: {{name}} and {{onboarding_link}}
// in tekron_welcome, {{sign_in_link}} in tekron_sign_in.
//
//go:embed templates/*
var templates embed.FS

// Mailer sends Tekron emails over SMTP. Outside production it prints them to the console when no SMTP
// server (such as Mailpit) is reachable.
type Mailer struct {
	pool            *database.AppPool
	logger          *slog.Logger
	webAppURL       string
	addr            string
	from            *mail.Address
	consoleFallback bool
	console         io.Writer
	wake            chan struct{}
}

// NewMailer constructs a Mailer from validated config.
func NewMailer(pool *database.AppPool, cfg config.Config, logger *slog.Logger) *Mailer {
	return &Mailer{
		pool:            pool,
		logger:          logger,
		webAppURL:       cfg.WebAppURL,
		addr:            cfg.SMTPAddr,
		from:            cfg.SMTPFrom,
		consoleFallback: cfg.NodeEnv != "production",
		console:         os.Stdout,
		wake:            make(chan struct{}, 1),
	}
}

// Notify wakes the queue loop after new emails are committed.
func (m *Mailer) Notify() {
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

// Run sends queued emails until ctx ends. The poll also picks up rows left queued by a restart.
func (m *Mailer) Run(ctx context.Context) {
	ticker := time.NewTicker(queuePollEvery)
	defer ticker.Stop()
	for {
		for {
			more, err := m.sendNext(ctx)
			if err != nil && ctx.Err() == nil {
				m.logger.ErrorContext(ctx, "tekron_email_queue_failed", slog.String("error", err.Error()))
			}
			if err != nil || !more {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-m.wake:
		case <-ticker.C:
		}
	}
}

// sendNext sends one queued welcome email. The row stays locked while sending so two API replicas
// never send the same message.
func (m *Mailer) sendNext(ctx context.Context) (bool, error) {
	found := false
	err := database.WithSystemTx(ctx, m.pool, func(tx pgx.Tx, _ *sqlc.Queries) error {
		var id, email string
		var name *string
		qErr := tx.QueryRow(ctx, `
			SELECT id, recipient_email, recipient_name FROM tekron_email_logs
			WHERE status = 'queued'
			ORDER BY created_at
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		`).Scan(&id, &email, &name)
		if errors.Is(qErr, pgx.ErrNoRows) {
			return nil
		}
		if qErr != nil {
			return qErr
		}
		found = true

		greeting := "there"
		if name != nil {
			greeting = *name
		}
		text, sendErr := m.sendTemplate(ctx, "tekron_welcome", email, welcomeSubject, map[string]string{
			"{{name}}":            greeting,
			"{{onboarding_link}}": m.webAppURL + "/tekron/login?email=" + url.QueryEscape(email),
		})
		if sendErr != nil {
			m.logger.WarnContext(ctx, "tekron_email_send_failed", slog.String("email_log_id", id), slog.String("error", sendErr.Error()))
			_, xErr := tx.Exec(ctx, `
				UPDATE tekron_email_logs SET status = 'failed', error_message = $2, body_text = $3 WHERE id = $1
			`, id, sendErr.Error(), text)
			return xErr
		}
		_, xErr := tx.Exec(ctx, `
			UPDATE tekron_email_logs SET status = 'sent', sent_at = now(), error_message = NULL, body_text = $2 WHERE id = $1
		`, id, text)
		return xErr
	})
	return found, err
}

func (m *Mailer) sendSignInLink(ctx context.Context, email, link string) error {
	_, err := m.sendTemplate(ctx, "tekron_sign_in", email, signInSubject, map[string]string{"{{sign_in_link}}": link})
	return err
}

// render fills the .txt and .html versions of a template; values are escaped in HTML only.
func render(name string, vars map[string]string) (text, htmlBody string, err error) {
	textSrc, err := templates.ReadFile("templates/" + name + ".txt")
	if err != nil {
		return "", "", err
	}
	htmlSrc, err := templates.ReadFile("templates/" + name + ".html")
	if err != nil {
		return "", "", err
	}
	var plain, escaped []string
	for k, v := range vars {
		plain = append(plain, k, v)
		escaped = append(escaped, k, html.EscapeString(v))
	}
	return strings.NewReplacer(plain...).Replace(string(textSrc)), strings.NewReplacer(escaped...).Replace(string(htmlSrc)), nil
}

func (m *Mailer) sendTemplate(ctx context.Context, template, to, subject string, vars map[string]string) (string, error) {
	text, htmlBody, err := render(template, vars)
	if err != nil {
		return "", err
	}
	if m.addr == "" {
		if !m.consoleFallback {
			return text, errors.New("SMTP_ADDR is not configured")
		}
		return text, m.printToConsole(to, subject, text)
	}
	dialer := net.Dialer{Timeout: smtpDialTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", m.addr)
	if err != nil {
		if !m.consoleFallback {
			return text, fmt.Errorf("connect to SMTP server: %w", err)
		}
		return text, m.printToConsole(to, subject, text)
	}
	defer func() { _ = conn.Close() }()
	msg, err := m.buildMessage(to, subject, text, htmlBody)
	if err != nil {
		return text, err
	}
	return text, m.deliver(conn, to, msg)
}

func (m *Mailer) printToConsole(to, subject, text string) error {
	_, err := fmt.Fprintf(m.console, "\n===== TEKRON EMAIL (no SMTP server, printed instead) =====\nTo: %s\nSubject: %s\n\n%s\n==========================================================\n\n", to, subject, strings.TrimSpace(text))
	return err
}

// shortcut: plain SMTP without TLS or login, add both before pointing SMTP_ADDR at a hosted provider.
func (m *Mailer) deliver(conn net.Conn, to string, msg []byte) error {
	if err := conn.SetDeadline(time.Now().Add(smtpSendTimeout)); err != nil {
		return err
	}
	host, _, _ := net.SplitHostPort(m.addr)
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	if err := c.Mail(m.from.Address); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	wc, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := wc.Write(msg); err != nil {
		return err
	}
	if err := wc.Close(); err != nil {
		return err
	}
	return c.Quit()
}

func (m *Mailer) buildMessage(to, subject, text, htmlBody string) ([]byte, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fmt.Fprintf(&buf, "From: %s\r\nTo: <%s>\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=%s\r\n\r\n",
		m.from.String(), to, subject, time.Now().Format(time.RFC1123Z), mw.Boundary())
	for _, part := range []struct{ contentType, body string }{{"text/plain", text}, {"text/html", htmlBody}} {
		pw, err := mw.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {part.contentType + "; charset=utf-8"},
			"Content-Transfer-Encoding": {"quoted-printable"},
		})
		if err != nil {
			return nil, err
		}
		qw := quotedprintable.NewWriter(pw)
		if _, err := io.WriteString(qw, part.body); err != nil {
			return nil, err
		}
		if err := qw.Close(); err != nil {
			return nil, err
		}
	}
	err := mw.Close()
	return buf.Bytes(), err
}
