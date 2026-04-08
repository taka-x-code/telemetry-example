package database

import (
	"context"
	"database/sql"
	"errors"

	"github.com/taka-x-code/telemetry-example/internal/models"
	"go.opentelemetry.io/otel/attribute"
)

func (r *repo) CreatePayment(ctx context.Context, invoiceID, gateway string, amount float64, currency, referenceID string) (*models.Payment, error) {
	ctx, span := tracer.Start(ctx, "CreatePayment")
	defer span.End()

	span.SetAttributes(
		attribute.String("invoice.id", invoiceID),
		attribute.String("gateway", gateway),
		attribute.Float64("amount", amount),
		attribute.String("currency", currency),
		attribute.String("reference.id", referenceID),
	)

	var p models.Payment
	err := r.db.QueryRow(
		`INSERT INTO payments (invoice_id, gateway, amount, currency, status, reference_id, created, updated)
         VALUES ($1, $2, $3, $4, $5, $6, now(), now())
         RETURNING id, invoice_id, gateway, amount, currency, status, reference_id, created, updated`,
		invoiceID, gateway, amount, currency, "pending", referenceID,
	).Scan(&p.ID, &p.InvoiceID, &p.Gateway, &p.Amount, &p.Currency, &p.Status, &p.ReferenceID, &p.Created, &p.Updated)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	span.SetAttributes(attribute.String("payment.id", p.ID), attribute.String("payment.status", p.Status))
	return &p, nil
}

func (r *repo) UpdatePaymentStatus(ctx context.Context, paymentID, status string) error {
	ctx, span := tracer.Start(ctx, "UpdatePaymentStatus")
	defer span.End()

	span.SetAttributes(
		attribute.String("payment.id", paymentID),
		attribute.String("payment.status.new", status),
	)

	res, err := r.db.Exec(
		`UPDATE payments SET status=$1, updated=now() WHERE id=$2`, status, paymentID,
	)
	if err != nil {
		span.RecordError(err)
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		span.RecordError(errors.New("payment not found"))
		return errors.New("payment not found")
	}

	return nil
}

func (r *repo) GetPaymentByID(ctx context.Context, id string) (*models.Payment, error) {
	ctx, span := tracer.Start(ctx, "GetPaymentByID")
	defer span.End()

	span.SetAttributes(attribute.String("payment.id", id))

	var p models.Payment
	err := r.db.QueryRow(
		`SELECT id, invoice_id, gateway, amount, currency, status, reference_id, created, updated
         FROM payments WHERE id=$1`, id,
	).Scan(&p.ID, &p.InvoiceID, &p.Gateway, &p.Amount, &p.Currency, &p.Status, &p.ReferenceID, &p.Created, &p.Updated)
	if err == sql.ErrNoRows {
		span.RecordError(err)
		return nil, errors.New("payment not found")
	}
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	span.SetAttributes(
		attribute.String("invoice.id", p.InvoiceID),
		attribute.String("gateway", p.Gateway),
		attribute.Float64("amount", p.Amount),
		attribute.String("currency", p.Currency),
		attribute.String("payment.status", p.Status),
	)

	return &p, nil
}
