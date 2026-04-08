package database

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/taka-x-code/telemetry-example/internal/models"
	"go.opentelemetry.io/otel/attribute"
)

// --- Invoices ---
func (r *repo) CreateInvoice(ctx context.Context, items []string) (*models.Invoice, error) {
	ctx, span := tracer.Start(ctx, "CreateInvoice")
	defer span.End()

	tx, err := r.db.Begin()
	if err != nil {
		span.RecordError(err)
		return nil, err
	}
	defer tx.Rollback()

	var total float64
	var products []models.Product
	for _, name := range items {
		ctxQ, spanQ := tracer.Start(ctx, "QueryProductByName")
		spanQ.SetAttributes(attribute.String("product.name", name))

		var p models.Product
		err := tx.QueryRowContext(ctxQ,
			`SELECT id, name, description, price, stock FROM products WHERE name=$1`, name,
		).Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock)
		if err != nil {
			spanQ.RecordError(err)
			spanQ.End()
			return nil, err
		}
		spanQ.SetAttributes(attribute.Float64("product.price", p.Price))
		spanQ.End()

		total += p.Price
		products = append(products, p)
	}

	var invoiceID string
	ctxI, spanI := tracer.Start(ctx, "InsertInvoice")
	err = tx.QueryRowContext(ctxI,
		`INSERT INTO invoices (total, status, created) VALUES ($1, $2, $3) RETURNING id`,
		total, "pending", time.Now(),
	).Scan(&invoiceID)
	if err != nil {
		spanI.RecordError(err)
		spanI.End()
		return nil, err
	}
	spanI.SetAttributes(attribute.String("invoice.id", invoiceID))
	spanI.End()

	for _, p := range products {
		ctxII, spanII := tracer.Start(ctx, "InsertInvoiceItem")
		spanII.SetAttributes(
			attribute.String("invoice.id", invoiceID),
			attribute.String("product.id", p.ID),
			attribute.Float64("price", p.Price),
		)
		_, err := tx.ExecContext(ctxII,
			`INSERT INTO invoice_items (invoice_id, product_id, price) VALUES ($1, $2, $3)`,
			invoiceID, p.ID, p.Price,
		)
		if err != nil {
			spanII.RecordError(err)
			spanII.End()
			return nil, err
		}
		spanII.End()
	}

	if err := tx.Commit(); err != nil {
		span.RecordError(err)
		return nil, err
	}

	now := time.Now()
	span.SetAttributes(
		attribute.String("invoice.id", invoiceID),
		attribute.Float64("invoice.total", total),
		attribute.String("invoice.status", "pending"),
	)

	return &models.Invoice{
		ID:      invoiceID,
		Items:   products,
		Total:   total,
		Status:  "pending",
		Created: &now,
	}, nil
}

func (r *repo) GetInvoiceByID(ctx context.Context, id string) (*models.Invoice, error) {
	ctx, span := tracer.Start(ctx, "GetInvoiceByID")
	defer span.End()

	span.SetAttributes(attribute.String("invoice.id", id))

	var inv models.Invoice
	err := r.db.QueryRow(
		`SELECT id, total, status, created FROM invoices WHERE id=$1`, id,
	).Scan(&inv.ID, &inv.Total, &inv.Status, &inv.Created)
	if err == sql.ErrNoRows {
		span.RecordError(err)
		return nil, errors.New("invoice not found")
	}
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	rows, err := r.db.Query(
		`SELECT p.id, p.name, p.description, p.price, p.stock
         FROM invoice_items ii
         JOIN products p ON ii.product_id = p.id
         WHERE ii.invoice_id=$1`, id,
	)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock); err != nil {
			span.RecordError(err)
			return nil, err
		}
		inv.Items = append(inv.Items, p)
	}

	span.SetAttributes(attribute.Int("invoice.items.count", len(inv.Items)))
	return &inv, nil
}

// --- Checkout ---
func (r *repo) AddCheckoutItem(ctx context.Context, invoiceID, productID string) error {
	ctx, span := tracer.Start(ctx, "AddCheckoutItem")
	defer span.End()

	span.SetAttributes(
		attribute.String("invoice.id", invoiceID),
		attribute.String("product.id", productID),
	)

	_, err := r.db.Exec(
		`INSERT INTO invoice_items (invoice_id, product_id, price)
         SELECT $1, id, price FROM products WHERE id=$2`, invoiceID, productID,
	)
	if err != nil {
		span.RecordError(err)
	}
	return err
}

func (r *repo) GetCheckoutStatus(ctx context.Context, invoiceID string) (*models.Invoice, error) {
	ctx, span := tracer.Start(ctx, "GetCheckoutStatus")
	defer span.End()

	span.SetAttributes(attribute.String("invoice.id", invoiceID))
	return r.GetInvoiceByID(ctx, invoiceID)
}
