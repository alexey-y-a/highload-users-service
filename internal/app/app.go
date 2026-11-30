package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/alexey-y-a/highload-users-service/internal/audit"
	"github.com/alexey-y-a/highload-users-service/internal/config"
	exporthandler "github.com/alexey-y-a/highload-users-service/internal/handler/export"
	userhandler "github.com/alexey-y-a/highload-users-service/internal/handler/user"
	"github.com/alexey-y-a/highload-users-service/internal/logger"
	"github.com/alexey-y-a/highload-users-service/internal/middleware"
	"github.com/alexey-y-a/highload-users-service/internal/repository/memory"
	exportservice "github.com/alexey-y-a/highload-users-service/internal/service/export"
	userservice "github.com/alexey-y-a/highload-users-service/internal/service/user"
	s3storage "github.com/alexey-y-a/highload-users-service/internal/storage/s3"
	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"golang.org/x/time/rate"
)

func Run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := logger.New(cfg.GetLogLevel(), cfg.GetLogFormat())

	auditRecorder := audit.NewRecorder(log, 1000)
	defer auditRecorder.Stop()

	limiter := rate.NewLimiter(rate.Limit(cfg.GetRateLimitRPS()), cfg.GetRateLimitBurst())

	router := mux.NewRouter()
	router.HandleFunc("/healthz", healthzHandler).Methods(http.MethodGet)

	userRepo := memory.NewInMemoryUserRepository()
	userService := userservice.NewService(userRepo, auditRecorder)
	userHandler := userhandler.NewHandler(userService, log)
	userHandler.RegisterRoutes(router)

	s3Client, err := s3storage.NewClient(s3storage.Config{
		Endpoint:  cfg.GetS3Config().Endpoint,
		AccessKey: cfg.GetS3Config().AccessKey,
		SecretKey: cfg.GetS3Config().SecretKey,
		Bucket:    cfg.GetS3Config().Bucket,
		Region:    cfg.GetS3Config().Region,
		UseSSL:    cfg.GetS3Config().UseSSL,
	})
	if err != nil {
		log.WithError(err).Warn("s3 client is disabled")
	}

	var storage exportservice.Storage

	if s3Client != nil {
		ensureCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		ensureErr := s3Client.EnsureBucket(ensureCtx)
		cancel()

		if ensureErr != nil {
			log.WithError(ensureErr).Warn("s3 bucket is not ready, export disabled")
			s3Client = nil
		}
	}

	if s3Client != nil {
		storage = s3Client
	}

	exportService := exportservice.NewService(userService, storage)
	exportHandler := exporthandler.NewHandler(exportService, log)
	exportHandler.RegisterRoutes(router)

	router.Handle("/metrics", promhttp.Handler()).Methods(http.MethodGet)

	handler := middleware.Chain(
		router,
		middleware.RequestID(),
		middleware.Logging(log),
		middleware.Metrics(),
		middleware.RateLimit(limiter),
		middleware.Recover(log),
	)

	server := &http.Server{
		Addr:              cfg.GetServerAddr(),
		Handler:           handler,
		ReadTimeout:       5 * time.Second,
		ReadHeaderTimeout: 3 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.WithFields(logger.Fields{
		"addr": cfg.GetServerAddr(),
	}).Info("application starting")

	serverErr := make(chan error, 1)

	go func() {
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		return normalizeServerError(err)
	case <-ctx.Done():
	}

	log.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = server.Shutdown(shutdownCtx)
	if err != nil {
		return fmt.Errorf("shutdown http server: %w", err)
	}

	err = <-serverErr
	if err != nil {
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("http server: %w", err)
		}
	}

	log.Info("application stopped")

	return nil
}

func normalizeServerError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return fmt.Errorf("http server: %w", err)
}

func healthzHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
