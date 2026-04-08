package handlers

import (
	"encoding/json"
	"net/http"

	"go.opentelemetry.io/otel/attribute"
)

func (h *handler) CreateInvoice(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "CreateInvoice")
	defer span.End()

	var req struct {
		Items []string `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.String("error", "invalid request payload"))
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	span.SetAttributes(attribute.Int("items.count", len(req.Items)))

	invoice, err := h.repo.CreateInvoice(ctx, req.Items)
	if err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.String("error", "failed to create invoice"))
		http.Error(w, "could not create invoice", http.StatusInternalServerError)
		return
	}

	span.SetAttributes(attribute.String("invoice.id", invoice.ID))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(invoice); err != nil {
		span.RecordError(err)
	}
}

func (h *handler) CheckInvoice(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "CheckInvoice")
	defer span.End()

	invoiceID := r.URL.Query().Get("id")
	if invoiceID == "" {
		span.SetAttributes(attribute.String("error", "missing invoice id"))
		http.Error(w, "missing invoice id", http.StatusBadRequest)
		return
	}
	span.SetAttributes(attribute.String("invoice.id", invoiceID))

	invoice, err := h.repo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		span.RecordError(err)
		http.Error(w, "could not fetch invoice", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(invoice); err != nil {
		span.RecordError(err)
	}
}

func (h *handler) CheckoutItem(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "CheckoutItem")
	defer span.End()

	var req struct {
		InvoiceID string `json:"invoice_id"`
		Product   string `json:"product"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.String("error", "invalid request payload"))
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	span.SetAttributes(
		attribute.String("invoice.id", req.InvoiceID),
		attribute.String("product", req.Product),
	)

	if err := h.repo.AddCheckoutItem(ctx, req.InvoiceID, req.Product); err != nil {
		span.RecordError(err)
		http.Error(w, "could not checkout item", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(req); err != nil {
		span.RecordError(err)
	}
}

func (h *handler) CheckoutStatus(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "CheckoutStatus")
	defer span.End()

	invoiceID := r.URL.Query().Get("id")
	if invoiceID == "" {
		span.SetAttributes(attribute.String("error", "missing invoice id"))
		http.Error(w, "missing invoice id", http.StatusBadRequest)
		return
	}
	span.SetAttributes(attribute.String("invoice.id", invoiceID))

	status, err := h.repo.GetCheckoutStatus(ctx, invoiceID)
	if err != nil {
		span.RecordError(err)
		http.Error(w, "could not fetch checkout status", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(status); err != nil {
		span.RecordError(err)
	}
}
