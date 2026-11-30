package app

import (
	"context"
	"net/http"
	"sort"
	"time"

	"github.com/karabas/yakamoz/internal/author"
	"github.com/karabas/yakamoz/internal/comment"
	"github.com/karabas/yakamoz/internal/platform/httpx"
	"github.com/karabas/yakamoz/internal/topic"
	"github.com/karabas/yakamoz/internal/uuid"
)

const (
	performancePage      = 100
	performanceMaxWindow = 366 * 24 * time.Hour
	dateLayout           = "2006-01-02"
)

type performanceRow struct {
	AuthorID        uuid.UUID `json:"author_id"`
	Nickname        string    `json:"nickname"`
	Role            string    `json:"role"`
	Topics          int       `json:"topics"`
	PublishedTopics int       `json:"published_topics"`
	Comments        int       `json:"comments"`
	Likes           int       `json:"likes"`
	Dislikes        int       `json:"dislikes"`
}

type performanceReport struct {
	From string           `json:"from"`
	To   string           `json:"to"`
	Rows []performanceRow `json:"rows"`
}

type performanceHandler struct {
	authors   author.Repository
	topics    topic.Repository
	comments  comment.Repository
	reactions reactionStore
}

// Report counts, per author, the topics and comments created in [from, to) and
// the likes/dislikes received by exactly those topics and comments.
func (h performanceHandler) Report(ctx context.Context, from, to time.Time) ([]performanceRow, error) {
	rows := map[uuid.UUID]*performanceRow{}
	row := func(id uuid.UUID) *performanceRow {
		if rows[id] == nil {
			rows[id] = &performanceRow{AuthorID: id}
		}
		return rows[id]
	}
	inWindow := func(t time.Time) bool { return !t.Before(from) && t.Before(to) }

	for offset := 0; ; offset += performancePage {
		page, err := h.authors.List(ctx, author.ListFilter{Limit: performancePage, Offset: offset})
		if err != nil {
			return nil, err
		}
		for _, value := range page {
			row(value.ID).Nickname, row(value.ID).Role = value.Nickname, string(value.Role)
		}
		if len(page) < performancePage {
			break
		}
	}

	topicIDs := map[uuid.UUID][]uuid.UUID{}
	commentIDs := map[uuid.UUID][]uuid.UUID{}
	for offset := 0; ; offset += performancePage {
		page, err := h.topics.List(ctx, topic.ListFilter{Sort: "newest", Limit: performancePage, Offset: offset})
		if err != nil {
			return nil, err
		}
		for _, value := range page {
			if inWindow(value.CreatedAt) {
				row(value.CreatedBy).Topics++
				if value.Status == topic.StatusPublished {
					row(value.CreatedBy).PublishedTopics++
				}
				topicIDs[value.CreatedBy] = append(topicIDs[value.CreatedBy], value.ID)
			}
			for commentOffset := 0; ; commentOffset += performancePage {
				comments, err := h.comments.ListByTopic(ctx, comment.ListFilter{TopicID: value.ID, Limit: performancePage, Offset: commentOffset})
				if err != nil {
					return nil, err
				}
				for _, c := range comments {
					if inWindow(c.CreatedAt) {
						row(c.AuthorID).Comments++
						commentIDs[c.AuthorID] = append(commentIDs[c.AuthorID], c.ID)
					}
				}
				if len(comments) < performancePage {
					break
				}
			}
		}
		if len(page) < performancePage {
			break
		}
	}

	for target, byAuthor := range map[reactionTarget]map[uuid.UUID][]uuid.UUID{reactionTopic: topicIDs, reactionComment: commentIDs} {
		for authorID, ids := range byAuthor {
			for start := 0; start < len(ids); start += performancePage {
				summaries, err := h.reactions.List(ctx, target, ids[start:min(start+performancePage, len(ids))], uuid.Nil)
				if err != nil {
					return nil, err
				}
				for _, summary := range summaries {
					row(authorID).Likes += summary.Likes
					row(authorID).Dislikes += summary.Dislikes
				}
			}
		}
	}

	result := make([]performanceRow, 0, len(rows))
	for _, value := range rows {
		if value.Topics+value.Comments+value.Likes+value.Dislikes > 0 {
			result = append(result, *value)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if a, b := result[i].Topics+result[i].Comments, result[j].Topics+result[j].Comments; a != b {
			return a > b
		}
		return result[i].Nickname < result[j].Nickname
	})
	return result, nil
}

func parseWindow(w http.ResponseWriter, r *http.Request) (from, to, end time.Time, ok bool) {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	from, to = today.AddDate(0, 0, -29), today
	var err error
	if value := r.URL.Query().Get("from"); value != "" {
		from, err = time.Parse(dateLayout, value)
	}
	if err == nil {
		if value := r.URL.Query().Get("to"); value != "" {
			to, err = time.Parse(dateLayout, value)
		}
	}
	end = to.AddDate(0, 0, 1)
	if err != nil || to.Before(from) || end.Sub(from) > performanceMaxWindow {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "from and to must be dates (YYYY-MM-DD), from <= to, within one year", nil)
		return from, to, end, false
	}
	return from, to, end, true
}

func (h performanceHandler) Get(w http.ResponseWriter, r *http.Request) {
	from, to, end, ok := parseWindow(w, r)
	if !ok {
		return
	}
	rows, err := h.Report(r.Context(), from, end)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, performanceReport{From: from.Format(dateLayout), To: to.Format(dateLayout), Rows: rows})
}

type authorTopicRow struct {
	TopicID   uuid.UUID `json:"topic_id"`
	Slug      string    `json:"slug"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	Comments  int       `json:"comments"`
	Likes     int       `json:"likes"`
	Dislikes  int       `json:"dislikes"`
}

// AuthorTopics lists the topics one author created in [from, to), newest first,
// with the comments, likes and dislikes each of them has received.
func (h performanceHandler) AuthorTopics(ctx context.Context, authorID uuid.UUID, from, to time.Time) ([]authorTopicRow, error) {
	rows := []authorTopicRow{}
	for offset := 0; ; offset += performancePage {
		page, err := h.topics.List(ctx, topic.ListFilter{AuthorID: authorID, Sort: "newest", Limit: performancePage, Offset: offset})
		if err != nil {
			return nil, err
		}
		for _, value := range page {
			if value.CreatedAt.Before(from) || !value.CreatedAt.Before(to) {
				continue
			}
			title := value.Translations[value.OriginalLanguage].Title
			if title == "" {
				title = value.Slug
			}
			rows = append(rows, authorTopicRow{TopicID: value.ID, Slug: value.Slug, Title: title, Status: string(value.Status), CreatedAt: value.CreatedAt})
		}
		if len(page) < performancePage {
			break
		}
	}
	for start := 0; start < len(rows); start += performancePage {
		batch := rows[start:min(start+performancePage, len(rows))]
		ids := make([]uuid.UUID, len(batch))
		for i, row := range batch {
			ids[i] = row.TopicID
		}
		counts, err := h.comments.CountByTopics(ctx, ids)
		if err != nil {
			return nil, err
		}
		reactions, err := h.reactions.List(ctx, reactionTopic, ids, uuid.Nil)
		if err != nil {
			return nil, err
		}
		for i := range batch {
			batch[i].Comments = counts[batch[i].TopicID]
			batch[i].Likes, batch[i].Dislikes = reactions[batch[i].TopicID].Likes, reactions[batch[i].TopicID].Dislikes
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].CreatedAt.After(rows[j].CreatedAt) })
	return rows, nil
}

func (h performanceHandler) GetAuthorTopics(w http.ResponseWriter, r *http.Request) {
	authorID, err := uuid.Parse(r.URL.Query().Get("author_id"))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "author_id is required", nil)
		return
	}
	from, to, end, ok := parseWindow(w, r)
	if !ok {
		return
	}
	rows, err := h.AuthorTopics(r.Context(), authorID, from, end)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "internal server error", nil)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"from": from.Format(dateLayout), "to": to.Format(dateLayout), "rows": rows})
}
