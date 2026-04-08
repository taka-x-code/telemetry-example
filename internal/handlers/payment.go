package handlers

import (
	"encoding/json"
	"net/http"

	"go.opentelemetry.io/otel/attribute"
)

func (h *handler) MakePayment(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "MakePayment")
	defer span.End()

	var req struct {
		InvoiceID   string  `json:"invoice_id"`
		Gateway     string  `json:"gateway"`
		Amount      float64 `json:"amount"`
		Currency    string  `json:"currency"`
		ReferenceID string  `json:"reference_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.String("error", "invalid request payload"))
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	// Attach attributes for observability
	span.SetAttributes(
		attribute.String("invoice.id", req.InvoiceID),
		attribute.String("gateway", req.Gateway),
		attribute.Float64("amount", req.Amount),
		attribute.String("currency", req.Currency),
		attribute.String("reference.id", req.ReferenceID),
	)

	payment, err := h.repo.CreatePayment(ctx, req.InvoiceID, req.Gateway, req.Amount, req.Currency, req.ReferenceID)
	if err != nil {
		span.RecordError(err)
		http.Error(w, "failed to create payment", http.StatusInternalServerError)
		return
	}

	span.SetAttributes(attribute.String("payment.id", payment.ID))

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(payment); err != nil {
		span.RecordError(err)
	}
}

func (h *handler) CheckPaymentStatus(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "CheckPaymentStatus")
	defer span.End()

	id := r.URL.Query().Get("id")
	if id == "" {
		span.SetAttributes(attribute.String("error", "missing payment id"))
		http.Error(w, "missing payment id", http.StatusBadRequest)
		return
	}
	span.SetAttributes(attribute.String("payment.id", id))

	payment, err := h.repo.GetPaymentByID(ctx, id)
	if err != nil {
		span.RecordError(err)
		http.Error(w, "payment not found", http.StatusNotFound)
		return
	}

	span.SetAttributes(attribute.String("payment.status", payment.Status))

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(payment); err != nil {
		span.RecordError(err)
	}
}
