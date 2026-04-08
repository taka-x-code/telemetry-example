package server

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/taka-x-code/telemetry-example/internal/database"
	"github.com/taka-x-code/telemetry-example/internal/handlers"
	"github.com/taka-x-code/telemetry-example/pkg/metrics"
	"github.com/taka-x-code/telemetry-example/pkg/telemetry"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

type Server struct {
	HttpServer *http.Server
}

func New(repo database.Repository) *Server {
	handler := handlers.New(repo)
	mux := http.NewServeMux()

	// Product routes
	mux.HandleFunc("GET /products", handler.ListProducts)
	mux.HandleFunc("GET /products/detail", handler.DetailProduct)

	// Invoice & checkout routes
	mux.HandleFunc("POST /invoice/create", handler.CreateInvoice)
	mux.HandleFunc("GET /invoice/check", handler.CheckInvoice)

	mux.HandleFunc("POST /checkout/item", handler.CheckoutItem)
	mux.HandleFunc("GET /checkout/status", handler.CheckoutStatus)

	// Payment routes
	mux.HandleFunc("POST /payment/make", handler.MakePayment)
	mux.HandleFunc("GET /payment/status", handler.CheckPaymentStatus)

	// Expose Prometheus metrics endpoint
	mux.Handle("/metrics", metrics.Handler())

	// Wrap mux with metrics middleware + otel tracing
	wrapped := metrics.Middleware(mux)
	wrapped = otelhttp.NewHandler(wrapped, "/")

	return &Server{
		HttpServer: &http.Server{
			Addr:    ":8081",
			Handler: wrapped,
		},
	}
}

func (s *Server) Run() {
	// Channel for OS signals
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	otelShutdown, err := telemetry.SetupOTelSDK(context.Background())
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect telemetry")
	}

	// Handle shutdown properly so nothing leaks.
	defer func() {
		err = errors.Join(err, otelShutdown(context.Background()))
	}()

	srvErr := make(chan error, 1)
	go func() {
		log.Info().Msg("🚀 API service running on :8081")
		if err := s.HttpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error().Err(err).Msg("API server failed")
			srvErr <- err
		}
	}()

	<-stop
	log.Info().Msg("Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Wait for interruption.
	select {
	case err = <-srvErr:
		// Error when starting HTTP server.
		log.Error().Err(err).Msg("Forced shutdown")
	case <-ctx.Done():
		// Wait for first CTRL+C.
		// Stop receiving signal notifications as soon as possible.
		cancel()
	}

	if err := s.HttpServer.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Forced shutdown")
	}

	log.Info().Msg("Server stopped cleanly")
}
