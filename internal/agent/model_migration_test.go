package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/patflynn/reel-life/internal/events"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

func TestSonnet55PreservesThinkingAcrossToolRound(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var body struct {
			Model    string `json:"model"`
			Thinking struct {
				Type string `json:"type"`
			} `json:"thinking"`
			Output struct {
				Effort string `json:"effort"`
			} `json:"output_config"`
			Messages []struct {
				Role    string           `json:"role"`
				Content []map[string]any `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body.Model != "claude-sonnet-5-5" || body.Thinking.Type != "between_tools" || body.Output.Effort != "medium" {
			t.Errorf("incorrect model request: %+v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		if calls == 1 {
			fmt.Fprint(w, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-sonnet-5-5","stop_reason":"tool_use","content":[{"type":"thinking","thinking":"","signature":"test-signature"},{"type":"tool_use","id":"tool_1","name":"check_health","input":{}}],"usage":{"input_tokens":1,"output_tokens":1}}`)
			return
		}
		if len(body.Messages) != 3 {
			t.Errorf("messages=%d", len(body.Messages))
		} else {
			blocks := body.Messages[1].Content
			if len(blocks) != 2 || blocks[0]["type"] != "thinking" || blocks[0]["signature"] != "test-signature" {
				t.Errorf("thinking lost: %+v", blocks)
			}
		}
		fmt.Fprint(w, `{"id":"msg_2","type":"message","role":"assistant","model":"claude-sonnet-5-5","stop_reason":"end_turn","content":[{"type":"thinking","thinking":"","signature":"next"},{"type":"text","text":"Health checked."}],"usage":{"input_tokens":1,"output_tokens":1}}`)
	}))
	defer server.Close()
	client := anthropic.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("test"))
	a := NewWithClient(&client, &mockSonarr{}, nil, nil, nil, nil, nil, "claude-sonnet-5-5", 4096, slog.Default(), nil)
	ledger := events.NewFileRecorder(filepath.Join(t.TempDir(), "events.jsonl"))
	a.SetEventRecorder(ledger)
	got, err := a.Process(context.Background(), "Check health", nil)
	if err != nil || got != "Health checked." || calls != 2 {
		t.Fatalf("answer=%q calls=%d err=%v", got, calls, err)
	}
	count := 0
	if err := ledger.Replay(func(e events.Event) error {
		if e.Type == "model.result" && e.Outcome == "succeeded" {
			count++
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("model successes=%d", count)
	}

}
