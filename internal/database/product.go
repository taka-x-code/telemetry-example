package database

import (
	"context"
	"database/sql"
	"errors"

	"github.com/taka-x-code/telemetry-example/internal/models"
	"go.opentelemetry.io/otel/attribute"
)

// --- Products ---
func (r *repo) GetAllProducts(ctx context.Context) ([]models.Product, error) {
	ctx, span := tracer.Start(ctx, "GetAllProducts")
	defer span.End()

	rows, err := r.db.Query(`SELECT id, name, description, price, stock FROM products`)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock); err != nil {
			span.RecordError(err)
			return nil, err
		}
		products = append(products, p)
	}

	span.SetAttributes(attribute.Int("products.count", len(products)))
	return products, nil
}

func (r *repo) GetProductByID(ctx context.Context, id string) (*models.Product, error) {
	ctx, span := tracer.Start(ctx, "GetProductByID")
	defer span.End()

	span.SetAttributes(attribute.String("product.id", id))

	var p models.Product
	err := r.db.QueryRow(
		`SELECT id, name, description, price, stock FROM products WHERE id = $1`, id,
	).Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock)

	if err == sql.ErrNoRows {
		span.RecordError(err)
		return nil, errors.New("product not found")
	}
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	span.SetAttributes(
		attribute.String("product.name", p.Name),
		attribute.Float64("product.price", p.Price),
		attribute.Int("product.stock", p.Stock),
	)

	return &p, nil
}
