package services

import (
	"context"
	"library-api/models"
	"library-api/services/iservices"
	"net/http"
	"strings"
)

// PublisherRepository is the repository contract this service depends on. Note
// it lives next to the service, not in the data package — the *consumer*
// owns the interface so the service can be mocked without pulling in the
// real driver.
type PublisherRepository interface {
	List(ctx context.Context, args *models.PublisherArgs) ([]*models.Publisher, int64, error)
	ListByIDs(ctx context.Context, ids []int64) ([]*models.Publisher, error)
	Create(ctx context.Context, a *models.Publisher) error
	Update(ctx context.Context, a *models.Publisher) error
	Delete(ctx context.Context, id int64) error
}

// PublisherService is the concrete implementation. It is constructed at
// startup with a repo and the locator, then registered onto the locator.
type PublisherService struct {
	repo PublisherRepository
	svc  iservices.ServiceLocator
}

// NewPublisherService builds the service. svc is the locator; the service can
// reach peer services via svc.Book(ctx) etc.
func NewPublisherService(repo PublisherRepository, svc iservices.ServiceLocator) *PublisherService {
	return &PublisherService{repo: repo, svc: svc}
}

// Get returns one Publisher. We forward to List with a PageSize of 1 so all the
// filter / state logic lives in exactly one place. This is the same approach
// the production codebase takes (Get is a thin wrapper over List).
func (s *PublisherService) Get(ctx context.Context, args *models.PublisherArgs) (*models.PublisherBody, error) {
	args.PageSize = 1
	Publishers, _, err := s.repo.List(ctx, args)
	if err != nil {
		return nil, err
	}
	if len(Publishers) == 0 {
		return nil, models.ErrNotFound
	}
	return &models.PublisherBody{Publisher: Publishers[0], Included: models.Included{}}, nil
}

// List returns a page of Publishers and the pagination metadata.
func (s *PublisherService) List(ctx context.Context, args *models.PublisherArgs) (*models.PublishersBody, error) {
	Publishers, total, err := s.repo.List(ctx, args)
	if err != nil {
		return nil, err
	}
	return &models.PublishersBody{
		Publishers: Publishers,
		Included:   models.Included{},
		Pagination: models.Pagination{Page: args.Page, PageSize: args.PageSize, Total: total},
	}, nil
}

// Create validates the body, stamps the audit trail, and inserts.
func (s *PublisherService) Create(ctx context.Context, body *models.PublisherBody) error {
	if body == nil || body.Publisher == nil {
		return models.NewHTTPError(http.StatusBadRequest, "Publisher is required")
	}
	if err := s.validate(body.Publisher); err != nil {
		return err
	}
	session := models.MustGetSession(ctx)
	body.Publisher.MetaCreate(session.UserID)
	return s.repo.Create(ctx, body.Publisher)
}

// Update merges the request body onto the existing record and re-validates.
// We deliberately re-fetch first so users can't touch fields the API doesn't
// expose for editing (state, audit trail).
func (s *PublisherService) Update(ctx context.Context, body *models.PublisherBody) error {
	if body == nil || body.Publisher == nil {
		return models.NewHTTPError(http.StatusBadRequest, "Publisher is required")
	}
	existing, err := s.Get(ctx, &models.PublisherArgs{RequestCommons: models.RequestCommons{ID: body.Publisher.Id}})
	if err != nil {
		return err
	}
	existing.Publisher.Name = body.Publisher.Name
	existing.Publisher.Country = body.Publisher.Country
	if err := s.validate(existing.Publisher); err != nil {
		return err
	}
	session := models.MustGetSession(ctx)
	existing.Publisher.MetaUpdate(session.UserID)
	return s.repo.Update(ctx, existing.Publisher)
}

// Delete soft-deletes by default. HardDelete=true permanently removes.
//
// Before deleting we use the locator to check that no books still point at
// this Publisher — a real-world example of cross-service business rules
// flowing through the locator.
func (s *PublisherService) Delete(ctx context.Context, args *models.PublisherArgs) error {
	body, err := s.Get(ctx, args)
	if err != nil {
		return err
	}

	bookArgs := &models.BookArgs{PublisherID: body.Publisher.Id}
	books, err := s.svc.Book(ctx).List(ctx, bookArgs)
	if err != nil {
		return err
	}
	if books.Pagination.Total > 0 {
		return models.NewHTTPError(http.StatusConflict, "Publisher has books; reassign or delete them first")
	}

	if args.HardDelete {
		return s.repo.Delete(ctx, body.Publisher.Id)
	}
	session := models.MustGetSession(ctx)
	body.Publisher.MetaDelete(session.UserID)
	return s.repo.Update(ctx, body.Publisher)
}

// validate is intentionally tiny. The point isn't validation rigour; it is
// to show candidates *where* validation lives — at the start of Create /
// Update, never in the controller and never in the repo.
func (s *PublisherService) validate(a *models.Publisher) error {
	if strings.TrimSpace(a.Name) == "" {
		return models.NewHTTPError(http.StatusBadRequest, "name is required")
	}
	if len(a.Name) > 200 {
		return models.NewHTTPError(http.StatusBadRequest, "name is too long")
	}
	return nil
}

// Compile-time interface check.
var _ iservices.PublisherService = (*PublisherService)(nil)
