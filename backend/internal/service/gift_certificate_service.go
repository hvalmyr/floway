package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"floway-backend/internal/certpdf"
	"floway-backend/internal/model"
)

type GiftCertificateRepository interface {
	List(ctx context.Context) ([]model.GiftCertificate, error)
	Get(ctx context.Context, id int64) (model.GiftCertificate, error)
	Create(ctx context.Context, item model.GiftCertificate) (model.GiftCertificate, error)
	Update(ctx context.Context, id int64, item model.GiftCertificate) (model.GiftCertificate, error)
	UpdateSettings(ctx context.Context, id int64, status model.GiftCertificateStatus, fontScale int) (model.GiftCertificate, error)
	Delete(ctx context.Context, id int64) error
	CountIssuedOn(ctx context.Context, datePrefix string) (int, error)
}

var validGiftCertificateKinds = map[model.GiftCertificateKind]bool{
	model.GiftCertificateKindAmount:         true,
	model.GiftCertificateKindCourse:         true,
	model.GiftCertificateKindMasterclass:    true,
	model.GiftCertificateKindAnyMasterclass: true,
}

// The chosen issue date may sit up to a month back (a certificate handed
// over in person and entered later) or a year ahead (bought now as a gift for
// a later occasion).
const (
	issueDateMaxPastDays   = 30
	issueDateMaxFutureDays = 365
)

type GiftCertificateService struct {
	repo GiftCertificateRepository
}

func NewGiftCertificateService(repo GiftCertificateRepository) *GiftCertificateService {
	return &GiftCertificateService{repo: repo}
}

func (s *GiftCertificateService) List(ctx context.Context) ([]model.GiftCertificate, error) {
	return s.repo.List(ctx)
}

func (s *GiftCertificateService) Get(ctx context.Context, id int64) (model.GiftCertificate, error) {
	return s.repo.Get(ctx, id)
}

// Create validates the admin's input, then generates the certificate number
// itself — Number on the incoming item is ignored, never client-supplied.
// IssuedAt is the date printed on the certificate: optional (zero means
// today) and limited to issueDateMaxPast..issueDateMaxFuture around today, so
// a certificate can be prepared ahead of the day it's handed over without a
// typo'd year slipping through. Numbering is #DDMMYYNN: day/month/2-digit-year
// of the day the certificate is actually created — not the chosen IssuedAt, so
// numbers follow the real order certificates were issued in — then a 1-based
// 2-digit same-day sequence from CountIssuedOn+1. This is a single-admin system (see ClientComment's doc
// comment in model.go) — read-count-then-insert has a theoretical race only
// if two admins issue a certificate in the same instant, which doesn't
// happen in practice here, so no advisory lock/transaction is used. If it
// ever did collide, the UNIQUE index on number turns it into a request
// error instead of silent data corruption.
func (s *GiftCertificateService) Create(ctx context.Context, item model.GiftCertificate) (model.GiftCertificate, error) {
	now := time.Now()
	item, err := prepareGiftCertificate(item, now)
	if err != nil {
		return model.GiftCertificate{}, err
	}

	datePrefix := now.Format("020106") // DDMMYY
	count, err := s.repo.CountIssuedOn(ctx, datePrefix)
	if err != nil {
		return model.GiftCertificate{}, err
	}
	item.Number = fmt.Sprintf("#%s%02d", datePrefix, count+1)

	return s.repo.Create(ctx, item)
}

// Preview validates the same input as Create without allocating a number.
func (s *GiftCertificateService) Preview(item model.GiftCertificate) (model.GiftCertificate, error) {
	item.Number = ""
	return prepareGiftCertificate(item, time.Now())
}

func prepareGiftCertificate(item model.GiftCertificate, now time.Time) (model.GiftCertificate, error) {
	item.Recipient = strings.TrimSpace(item.Recipient)
	item.Value = strings.TrimSpace(item.Value)
	if item.Status == "" {
		item.Status = model.GiftCertificateUnpaid
	}
	if item.FontScale == 0 {
		item.FontScale = 100
	}
	if err := validateGiftCertificateSettings(item.Status, item.FontScale); err != nil {
		return model.GiftCertificate{}, err
	}

	if !item.Layout.Valid() {
		return model.GiftCertificate{}, errors.Join(ErrValidation, errors.New("invalid certificate layout"))
	}
	if utf8.RuneCountInString(item.Recipient) > 200 || utf8.RuneCountInString(item.Value) > 300 {
		return model.GiftCertificate{}, errors.Join(ErrValidation, errors.New("certificate text is too long"))
	}
	if !validGiftCertificateKinds[item.Kind] {
		return model.GiftCertificate{}, errors.Join(ErrValidation, errors.New("invalid kind"))
	}
	if item.Kind != model.GiftCertificateKindAnyMasterclass && item.Value == "" {
		return model.GiftCertificate{}, errors.Join(ErrValidation, errors.New("value is required for this kind"))
	}
	if item.Recipient == "" {
		return model.GiftCertificate{}, errors.Join(ErrValidation, errors.New("recipient is required"))
	}

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if item.IssuedAt.IsZero() {
		item.IssuedAt = today
	} else {
		issued := time.Date(item.IssuedAt.Year(), item.IssuedAt.Month(), item.IssuedAt.Day(), 0, 0, 0, 0, time.UTC)
		if issued.Before(today.AddDate(0, 0, -issueDateMaxPastDays)) || issued.After(today.AddDate(0, 0, issueDateMaxFutureDays)) {
			return model.GiftCertificate{}, errors.Join(ErrValidation, errors.New("issue date is out of range"))
		}
		item.IssuedAt = issued
	}

	if item.Kind == model.GiftCertificateKindAnyMasterclass {
		item.Value = ""
	}
	if item.Layout.Version == 1 {
		layout, err := certpdf.BuildEditorLayout(item, certpdf.FormatDate(item.IssuedAt))
		if err != nil {
			return model.GiftCertificate{}, err
		}
		if layout.Overflow {
			return model.GiftCertificate{}, errors.Join(ErrValidation, errors.New("certificate text does not fit"))
		}
	}
	return item, nil
}

// Update retains the original number and creation timestamp. Existing dates
// may remain unchanged even after falling outside the issuance date window.
func (s *GiftCertificateService) Update(ctx context.Context, id int64, input model.GiftCertificate) (model.GiftCertificate, error) {
	old, err := s.repo.Get(ctx, id)
	if err != nil {
		return model.GiftCertificate{}, err
	}
	if input.IssuedAt.IsZero() {
		input.IssuedAt = old.IssuedAt
	}
	now := time.Now()
	if input.IssuedAt.Format(time.DateOnly) == old.IssuedAt.Format(time.DateOnly) {
		now = old.IssuedAt
	}
	input.Number = old.Number
	input, err = prepareGiftCertificate(input, now)
	if err != nil {
		return model.GiftCertificate{}, err
	}
	return s.repo.Update(ctx, id, input)
}

func validateGiftCertificateSettings(status model.GiftCertificateStatus, fontScale int) error {
	switch status {
	case model.GiftCertificateUnpaid, model.GiftCertificatePaid, model.GiftCertificateCompleted:
	default:
		return errors.Join(ErrValidation, errors.New("invalid certificate status"))
	}
	if fontScale < 70 || fontScale > 100 {
		return errors.Join(ErrValidation, errors.New("font scale must be between 70 and 100"))
	}
	return nil
}

func (s *GiftCertificateService) UpdateSettings(ctx context.Context, id int64, status model.GiftCertificateStatus, fontScale int) (model.GiftCertificate, error) {
	if err := validateGiftCertificateSettings(status, fontScale); err != nil {
		return model.GiftCertificate{}, err
	}
	return s.repo.UpdateSettings(ctx, id, status, fontScale)
}

func (s *GiftCertificateService) Delete(ctx context.Context, id int64) error {
	if id == 0 {
		return errors.Join(ErrValidation, errors.New("id is required"))
	}
	return s.repo.Delete(ctx, id)
}
