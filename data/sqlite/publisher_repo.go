package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"library-api/models"
	"strings"
)

type PublisherRepository struct {
	db *sql.DB
}

// NewPublisherRepository returns a PublisherRepository backed by db.
func NewPublisherRepository(db *sql.DB) *PublisherRepository {
	return &PublisherRepository{db: db}
}

// List returns the authors matching args, plus a total count for pagination.
//
// The flow mirrors deskapi's repo.List: apply defaults, build WHERE / ORDER BY
// / LIMIT from Args, run two queries (records + count), return both.
func (r *PublisherRepository) List(ctx context.Context, args *models.PublisherArgs) ([]*models.Publisher, int64, error) {
	args.ApplyDefaults(ctx)

	where, params, err := buildPublisherWhere(args)
	if err != nil {
		return nil, 0, err
	}

	order := buildOrderBy(&args.RequestCommons, models.Publisher{}.FilterFieldMap(), "publishers.id")

	q := `SELECT id, name, country, state, createdAt, updatedAt, deletedAt,
		createdBy_users_id, updatedBy_users_id, deletedBy_users_id
		FROM publishers ` + where + ` ` + order + ` LIMIT ? OFFSET ?`
	rows, err := r.db.QueryContext(ctx, q, append(params, args.PageSize, args.Offset())...)
	if err != nil {
		return nil, 0, fmt.Errorf("publishers list: %w", err)
	}
	defer rows.Close()

	out := []*models.Publisher{}
	for rows.Next() {
		a := &models.Publisher{
			Meta: models.Meta{
				RelCreatedBy: &models.Relationship{Type: "users"},
				RelUpdatedBy: &models.Relationship{Type: "users"},
				RelDeletedBy: &models.Relationship{Type: "users"},
			},
		}
		if err := rows.Scan(
			&a.Id, &a.Name, &a.Country, &a.State,
			&a.CreatedAt, &a.UpdatedAt, &a.DeletedAt,
			a.RelCreatedBy, a.RelUpdatedBy, a.RelDeletedBy,
		); err != nil {
			return nil, 0, fmt.Errorf("publishers scan: %w", err)
		}
		clearEmptyRelationshipsPublisher(a)
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("publishers rows: %w", err)
	}

	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM publishers `+where, params...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("publishers count: %w", err)
	}
	return out, total, nil
}

// ListByIDs is the eager-load helper used by includes. It bypasses the
// Args/Filter machinery because we always want the lookup keyed on a known
// ID set.
func (r *PublisherRepository) ListByIDs(ctx context.Context, ids []int64) ([]*models.Publisher, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	placeholders := strings.Repeat("?,", len(ids)-1) + "?"
	q := `SELECT id, name, bio, state, createdAt, updatedAt, deletedAt,
		createdBy_users_id, updatedBy_users_id, deletedBy_users_id
		FROM authors WHERE id IN (` + placeholders + `) AND state = 'active'`
	params := make([]any, 0, len(ids))
	for _, id := range ids {
		params = append(params, id)
	}
	rows, err := r.db.QueryContext(ctx, q, params...)
	if err != nil {
		return nil, fmt.Errorf("publishers by ids: %w", err)
	}
	defer rows.Close()
	out := []*models.Publisher{}
	for rows.Next() {
		a := &models.Publisher{
			Meta: models.Meta{
				RelCreatedBy: &models.Relationship{Type: "users"},
				RelUpdatedBy: &models.Relationship{Type: "users"},
				RelDeletedBy: &models.Relationship{Type: "users"},
			},
		}
		if err := rows.Scan(
			&a.Id, &a.Name, &a.Country, &a.State,
			&a.CreatedAt, &a.UpdatedAt, &a.DeletedAt,
			a.RelCreatedBy, a.RelUpdatedBy, a.RelDeletedBy,
		); err != nil {
			return nil, err
		}
		clearEmptyRelationshipsPublisher(a)
		out = append(out, a)
	}
	return out, rows.Err()
}

// Create inserts a new author and updates a.ID on success.
func (r *PublisherRepository) Create(ctx context.Context, a *models.Publisher) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO publishers
			(name, country, state, createdAt, updatedAt,
			 createdBy_users_id, updatedBy_users_id)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		a.Name, a.Country, a.State, a.CreatedAt, a.UpdatedAt,
		a.RelCreatedBy, a.RelUpdatedBy,
	)
	if err != nil {
		return fmt.Errorf("publisher insert: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("publisher last id: %w", err)
	}
	a.Id = id
	return nil
}

// Update writes back every business-relevant column. The repo trusts that
// the service has populated the Meta fields correctly.
func (r *PublisherRepository) Update(ctx context.Context, a *models.Publisher) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE publishers SET
			name = ?, bio = ?, state = ?,
			updatedAt = ?, deletedAt = ?,
			updatedBy_users_id = ?, deletedBy_users_id = ?
		 WHERE id = ?`,
		a.Name, a.Country, a.State,
		a.UpdatedAt, a.DeletedAt,
		a.RelUpdatedBy, a.RelDeletedBy,
		a.Id,
	)
	if err != nil {
		return fmt.Errorf("publisher update: %w", err)
	}
	return nil
}

// Delete is the hard-delete escape hatch. The default delete path goes
// through Update with state="deleted".
func (r *PublisherRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM publishers WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("publisher delete: %w", err)
	}
	return nil
}

// buildAuthorWhere assembles the WHERE clause from Args. It always scopes to
// state="active" unless the caller is filtering on state explicitly — this
// keeps soft-deleted records hidden by default, the same default deskapi
// applies via RequestCommons.
func buildPublisherWhere(args *models.PublisherArgs) (string, []any, error) {
	parts, params, hasStateFilter, err := commonClauses(args.RequestCommons, models.Publisher{}.FilterFieldMap())
	if err != nil {
		return "", nil, err
	}
	if !hasStateFilter {
		parts = append(parts, "publishers.state = ?")
		params = append(params, models.StateActive)
	}
	if args.ID != 0 {
		parts = append(parts, "publishers.id = ?")
		params = append(params, args.ID)
	}
	if len(parts) == 0 {
		return "", nil, nil
	}
	return "WHERE " + strings.Join(parts, " AND "), params, nil
}

// clearEmptyRelationshipsPublisher nils out Rel* fields whose underlying ID is zero
// so the JSON `omitempty` tag works correctly.
func clearEmptyRelationshipsPublisher(a *models.Publisher) {
	if a.RelCreatedBy != nil && a.RelCreatedBy.ID == 0 {
		a.RelCreatedBy = nil
	}
	if a.RelUpdatedBy != nil && a.RelUpdatedBy.ID == 0 {
		a.RelUpdatedBy = nil
	}
	if a.RelDeletedBy != nil && a.RelDeletedBy.ID == 0 {
		a.RelDeletedBy = nil
	}
}
