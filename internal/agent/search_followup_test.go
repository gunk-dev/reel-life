package agent

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/patflynn/reel-life/internal/sonarr"
)

func TestRequestedSearchFollowupDoesNotRepeatSearch(t *testing.T) {
	for _, state := range []string{"file_present", "queued", "not_observed", "unknown"} {
		t.Run(state, func(t *testing.T) {
			writes := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method != "GET" {
					writes++
					if r.Method != "POST" || r.URL.Path != "/api/v3/command" {
						t.Errorf("unexpected write %s %s", r.Method, r.URL.Path)
					}
					_ = json.NewEncoder(w).Encode(sonarr.CommandResource{ID: 42, Status: "queued"})
					return
				}
				switch r.URL.Path {
				case "/api/v3/series/1":
					_ = json.NewEncoder(w).Encode(sonarr.Series{ID: 1, Monitored: true})
				case "/api/v3/episode":
					if writes > 0 && state == "unknown" {
						http.Error(w, "unavailable", 503)
						return
					}
					_ = json.NewEncoder(w).Encode([]sonarr.Episode{{ID: 2, SeriesID: 1, Monitored: true, HasFile: writes > 0 && state == "file_present", AirDateUTC: "2020-01-01T00:00:00Z"}})
				case "/api/v3/queue":
					q := sonarr.QueuePage{Page: 1, PageSize: 100, Records: []sonarr.QueueItem{}}
					if writes > 0 && state == "queued" {
						q.TotalRecords = 1
						q.Records = []sonarr.QueueItem{{ID: 3, EpisodeID: 2, SeriesID: 1, Status: "downloading"}}
					}
					_ = json.NewEncoder(w).Encode(q)
				case "/api/v3/history":
					_ = json.NewEncoder(w).Encode(sonarr.HistoryPage{})
				default:
					t.Errorf("unexpected endpoint %s", r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			a := &Agent{sonarr: sonarr.NewClient(server.URL, "test"), logger: slog.Default()}
			input := json.RawMessage(`{"series_id":1,"episode_id":2}`)
			result, _ := a.dispatchSonarr(context.Background(), "trigger_episode_search", input)
			var body struct {
				Progress string `json:"progress"`
			}
			if err := json.Unmarshal([]byte(result.Content), &body); err != nil {
				t.Fatal(err)
			}
			if !result.Success || body.Progress != state || writes != 1 {
				t.Fatalf("result=%+v writes=%d", result, writes)
			}
			later, handled := a.dispatchSonarr(context.Background(), "check_episode_progress", input)
			if !handled || writes != 1 {
				t.Fatal("progress check repeated mutation")
			}
			if state != "unknown" {
				if !later.Success {
					t.Fatalf("follow-up=%+v", later)
				}
				if err := json.Unmarshal([]byte(later.Content), &body); err != nil {
					t.Fatal(err)
				}
				if body.Progress != state {
					t.Fatalf("progress=%s", body.Progress)
				}
			}
		})
	}
	if IsMutative("check_episode_progress") {
		t.Fatal("progress tool classified as mutative")
	}
}
