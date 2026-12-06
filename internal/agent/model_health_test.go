package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/patflynn/reel-life/internal/events"
	"github.com/patflynn/reel-life/internal/modelstatus"
)

func TestModelFailuresAreSafeAndRecorded(t *testing.T) {
	for _, tc := range []struct {
		status        int
		message, kind string
	}{
		{401, "invalid key PRIVATE_CANARY", "credentials"}, {403, "access PRIVATE_CANARY", "permission"},
		{404, "model retired PRIVATE_CANARY", "model_unavailable"}, {404, "resource PRIVATE_CANARY", "invalid_request"},
		{400, "credit balance too low PRIVATE_CANARY", "billing"}, {400, "bad input PRIVATE_CANARY", "invalid_request"},
		{429, "slow down PRIVATE_CANARY", "rate_limited"}, {529, "busy PRIVATE_CANARY", "temporary"},
	} {
		t.Run(tc.kind+fmt.Sprint(tc.status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_ = json.NewEncoder(w).Encode(map[string]any{"type": "error", "error": map[string]string{"type": "api_error", "message": tc.message}})
			}))
			defer server.Close()
			client := anthropic.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("PRIVATE_CANARY"), option.WithMaxRetries(0))
			a := NewWithClient(&client, nil, nil, nil, nil, nil, nil, "claude-sonnet-5-5", 4096, slog.Default(), nil)
			path := filepath.Join(t.TempDir(), "events.jsonl")
			a.SetEventRecorder(events.NewFileRecorder(path))
			_, err := a.Process(context.Background(), "PRIVATE_CANARY", nil)
			var failure *modelstatus.Failure
			if !errors.As(err, &failure) || failure.Kind != tc.kind {
				t.Fatalf("failure=%v", err)
			}
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if strings.Contains(string(data)+err.Error()+modelstatus.Message(err), "PRIVATE_CANARY") {
				t.Fatal("provider text or request content leaked")
			}
			var event events.Event
			if err := json.Unmarshal(data, &event); err != nil {
				t.Fatal(err)
			}
			if event.Type != "model.result" || event.Outcome != "failed" || event.ErrorKind != tc.kind {
				t.Fatalf("event=%+v", event)
			}
		})
	}
}

func TestEmptyModelAnswerIsFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-sonnet-5-5","stop_reason":"max_tokens","content":[{"type":"thinking","thinking":"","signature":"test"}],"usage":{"input_tokens":1,"output_tokens":1}}`)
	}))
	defer server.Close()
	client := anthropic.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("test"))
	a := NewWithClient(&client, nil, nil, nil, nil, nil, nil, "claude-sonnet-5-5", 4096, slog.Default(), nil)
	_, err := a.Process(context.Background(), "hello", nil)
	var f *modelstatus.Failure
	if !errors.As(err, &f) || f.Kind != "empty_response" {
		t.Fatalf("empty answer accepted: %v", err)
	}
}
