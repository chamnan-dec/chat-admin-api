package repository

import (
	"context"

	"github.com/chamnan-dec/chat-admin-api/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RegionRepository interface {
	List(ctx context.Context) ([]models.Region, error)
	Get(ctx context.Context, id string) (*models.Region, error)
	Create(ctx context.Context, r *models.Region) error
	Update(ctx context.Context, r *models.Region) error
	Delete(ctx context.Context, id string) error
}

type regionRepository struct {
	pool *pgxpool.Pool
}

func NewRegionRepository(pool *pgxpool.Pool) RegionRepository {
	return &regionRepository{pool: pool}
}

func (r *regionRepository) List(ctx context.Context) ([]models.Region, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name, db_name FROM region ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var regions []models.Region
	for rows.Next() {
		var reg models.Region
		if err := rows.Scan(&reg.ID, &reg.Name, &reg.DBName); err != nil {
			return nil, err
		}
		regions = append(regions, reg)
	}
	return regions, rows.Err()
}

func (r *regionRepository) Get(ctx context.Context, id string) (*models.Region, error) {
	row := r.pool.QueryRow(ctx, `SELECT id, name, db_name FROM region WHERE id = $1`, id)
	var reg models.Region
	if err := row.Scan(&reg.ID, &reg.Name, &reg.DBName); err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &reg, nil
}

func (r *regionRepository) Create(ctx context.Context, reg *models.Region) error {
	return r.pool.QueryRow(ctx, `
        INSERT INTO region (name, db_name)
        VALUES ($1, $2)
        RETURNING id
    `, reg.Name, reg.DBName).Scan(&reg.ID)
}

func (r *regionRepository) Update(ctx context.Context, reg *models.Region) error {
	cmd, err := r.pool.Exec(ctx, `
        UPDATE region SET name = $1, db_name = $2
        WHERE id = $3
    `, reg.Name, reg.DBName, reg.ID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *regionRepository) Delete(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM region WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
