package app

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/karabas/yakamoz/internal/config"
)

func TestPerformanceReport(t *testing.T) {
	cfg := config.Config{DefaultLanguage: "tr", AITimeout: 2 * time.Second}
	server := httptest.NewServer(NewMemory(cfg, slog.New(slog.NewTextHandler(io.Discard, nil))))
	defer server.Close()

	get := func(path string, out any) int {
		response, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		if out != nil && response.StatusCode == http.StatusOK {
			_ = json.NewDecoder(response.Body).Decode(out)
		}
		return response.StatusCode
	}
	type report struct {
		Rows []performanceRow `json:"rows"`
	}
	totals := func(rows []performanceRow) (topics, comments, likes, dislikes int) {
		for _, value := range rows {
			topics += value.Topics
			comments += value.Comments
			likes += value.Likes
			dislikes += value.Dislikes
		}
		return
	}

	today := time.Now().UTC().Format(dateLayout)
	var all report
	if status := get("/api/v1/admin/performance?from="+today+"&to="+today, &all); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	wantComments := 0
	for _, count := range seedCommentCounts[:len(seedTopics)] {
		wantComments += count
	}
	topics, comments, likes, dislikes := totals(all.Rows)
	if topics != len(seedTopics) || comments != wantComments || likes != 0 || dislikes != 0 {
		t.Fatalf("totals = %d topics %d comments %d likes %d dislikes, want %d/%d/0/0", topics, comments, likes, dislikes, len(seedTopics), wantComments)
	}
	for _, value := range all.Rows {
		if value.Nickname == "" || value.PublishedTopics > value.Topics {
			t.Fatalf("bad row %#v", value)
		}
	}

	var past report
	get("/api/v1/admin/performance?from=2020-01-01&to=2020-01-31", &past)
	if len(past.Rows) != 0 {
		t.Fatalf("rows in an empty window = %d", len(past.Rows))
	}

	var topicList []struct {
		ID        string `json:"id"`
		CreatedBy string `json:"created_by"`
	}
	get("/api/v1/topics?limit=1&status=published", &topicList)
	put := func(visitor, reaction string) {
		body, _ := json.Marshal(map[string]string{"target": "topic", "target_id": topicList[0].ID, "visitor_id": visitor, "reaction": reaction})
		request, _ := http.NewRequest(http.MethodPut, server.URL+"/api/v1/reactions", bytes.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
	}
	put("11111111-1111-4111-8111-111111111111", "like")
	put("22222222-2222-4222-8222-222222222222", "like")
	put("33333333-3333-4333-8333-333333333333", "dislike")
	var reacted report
	get("/api/v1/admin/performance?from="+today+"&to="+today, &reacted)
	for _, value := range reacted.Rows {
		if value.AuthorID.String() == topicList[0].CreatedBy && (value.Likes != 2 || value.Dislikes != 1) {
			t.Fatalf("author reactions = %d likes %d dislikes, want 2/1", value.Likes, value.Dislikes)
		}
	}
	var dayBefore report
	yesterday := time.Now().UTC().AddDate(0, 0, -1).Format(dateLayout)
	get("/api/v1/admin/performance?from="+yesterday+"&to="+yesterday, &dayBefore)
	if _, _, likes, _ := totals(dayBefore.Rows); likes != 0 {
		t.Fatalf("likes outside window = %d", likes)
	}

	for _, path := range []string{"?from=nope", "?from=2026-02-01&to=2026-01-01", "?from=2020-01-01&to=2026-01-01"} {
		if status := get("/api/v1/admin/performance"+path, nil); status != http.StatusBadRequest {
			t.Errorf("%s status = %d, want 400", path, status)
		}
	}

	var mine struct {
		Rows []authorTopicRow `json:"rows"`
	}
	if status := get("/api/v1/admin/performance/topics?author_id="+topicList[0].CreatedBy+"&from="+today+"&to="+today, &mine); status != http.StatusOK {
		t.Fatalf("author topics status = %d", status)
	}
	if len(mine.Rows) == 0 || len(mine.Rows) >= len(seedTopics) {
		t.Fatalf("author topic rows = %d (all topics = %d)", len(mine.Rows), len(seedTopics))
	}
	found := false
	for _, row := range mine.Rows {
		if row.Title == "" || row.Comments < 16 {
			t.Fatalf("bad topic row %#v", row)
		}
		if row.TopicID.String() == topicList[0].ID {
			found = true
			if row.Likes != 2 || row.Dislikes != 1 {
				t.Fatalf("topic reactions = %d/%d, want 2/1", row.Likes, row.Dislikes)
			}
		}
	}
	if !found {
		t.Fatal("reacted topic missing from author topics")
	}
	var none struct {
		Rows []authorTopicRow `json:"rows"`
	}
	get("/api/v1/admin/performance/topics?author_id="+topicList[0].CreatedBy+"&from=2020-01-01&to=2020-01-31", &none)
	if len(none.Rows) != 0 {
		t.Fatalf("author topics in an empty window = %d", len(none.Rows))
	}
	if status := get("/api/v1/admin/performance/topics?author_id=nope", nil); status != http.StatusBadRequest {
		t.Errorf("bad author_id status = %d, want 400", status)
	}
}
