package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/Imagen2dragon/addis-eats-api/internal/auth"
	"github.com/Imagen2dragon/addis-eats-api/internal/menu"
	"github.com/Imagen2dragon/addis-eats-api/internal/order"
	"github.com/Imagen2dragon/addis-eats-api/internal/storage"
	"github.com/Imagen2dragon/addis-eats-api/internal/user"
	"golang.org/x/time/rate"
)

const version = "1.0.0"

// @title                       Addis Eats API
// @version                     1.0
// @description                 Food delivery REST API for Addis Ababa.
// @host                        localhost:8080
// @BasePath                    /
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization

type config struct {
	addr             string
	env              string
	origins          []string
	jwtSecret        string
	uploadDir        string
	maxUploadBytes   int64
	rateLimitEnabled bool
}

type application struct {
	config       config
	logger       *slog.Logger
	dishes       menu.DishStore
	orders       order.Store
	users        user.Store
	files        storage.Store
	auth         *auth.Manager
	tokens       *auth.RefreshStore
	apiLimiter   *rateLimiterStore
	loginLimiter *rateLimiterStore
}

func loadConfig() config {
	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "production"
	}

	rawOrigins := os.Getenv("CORS_ORIGINS")
	if rawOrigins == "" {
		rawOrigins = "http://localhost:3000"
	}
	var origins []string
	for _, o := range strings.Split(rawOrigins, ",") {
		if trimmed := strings.TrimSpace(o); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "uploads"
	}

	var maxUploadBytes int64 = 5 << 20
	if rawMax := os.Getenv("MAX_UPLOAD_BYTES"); rawMax != "" {
		if parsed, err := strconv.ParseInt(rawMax, 10, 64); err == nil && parsed > 0 {
			maxUploadBytes = parsed
		}
	}

	return config{
		addr:             addr,
		env:              env,
		origins:          origins,
		jwtSecret:        os.Getenv("JWT_SECRET"),
		uploadDir:        uploadDir,
		maxUploadBytes:   maxUploadBytes,
		rateLimitEnabled: true,
	}
}

func newLogger(env string) *slog.Logger {
	var handler slog.Handler
	if env == "development" {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	} else {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	}
	return slog.New(handler)
}

func main() {
	cfg := loadConfig()
	logger := newLogger(cfg.env)

	authMgr, err := auth.NewManager(cfg.jwtSecret)
	if err != nil {
		logger.Error("invalid JWT configuration", "err", err)
		os.Exit(1)
	}

	fileStore, err := storage.NewLocalStore(cfg.uploadDir)
	if err != nil {
		logger.Error("invalid upload storage configuration", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app := &application{
		config:       cfg,
		logger:       logger,
		dishes:       menu.NewMemoryStore(),
		orders:       order.NewMemoryStore(),
		users:        user.NewMemoryStore(),
		files:        fileStore,
		auth:         authMgr,
		tokens:       auth.NewRefreshStore(),
		apiLimiter:   newRateLimiterStore(ctx, rate.Limit(2), 4),
		loginLimiter: newRateLimiterStore(ctx, rate.Every(time.Minute/5), 5),
	}

	srv := &http.Server{
		Addr:         cfg.addr,
		Handler:      app.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	logger.Info("starting server",
		"addr", cfg.addr,
		"env", cfg.env,
		"version", version,
	)

	if err := srv.ListenAndServe(); err != nil {
		logger.Error("server exited", "err", err)
		os.Exit(1)
	}
}
