package expo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestChunkingAndSendPush(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/push/send" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatalf("missing bearer token")
		}
		var msgs []PushMessage
		if err := json.NewDecoder(r.Body).Decode(&msgs); err != nil {
			t.Fatalf("decode req: %v", err)
		}
		if len(msgs) > 100 {
			t.Fatalf("chunk exceeded 100: %d", len(msgs))
		}
		calls.Add(1)
		tickets := make([]PushTicket, len(msgs))
		for i := range msgs {
			tickets[i] = PushTicket{Status: "ok", ID: fmt.Sprintf("t-%d-%d", calls.Load(), i)}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": tickets})
	}))
	defer srv.Close()

	client := NewClient(srv.URL, "test-token", 5*time.Second, 100)
	msgs := make([]PushMessage, 250)
	for i := range msgs {
		msgs[i] = PushMessage{To: fmt.Sprintf("ExponentPushToken[%d]", i), Title: "Hi"}
	}
	chunks := client.ChunkMessages(msgs)
	if len(chunks) != 3 || len(chunks[0]) != 100 || len(chunks[1]) != 100 || len(chunks[2]) != 50 {
		t.Fatalf("unexpected chunks: %d", len(chunks))
	}
	for _, ch := range chunks {
		tickets, err := client.SendChunk(context.Background(), ch)
		if err != nil {
			t.Fatalf("SendChunk: %v", err)
		}
		if len(tickets) != len(ch) {
			t.Fatalf("tickets len mismatch: %d != %d", len(tickets), len(ch))
		}
	}
	if calls.Load() != 3 {
		t.Fatalf("expected 3 HTTP calls, got %d", calls.Load())
	}
}

func TestExpoErrorClassificationAndTimeout(t *testing.T) {
	// 429 / 503 -> TransientError; 401 -> ErrInvalidCredentials; timeout -> TransientError.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/429/push/send":
			w.WriteHeader(http.StatusTooManyRequests)
		case "/503/push/send":
			w.WriteHeader(http.StatusServiceUnavailable)
		case "/401/push/send":
			w.WriteHeader(http.StatusUnauthorized)
		case "/slow/push/send":
			time.Sleep(150 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		case "/receipts/push/getReceipts":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]PushReceipt{
					"t1": {Status: "ok"},
					"t2": {Status: "error", Details: &TicketDetails{Error: "DeviceNotRegistered"}},
				},
			})
		}
	}))
	defer srv.Close()

	ctx := context.Background()
	for _, prefix := range []string{"/429", "/503"} {
		c := NewClient(srv.URL+prefix, "tok", 2*time.Second, 100)
		_, err := c.SendChunk(ctx, []PushMessage{{To: "ExponentPushToken[1]"}})
		var tr *TransientError
		if !errors.As(err, &tr) {
			t.Fatalf("%s expected TransientError, got %v", prefix, err)
		}
	}

	c401 := NewClient(srv.URL+"/401", "tok", 2*time.Second, 100)
	if _, err := c401.SendChunk(ctx, []PushMessage{{To: "ExponentPushToken[1]"}}); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	cSlow := NewClient(srv.URL+"/slow", "tok", 30*time.Millisecond, 100)
	_, err := cSlow.SendChunk(ctx, []PushMessage{{To: "ExponentPushToken[1]"}})
	var tr *TransientError
	if !errors.As(err, &tr) {
		t.Fatalf("expected TransientError on timeout, got %v", err)
	}

	cRec := NewClient(srv.URL+"/receipts", "tok", 2*time.Second, 100)
	receipts, err := cRec.GetReceipts(ctx, []string{"t1", "t2", "t3"})
	if err != nil {
		t.Fatalf("GetReceipts: %v", err)
	}
	if receipts["t1"].Status != "ok" || receipts["t2"].Details.Error != "DeviceNotRegistered" {
		t.Fatalf("unexpected receipts: %+v", receipts)
	}
	if _, ok := receipts["t3"]; ok {
		t.Fatalf("expected missing pending receipt t3")
	}
}
