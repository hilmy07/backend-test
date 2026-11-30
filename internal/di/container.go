package container

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Container struct {
	db *pgxpool.Pool

	// productRepo    *repository.ProductRepository
	// productService *service.ProductService
	// productHandler *handlers.ProductHandler
}

func Connect() (*pgxpool.Pool, error) {

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		os.Getenv("PGUSER"),
		os.Getenv("PGPASSWORD"),
		os.Getenv("PGHOST"),
		os.Getenv("PGPORT"),
		os.Getenv("PGDATABASE"),
		os.Getenv("PGSSLMODE"),
	)

	conn, err := pgxpool.New(context.Background(), dsn)

	if err != nil {
		return nil, err
	}

	return conn, nil
}

func NewContainer(db *pgxpool.Pool) *Container {
	c := Container{
		db: db,
	}

	c.init()
	return &c
}

func (c *Container) init() { 
	
}