// @title Irteya API
// @version 1.0
// @description REST API for users, products, and orders.
// @host localhost:8080
// @BasePath /
package main

import (
	"context"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"irteya/config"
	_ "irteya/docs" // Swagger generated docs
	"irteya/internal/api"
	"irteya/internal/api/middleware"
	"irteya/internal/repository"
	"irteya/internal/repository/postgres"
	"irteya/internal/service"

	"github.com/joho/godotenv"

	httpSwagger "github.com/swaggo/http-swagger"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"golang.org/x/sync/errgroup"
)

func main() {
	// Load .env so config sees PG_* and other vars when running locally (Docker Compose injects env via env_file).
	_ = godotenv.Load()

	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	// Root context cancelled on SIGINT/SIGTERM; propagated to all components for graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := postgres.NewDB(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := repository.NewRepository(db)
	userSvc := &service.UserService{UserRepo: repo}
	productSvc := &service.ProductService{ProductRepo: repo}
	orderSvc := &service.OrderService{OrderRepo: repo, ProductRepo: repo, UserRepo: repo}

	router := api.NewRouter(logger, userSvc, productSvc, orderSvc)
	router.Get("/swagger/*", httpSwagger.WrapHandler)

	tracerShutdown, err := middleware.InitTracer(ctx, "irteya", nil)
	if err != nil {
		log.Fatalf("telemetry: %v", err)
	}
	defer func() {
		if err := tracerShutdown(context.Background()); err != nil {
			logger.Error("tracer shutdown", slog.Any("error", err))
		}
	}()

	handler := otelhttp.NewHandler(router, "irteya",
		otelhttp.WithServerName("irteya"),
		otelhttp.WithSpanNameFormatter(func(operation string, r *http.Request) string {
			if r.URL.Path != "" {
				return r.Method + " " + r.URL.Path
			}
			return operation
		}),
	)
	srv := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: handler,
		// BaseContext propagates shutdown context to each request so long-running handlers can exit on signal.
		BaseContext: func(_ net.Listener) context.Context { return ctx },
	}

	g, gCtx := errgroup.WithContext(ctx)
	g.Go(func() error {
		logger.Info("server listening", slog.String("addr", cfg.HTTPAddr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			return err
		}
		return nil
	})
	g.Go(func() error {
		<-gCtx.Done()
		logger.Info("shutting down")
		return srv.Shutdown(context.Background())
	})

	if err := g.Wait(); err != nil {
		logger.Error("exit reason", slog.Any("error", err))
	}
}
