package evaluation

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestModelHealthSummary(t *testing.T) {
	r, err := Build(strings.NewReader(`{"type":"model.result","outcome":"succeeded","timestamp":"2026-12-06T01:00:00Z"}
{"type":"model.result","outcome":"failed","error_kind":"credentials","timestamp":"2026-12-06T01:01:00Z"}
{"type":"model.result","outcome":"failed","error_kind":"PRIVATE_CANARY","timestamp":"2026-12-05T01:01:00Z"}`))
	if err != nil {
		t.Fatal(err)
	}
	s := r.Summary(0, time.Now())
	if s.Model.Succeeded != 1 || s.Model.Failed != 2 || s.Model.FailureKinds["credentials"] != 1 || s.Model.FailureKinds["unknown"] != 1 || s.Model.LastFailedAt.Format(time.RFC3339) != "2026-12-06T01:01:00Z" {
		t.Fatalf("model=%+v", s.Model)
	}
	data, _ := json.Marshal(s)
	if strings.Contains(string(data), "PRIVATE_CANARY") {
		t.Fatal("untrusted kind leaked")
	}
	legacy, err := Build(strings.NewReader(`{"type":"tool.result","outcome":"succeeded"}`))
	if err != nil || legacy.Model.LastSucceededAt != nil || legacy.Model.Succeeded != 0 {
		t.Fatal("tool success mistaken for model health")
	}
}
