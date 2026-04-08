package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/otel/attribute"
)

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "ListProducts")
	defer span.End()

	products, err := h.repo.GetAllProducts(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.String("error", "failed to fetch products"))
		http.Error(w, "failed to fetch products", http.StatusInternalServerError)
		return
	}

	span.SetAttributes(attribute.Int("products.count", len(products)))

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(products); err != nil {
		span.RecordError(err)
		log.Error().Err(err).Msg("failed to encode products response")
	}
}

func (h *handler) DetailProduct(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "DetailProduct")
	defer span.End()

	id := r.URL.Query().Get("id")
	if id == "" {
		span.SetAttributes(attribute.String("error", "missing product id"))
		http.Error(w, "missing product id", http.StatusBadRequest)
		return
	}
	span.SetAttributes(attribute.String("product.id", id))

	product, err := h.repo.GetProductByID(ctx, id)
	if err != nil {
		span.RecordError(err)
		http.Error(w, "product not found", http.StatusNotFound)
		return
	}

	span.SetAttributes(attribute.String("product.name", product.Name))

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(product); err != nil {
		span.RecordError(err)
		log.Error().Err(err).Msg("failed to encode product response")
	}
}
