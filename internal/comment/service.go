package comment

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/karabas/yakamoz/internal/platform/ai"
	"github.com/karabas/yakamoz/internal/platform/i18n"
	"github.com/karabas/yakamoz/internal/uuid"
)

type Service struct {
	repo       Repository
	translator ai.Translator
	aiTimeout  time.Duration
	now        func() time.Time
}

func (s *Service) WithTranslator(translator ai.Translator, timeout time.Duration) *Service {
	s.translator, s.aiTimeout = translator, timeout
	return s
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

func (s *Service) Create(ctx context.Context, topicID, authorID uuid.UUID, language, body string) (Comment, error) {
	value := Comment{
		ID:        uuid.New(),
		TopicID:   topicID,
		AuthorID:  authorID,
		Language:  strings.TrimSpace(language),
		Body:      body,
		CreatedAt: s.now().UTC(),
	}
	if err := value.Validate(); err != nil {
		return Comment{}, err
	}
	if s.translator != nil && i18n.Normalize(value.Language) != "en" {
		translationContext, cancel := context.WithTimeout(ctx, s.aiTimeout)
		result, err := s.translator.Translate(translationContext, ai.TranslateRequest{
			Text: value.Body, SourceLanguage: value.Language, TargetLanguage: "en",
		})
		cancel()
		if err != nil {
			return Comment{}, err
		}
		value.BodyEN = result.Text
	}
	if err := s.repo.Create(ctx, value); err != nil {
		return Comment{}, err
	}
	return value, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (Comment, error) {
	if id == uuid.Nil {
		return Comment{}, ErrInvalidID
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) ListByTopic(ctx context.Context, filter ListFilter) ([]Comment, error) {
	if filter.TopicID == uuid.Nil {
		return nil, ErrInvalid
	}
	return s.repo.ListByTopic(ctx, filter)
}

func (s *Service) CountByTopics(ctx context.Context, topicIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	if len(topicIDs) > 100 {
		return nil, ErrInvalid
	}
	for _, id := range topicIDs {
		if id == uuid.Nil {
			return nil, ErrInvalid
		}
	}
	return s.repo.CountByTopics(ctx, topicIDs)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return ErrInvalidID
	}
	return s.repo.Delete(ctx, id)
}

func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }
