package ad

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/karabas/yakamoz/internal/uuid"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

func (s *Service) Submit(ctx context.Context, contactEmail, contactPhone, linkURL string, logo []byte) (Request, error) {
	value := Request{
		ID:           uuid.New(),
		ContactEmail: strings.TrimSpace(contactEmail),
		ContactPhone: strings.TrimSpace(contactPhone),
		LinkURL:      strings.TrimSpace(linkURL),
		Logo:         logo,
		Status:       StatusPending,
		CreatedAt:    s.now().UTC(),
	}
	if len(logo) > 0 {
		value.LogoType = http.DetectContentType(logo)
	}
	if err := value.Validate(); err != nil {
		return Request{}, err
	}
	if err := s.repo.Create(ctx, value); err != nil {
		return Request{}, err
	}
	value.Logo = nil
	return value, nil
}

func (s *Service) List(ctx context.Context, status Status) ([]Request, error) {
	if status != "" && !status.Valid() {
		return nil, ErrInvalid
	}
	return s.repo.List(ctx, status)
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (Request, error) {
	if id == uuid.Nil {
		return Request{}, ErrInvalidID
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) SetStatus(ctx context.Context, id uuid.UUID, status Status) error {
	if id == uuid.Nil {
		return ErrInvalidID
	}
	if !status.Valid() {
		return ErrInvalid
	}
	return s.repo.SetStatus(ctx, id, status, s.now().UTC())
}

func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }
