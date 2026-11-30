package repository

import (
	"context"

	"github.com/hilmy07/products/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	db *pgxpool.Pool
}

func (r *ProductRepository) GetAllProduct() ([]models.Product, error) {
	rows, err := r.db.Query(context.Background(), `
        SELECT
            id,
            sku,
            name,
            price,
            stock,
            is_active,
            created_at
        FROM products
        ORDER BY id ASC
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products, err := pgx.CollectRows(
		rows,
		pgx.RowToStructByName[models.Product],
	)
	if err != nil {
		return nil, err
	}

	return products, nil
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{db: db}
}