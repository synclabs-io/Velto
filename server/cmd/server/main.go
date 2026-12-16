package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/alexedwards/argon2id"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/synclabs-io/Velto/internal/application/services"
	"github.com/synclabs-io/Velto/internal/auth"
	"github.com/synclabs-io/Velto/internal/cache"
	"github.com/synclabs-io/Velto/internal/config"
	"github.com/synclabs-io/Velto/internal/handlers"
	httpresponse "github.com/synclabs-io/Velto/internal/http"
	"github.com/synclabs-io/Velto/internal/middlewares"
	"github.com/synclabs-io/Velto/internal/repositories"
	cacherepository "github.com/synclabs-io/Velto/internal/repositories/cache"
)

func main() {
	if err := run(); err != nil {
		slog.Error("сервер завершился с ошибкой", slog.Any("error", err))
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	startupCtx, cancelStartup := context.WithTimeout(ctx, cfg.StartupTimeout)
	defer cancelStartup()

	pool, err := connectPostgres(startupCtx, cfg.Postgres)
	if err != nil {
		return err
	}
	defer pool.Close()

	redisClient, err := cache.NewRedisClient(startupCtx, &cache.RedisOpts{
		Addr:         cfg.Redis.Addr,
		Password:     cfg.Redis.Password,
		DB:           cfg.Redis.DB,
		MaxRetries:   cfg.Redis.MaxRetries,
		DialTimeout:  cfg.Redis.DialTimeout,
		ReadTimeout:  cfg.Redis.ReadTimeout,
		WriteTimeout: cfg.Redis.WriteTimeout,
		PoolSize:     cfg.Redis.PoolSize,
	})
	if err != nil {
		return fmt.Errorf("подключение к Redis: %w", err)
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			logger.Error("закрытие Redis", slog.Any("error", err))
		}
	}()
	cancelStartup()

	hasher := auth.NewPasswordHasher(&argon2id.Params{
		Memory:      cfg.Argon2.Memory,
		Iterations:  cfg.Argon2.Iterations,
		Parallelism: cfg.Argon2.Parallelism,
		SaltLength:  16,
		KeyLength:   32,
	})
	userRepository := repositories.NewUsersRepository(pool)
	sessionRepository := cacherepository.NewSessionRepository(redisClient, cfg.SessionTTL)
	userService := services.NewUsersService(userRepository, sessionRepository, hasher, logger)
	userHandler := handlers.NewUsersHandler(userService)
	userMiddleware := &middlewares.UsersMiddleware{}

	router := newRouter(userHandler, userMiddleware, cfg.HTTP.MaxBodyBytes, cfg.HTTP.AllowedOrigins...)
	server := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           router,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	listener, err := net.Listen("tcp", cfg.HTTP.Addr)
	if err != nil {
		return fmt.Errorf("открытие HTTP-порта: %w", err)
	}
	if err := ctx.Err(); err != nil {
		_ = listener.Close()
		return err
	}

	serveErrors := make(chan error, 1)
	go func() {
		serveErrors <- server.Serve(listener)
	}()
	logger.Info("HTTP-сервер запущен", slog.String("addr", listener.Addr().String()))

	select {
	case err := <-serveErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("работа HTTP-сервера: %w", err)
		}
		return nil
	case <-ctx.Done():
		stop()
	}

	logger.Info("завершение HTTP-сервера")
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancelShutdown()
	if err := server.Shutdown(shutdownCtx); err != nil {
		_ = server.Close()
		return fmt.Errorf("завершение HTTP-сервера: %w", err)
	}
	if err := <-serveErrors; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("работа HTTP-сервера: %w", err)
	}

	logger.Info("сервер остановлен")
	return nil
}

func connectPostgres(ctx context.Context, cfg config.PostgresConfig) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, errors.New("некорректный POSTGRES_URL")
	}
	poolConfig.MaxConns = cfg.MaxConns
	poolConfig.MinConns = cfg.MinConns
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("создание пула PostgreSQL: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("подключение к PostgreSQL: %w", err)
	}
	return pool, nil
}

func newRouter(userHandler *handlers.UsersHandler, userMiddleware *middlewares.UsersMiddleware, maxBodyBytes int64, allowedOrigins ...string) http.Handler {
	router := chi.NewRouter()
	router.Use(chimiddleware.RequestID)
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: allowedOrigins,
		AllowedMethods: []string{http.MethodGet, http.MethodPost, http.MethodOptions},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type"},
		MaxAge:         300,
	}))
	router.Use(chimiddleware.Recoverer)
	router.Use(chimiddleware.RequestSize(maxBodyBytes))

	router.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		httpresponse.SendJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	router.Method(http.MethodPost, "/api/v1/auth/register",
		userMiddleware.ClientIP(http.HandlerFunc(userHandler.Register)),
	)

	return router
}
