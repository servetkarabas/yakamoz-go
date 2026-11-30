package ad

import (
	"context"
	"time"

	"github.com/karabas/yakamoz/internal/uuid"
)

type Repository interface {
	Create(context.Context, Request) error
	GetByID(context.Context, uuid.UUID) (Request, error)
	// List returns requests newest first; an empty status returns all. Logo bytes are omitted.
	List(context.Context, Status) ([]Request, error)
	SetStatus(context.Context, uuid.UUID, Status, time.Time) error
}
