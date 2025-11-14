package repository

import (
	"context"

	"github.com/chamnan-dec/chat-admin-api/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TenantRepository interface {
	List(ctx context.Context) ([]models.Tenant, error)
	Get(ctx context.Context, id string) (*models.Tenant, error)
	Create(ctx context.Context, t *models.Tenant) error
	Update(ctx context.Context, t *models.Tenant) error
	Delete(ctx context.Context, id string) error
}

type tenantRepository struct {
	pool *pgxpool.Pool
}

func NewTenantRepository(pool *pgxpool.Pool) TenantRepository {
	return &tenantRepository{pool: pool}
}

func (r *tenantRepository) List(ctx context.Context) ([]models.Tenant, error) {
	rows, err := r.pool.Query(ctx, `
        SELECT id, region_id, app_name, schema_name
        FROM tenant
        ORDER BY app_name
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tenants []models.Tenant
	for rows.Next() {
		var t models.Tenant
		if err := rows.Scan(&t.ID, &t.RegionID, &t.AppName, &t.SchemaName); err != nil {
			return nil, err
		}
		tenants = append(tenants, t)
	}
	return tenants, rows.Err()
}

func (r *tenantRepository) Get(ctx context.Context, id string) (*models.Tenant, error) {
	row := r.pool.QueryRow(ctx, `
        SELECT id, region_id, app_name, schema_name
        FROM tenant
        WHERE id = $1
    `, id)

	var t models.Tenant
	if err := row.Scan(&t.ID, &t.RegionID, &t.AppName, &t.SchemaName); err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *tenantRepository) Create(ctx context.Context, t *models.Tenant) error {
	return r.pool.QueryRow(ctx, `
        INSERT INTO tenant (region_id, app_name, schema_name)
        VALUES ($1, $2, $3)
        RETURNING id
    `, t.RegionID, t.AppName, t.SchemaName).Scan(&t.ID)
}

func (r *tenantRepository) Update(ctx context.Context, t *models.Tenant) error {
	cmd, err := r.pool.Exec(ctx, `
        UPDATE tenant
        SET region_id = $1, app_name = $2, schema_name = $3
        WHERE id = $4
    `, t.RegionID, t.AppName, t.SchemaName, t.ID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *tenantRepository) Delete(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM tenant WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
