package agent

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/patflynn/reel-life/internal/events"
	"github.com/patflynn/reel-life/internal/modelstatus"
)

func modelFailureKind(err error) string {
	if errors.Is(err, context.Canceled) {
		return "canceled"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	var api *anthropic.Error
	if errors.As(err, &api) {
		var body struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal([]byte(api.RawJSON()), &body)
		msg := strings.ToLower(body.Error.Message)
		switch {
		case api.StatusCode == 401:
			return "credentials"
		case api.StatusCode == 403:
			return "permission"
		case api.StatusCode == 404 && strings.Contains(msg, "model"):
			return "model_unavailable"
		case (api.StatusCode == 400 || api.StatusCode == 402) && (strings.Contains(msg, "credit balance") || strings.Contains(msg, "billing")):
			return "billing"
		case api.StatusCode == 429:
			return "rate_limited"
		case api.StatusCode >= 500:
			return "temporary"
		case api.StatusCode >= 400:
			return "invalid_request"
		}
	}
	var network net.Error
	if errors.As(err, &network) {
		return "network"
	}
	return "unknown"
}

func (a *Agent) recordModelResult(ctx context.Context, started time.Time, kind string) {
	if a.events == nil {
		return
	}
	outcome := "succeeded"
	if kind != "" {
		outcome = "failed"
		kind = modelstatus.Normalize(kind)
	}
	// A canceled request is still an outcome worth recording.
	recordCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	if err := a.events.Record(recordCtx, events.Event{Type: "model.result", Component: "agent", Outcome: outcome, ErrorKind: kind, DurationMS: time.Since(started).Milliseconds()}); err != nil {
		a.logger.Error("failed to record model outcome")
	}
}
