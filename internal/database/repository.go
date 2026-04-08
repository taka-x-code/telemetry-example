package database

import (
	"context"
	"database/sql"

	"github.com/taka-x-code/telemetry-example/internal/models"
	"go.opentelemetry.io/otel"
)

var tracer = otel.Tracer("ecommerce-api/database")

type repo struct {
	db *sql.DB
}

type Repository interface {
	// Products
	GetAllProducts(ctx context.Context) ([]models.Product, error)
	GetProductByID(ctx context.Context, id string) (*models.Product, error)

	// Invoices
	CreateInvoice(ctx context.Context, items []string) (*models.Invoice, error)
	GetInvoiceByID(ctx context.Context, id string) (*models.Invoice, error)

	// Checkout
	AddCheckoutItem(ctx context.Context, invoiceID, productID string) error
	GetCheckoutStatus(ctx context.Context, invoiceID string) (*models.Invoice, error)

	// Payments
	CreatePayment(ctx context.Context, invoiceID, gateway string, amount float64, currency, referenceID string) (*models.Payment, error)
	GetPaymentByID(ctx context.Context, id string) (*models.Payment, error)
	UpdatePaymentStatus(ctx context.Context, paymentID, status string) error
}

func New(db *sql.DB) Repository {
	return &repo{db: db}
}
