package ad

import (
	"errors"
	"net/mail"
	"net/url"
	"regexp"
	"time"

	"github.com/karabas/yakamoz/internal/uuid"
)

const MaxLogoBytes = 512 * 1024

var (
	ErrInvalid   = errors.New("invalid ad request")
	ErrNotFound  = errors.New("ad request not found")
	ErrInvalidID = errors.New("invalid ad request id")

	phonePattern     = regexp.MustCompile(`^\+?[0-9][0-9 ()\-]{5,23}$`)
	allowedLogoTypes = map[string]bool{"image/png": true, "image/jpeg": true, "image/gif": true, "image/webp": true}
)

type Status string

const (
	StatusPending  Status = "pending"
	StatusApproved Status = "approved"
	StatusRejected Status = "rejected"
)

func (s Status) Valid() bool {
	return s == StatusPending || s == StatusApproved || s == StatusRejected
}

type Request struct {
	ID           uuid.UUID
	ContactEmail string
	ContactPhone string
	LinkURL      string
	LogoType     string
	Logo         []byte
	Status       Status
	CreatedAt    time.Time
	ReviewedAt   *time.Time
}

func (r Request) Validate() error {
	if _, err := mail.ParseAddress(r.ContactEmail); err != nil {
		return ErrInvalid
	}
	if !phonePattern.MatchString(r.ContactPhone) {
		return ErrInvalid
	}
	link, err := url.Parse(r.LinkURL)
	if err != nil || (link.Scheme != "http" && link.Scheme != "https") || link.Host == "" {
		return ErrInvalid
	}
	if len(r.Logo) > 0 && (len(r.Logo) > MaxLogoBytes || !allowedLogoTypes[r.LogoType]) {
		return ErrInvalid
	}
	return nil
}
