package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"floway-backend/internal/model"
)

// numericPageContentBounds lists the page_content keys stored as type
// 'number' along with their valid range — enforced here rather than via a
// generic type-driven validator, since these three photo-compression knobs
// are the only numeric keys that exist so far (see migration 00041).
// Garbage values (0, negative, >100) would otherwise reach IPX unfiltered
// and break every image on the site, not just fail to save.
var numericPageContentBounds = map[string][2]int{
	"image_quality_desktop": {1, 100},
	"image_quality_mobile":  {1, 100},
	"image_quality_avif":    {1, 100},
}

// booleanPageContentKeys lists the page_content keys stored as type
// 'boolean' — enforced the same ad-hoc, per-key way as
// numericPageContentBounds above rather than a generic type-driven validator.
var booleanPageContentKeys = map[string]bool{
	"site_tree_enabled":     true,
	"header_banner_enabled": true,
}

var pageContentHexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type PageContentRepository interface {
	List(ctx context.Context) ([]model.PageContent, error)
	// Update also returns the value the key held before this update, so the
	// caller can clean up an image it's about to become orphaned by (see
	// ImageStorage below) — one round trip, no read/update race.
	Update(ctx context.Context, key, value string) (item model.PageContent, previousValue string, err error)
}

// ImageStorage is the narrow slice of the Garage client PageContentService
// needs: deleting an object that a page_content image field no longer
// references, once it's been replaced by another upload.
type ImageStorage interface {
	Delete(ctx context.Context, key string) error
}

type PageContentService struct {
	repo    PageContentRepository
	storage ImageStorage
}

func NewPageContentService(repo PageContentRepository, storage ImageStorage) *PageContentService {
	return &PageContentService{repo: repo, storage: storage}
}

func (s *PageContentService) List(ctx context.Context) ([]model.PageContent, error) {
	return s.repo.List(ctx)
}

func (s *PageContentService) Update(ctx context.Context, key, value string) (model.PageContent, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return model.PageContent{}, errors.Join(ErrValidation, errors.New("key is required"))
	}

	if bounds, ok := numericPageContentBounds[key]; ok {
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil || n < bounds[0] || n > bounds[1] {
			return model.PageContent{}, errors.Join(
				ErrValidation,
				fmt.Errorf("%s must be an integer between %d and %d", key, bounds[0], bounds[1]),
			)
		}
	}

	if booleanPageContentKeys[key] {
		value = strings.TrimSpace(value)
		if value != "true" && value != "false" {
			return model.PageContent{}, errors.Join(
				ErrValidation,
				fmt.Errorf("%s must be either \"true\" or \"false\"", key),
			)
		}
	}

	switch key {
	case "header_banner_background", "header_banner_color":
		value = strings.TrimSpace(value)
		if !pageContentHexColor.MatchString(value) {
			return model.PageContent{}, errors.Join(ErrValidation, fmt.Errorf("%s must be a #RRGGBB color", key))
		}
	case "header_banner_text":
		value = strings.TrimSpace(value)
		if value == "" {
			return model.PageContent{}, errors.Join(ErrValidation, errors.New("header banner text is required"))
		}
	}

	item, previousValue, err := s.repo.Update(ctx, key, value)
	if err != nil {
		return model.PageContent{}, err
	}

	if item.Type == "image" && previousValue != "" && previousValue != value {
		if oldKey, ok := uploadObjectKey(previousValue); ok {
			// Best-effort: the content update already succeeded, so a failed
			// cleanup (network blip, key already gone) must not fail the
			// request — it just leaves one orphaned object in Garage.
			_ = s.storage.Delete(ctx, oldKey)
		}
	}

	return item, nil
}

// uploadObjectKey extracts the Garage object key from a page_content image
// value, which is always either "" or the "/uploads/{key}" URL that
// uploadHandler.upload returns. Values that don't match this shape (e.g. a
// hand-edited or pre-Garage value) are left alone rather than guessed at.
func uploadObjectKey(value string) (key string, ok bool) {
	const prefix = "/uploads/"
	if !strings.HasPrefix(value, prefix) {
		return "", false
	}
	key = strings.TrimPrefix(value, prefix)
	return key, key != ""
}
