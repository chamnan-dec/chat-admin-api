package repository

import (
	"context"

	"github.com/chamnan-dec/chat-admin-api/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TenantAPIKeyRepository interface {
	ListByTenant(ctx context.Context, tenantID string) ([]models.TenantAPIKey, error)
	Create(ctx context.Context, key *models.TenantAPIKey) error
	Delete(ctx context.Context, id string) error
}

type tenantAPIKeyRepository struct {
	pool *pgxpool.Pool
}

func NewTenantAPIKeyRepository(pool *pgxpool.Pool) TenantAPIKeyRepository {
	return &tenantAPIKeyRepository{pool: pool}
}

func (r *tenantAPIKeyRepository) ListByTenant(ctx context.Context, tenantID string) ([]models.TenantAPIKey, error) {
	rows, err := r.pool.Query(ctx, `
        SELECT id, tenant_id, api_token, enable, created_at, revoked_at
        FROM tenant_api_key
        WHERE tenant_id = $1
        ORDER BY created_at DESC
    `, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []models.TenantAPIKey
	for rows.Next() {
		var k models.TenantAPIKey
		if err := rows.Scan(&k.ID, &k.TenantID, &k.APIToken, &k.Enable, &k.CreatedAt, &k.RevokedAt); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, rows.Err()
}

func (r *tenantAPIKeyRepository) Create(ctx context.Context, k *models.TenantAPIKey) error {
	return r.pool.QueryRow(ctx, `
        INSERT INTO tenant_api_key (tenant_id, api_token, enable)
        VALUES ($1, $2, COALESCE($3, TRUE))
        RETURNING id, created_at, revoked_at, enable
    `, k.TenantID, k.APIToken, k.Enable).Scan(&k.ID, &k.CreatedAt, &k.RevokedAt, &k.Enable)
}

func (r *tenantAPIKeyRepository) Delete(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM tenant_api_key WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
