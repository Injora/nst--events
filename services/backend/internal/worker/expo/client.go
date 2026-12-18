// Package expo implements a native net/http client for Expo Push API v2 (DEC-12).
package expo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	defaultBaseURL      = "https://exp.host/--/api/v2"
	defaultMaxBatchSize = 100
	defaultTimeout      = 15 * time.Second
)

// ErrInvalidCredentials indicates Expo rejected the access token (401/403).
var ErrInvalidCredentials = errors.New("expo: invalid credentials")

// TransientError indicates a retryable HTTP 429/5xx or transport failure.
type TransientError struct {
	StatusCode int
	Message    string
}

func (e *TransientError) Error() string {
	return fmt.Sprintf("expo transient error (status=%d): %s", e.StatusCode, e.Message)
}

// PushMessage represents a single Expo Push API v2 notification message.
type PushMessage struct {
	To    string         `json:"to"`
	Sound string         `json:"sound,omitempty"`
	Title string         `json:"title,omitempty"`
	Body  string         `json:"body,omitempty"`
	Data  map[string]any `json:"data,omitempty"`
}

// TicketDetails holds optional Expo ticket/receipt error metadata.
type TicketDetails struct {
	Error string `json:"error,omitempty"`
}

// PushTicket represents a single ticket returned by /push/send.
type PushTicket struct {
	Status  string         `json:"status"`
	ID      string         `json:"id,omitempty"`
	Message string         `json:"message,omitempty"`
	Details *TicketDetails `json:"details,omitempty"`
}

// PushReceipt represents a single receipt returned by /push/getReceipts.
type PushReceipt struct {
	Status  string         `json:"status"`
	Message string         `json:"message,omitempty"`
	Details *TicketDetails `json:"details,omitempty"`
}

// Client is a bounded-timeout, connection-reusing Expo Push API v2 client.
type Client struct {
	baseURL      string
	accessToken  string
	maxBatchSize int
	httpClient   *http.Client
}

// NewClient constructs an Expo Push API v2 client.
func NewClient(baseURL, accessToken string, timeout time.Duration, maxBatchSize int) *Client {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = defaultBaseURL
	}
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	if maxBatchSize <= 0 || maxBatchSize > defaultMaxBatchSize {
		maxBatchSize = defaultMaxBatchSize
	}
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
	}
	return &Client{
		baseURL:      strings.TrimRight(baseURL, "/"),
		accessToken:  accessToken,
		maxBatchSize: maxBatchSize,
		httpClient: &http.Client{
			Timeout:   timeout,
			Transport: transport,
		},
	}
}

// SendChunk sends a single chunk (<= maxBatchSize) of push messages to /push/send.
func (c *Client) SendChunk(ctx context.Context, messages []PushMessage) ([]PushTicket, error) {
	if len(messages) == 0 {
		return nil, nil
	}
	var out struct {
		Data []PushTicket `json:"data"`
	}
	if err := c.postJSON(ctx, "/push/send", messages, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// ChunkMessages splits messages into slices of at most maxBatchSize (<= 100).
func (c *Client) ChunkMessages(messages []PushMessage) [][]PushMessage {
	if len(messages) == 0 {
		return nil
	}
	chunks := make([][]PushMessage, 0, (len(messages)+c.maxBatchSize-1)/c.maxBatchSize)
	for i := 0; i < len(messages); i += c.maxBatchSize {
		end := i + c.maxBatchSize
		if end > len(messages) {
			end = len(messages)
		}
		chunks = append(chunks, messages[i:end])
	}
	return chunks
}

// ChunkReceiptIDs splits ticket IDs into slices of at most maxBatchSize (<= 100).
func (c *Client) ChunkReceiptIDs(ids []string) [][]string {
	if len(ids) == 0 {
		return nil
	}
	chunks := make([][]string, 0, (len(ids)+c.maxBatchSize-1)/c.maxBatchSize)
	for i := 0; i < len(ids); i += c.maxBatchSize {
		end := i + c.maxBatchSize
		if end > len(ids) {
			end = len(ids)
		}
		chunks = append(chunks, ids[i:end])
	}
	return chunks
}

// GetReceipts queries /push/getReceipts for a chunk of ticket IDs.
func (c *Client) GetReceipts(ctx context.Context, ticketIDs []string) (map[string]PushReceipt, error) {
	if len(ticketIDs) == 0 {
		return map[string]PushReceipt{}, nil
	}
	reqBody := struct {
		IDs []string `json:"ids"`
	}{IDs: ticketIDs}
	var out struct {
		Data map[string]PushReceipt `json:"data"`
	}
	if err := c.postJSON(ctx, "/push/getReceipts", reqBody, &out); err != nil {
		return nil, err
	}
	if out.Data == nil {
		return map[string]PushReceipt{}, nil
	}
	return out.Data, nil
}

func (c *Client) postJSON(ctx context.Context, path string, payload, dest any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("expo: marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("expo: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.accessToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return &TransientError{Message: err.Error()}
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return &TransientError{StatusCode: resp.StatusCode, Message: err.Error()}
	}

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return ErrInvalidCredentials
	}
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= http.StatusInternalServerError {
		return &TransientError{StatusCode: resp.StatusCode, Message: fmt.Sprintf("HTTP %d", resp.StatusCode)}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("expo: unexpected HTTP %d", resp.StatusCode)
	}

	if err := json.Unmarshal(body, dest); err != nil {
		return fmt.Errorf("expo: decode response: %w", err)
	}
	return nil
}
