package iservices

import (
	"context"
	"library-api/models"
)

type PublisherService interface {
	// Get returns one Publisher by id. Returns *models.HTTPError(404) when the
	// author does not exist.
	Get(ctx context.Context, args *models.PublisherArgs) (*models.PublisherBody, error)

	// List returns a page of Publishers plus pagination metadata.
	List(ctx context.Context, args *models.PublisherArgs) (*models.PublishersBody, error)

	// Create persists a new Publisher. The service stamps the audit trail
	// before calling the repository.
	Create(ctx context.Context, body *models.PublisherBody) error

	// Update applies the changes in body to the existing Publisher with the
	// same id.
	Update(ctx context.Context, body *models.PublisherBody) error

	// Delete soft-deletes the Publisher by default (state="deleted"); pass
	// args.HardDelete=true to remove the row.
	Delete(ctx context.Context, args *models.PublisherArgs) error
}
