package handlers

import (
	"net/http"

	"github.com/taka-x-code/telemetry-example/internal/database"
	"go.opentelemetry.io/otel"
)

var tracer = otel.Tracer("ecommerce-api/handlers")

type handler struct {
	repo database.Repository
}

type Handler interface {
	ListProducts(w http.ResponseWriter, r *http.Request)
	DetailProduct(w http.ResponseWriter, r *http.Request)

	CreateInvoice(w http.ResponseWriter, r *http.Request)
	CheckInvoice(w http.ResponseWriter, r *http.Request)
	CheckoutItem(w http.ResponseWriter, r *http.Request)
	CheckoutStatus(w http.ResponseWriter, r *http.Request)

	MakePayment(w http.ResponseWriter, r *http.Request)
	CheckPaymentStatus(w http.ResponseWriter, r *http.Request)
}

func New(repo database.Repository) Handler {
	return &handler{repo}
}
