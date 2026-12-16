package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	HTTP           HTTPConfig     `envPrefix:"HTTP_"`
	Postgres       PostgresConfig `envPrefix:"POSTGRES_"`
	Redis          RedisConfig    `envPrefix:"REDIS_"`
	Argon2         Argon2Config   `envPrefix:"ARGON2_"`
	SessionTTL     time.Duration  `env:"SESSION_TTL" envDefault:"168h"`
	StartupTimeout time.Duration  `env:"STARTUP_TIMEOUT" envDefault:"10s"`
	LogLevel       slog.Level     `env:"LOG_LEVEL" envDefault:"INFO"`
}

type HTTPConfig struct {
	AllowedOrigins    []string      `env:"ALLOWED_ORIGINS" envDefault:"http://localhost:1420,http://127.0.0.1:1420,tauri://localhost,http://tauri.localhost,https://tauri.localhost"`
	Addr              string        `env:"ADDR" envDefault:"127.0.0.1:8080"`
	ReadHeaderTimeout time.Duration `env:"READ_HEADER_TIMEOUT" envDefault:"5s"`
	ReadTimeout       time.Duration `env:"READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout      time.Duration `env:"WRITE_TIMEOUT" envDefault:"15s"`
	IdleTimeout       time.Duration `env:"IDLE_TIMEOUT" envDefault:"60s"`
	ShutdownTimeout   time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"15s"`
	MaxBodyBytes      int64         `env:"MAX_BODY_BYTES" envDefault:"65536"`
}

type PostgresConfig struct {
	URL             string        `env:"URL,required,notEmpty"`
	MaxConns        int32         `env:"MAX_CONNS" envDefault:"10"`
	MinConns        int32         `env:"MIN_CONNS" envDefault:"0"`
	MaxConnLifetime time.Duration `env:"MAX_CONN_LIFETIME" envDefault:"1h"`
	MaxConnIdleTime time.Duration `env:"MAX_CONN_IDLE_TIME" envDefault:"30m"`
}

type RedisConfig struct {
	Addr         string        `env:"ADDR,notEmpty" envDefault:"127.0.0.1:6379"`
	Password     string        `env:"PASSWORD"`
	DB           int           `env:"DB" envDefault:"0"`
	MaxRetries   int           `env:"MAX_RETRIES" envDefault:"3"`
	DialTimeout  time.Duration `env:"DIAL_TIMEOUT" envDefault:"5s"`
	ReadTimeout  time.Duration `env:"READ_TIMEOUT" envDefault:"5s"`
	WriteTimeout time.Duration `env:"WRITE_TIMEOUT" envDefault:"5s"`
	PoolSize     int           `env:"POOL_SIZE" envDefault:"10"`
}

type Argon2Config struct {
	Memory      uint32 `env:"MEMORY" envDefault:"65536"`
	Iterations  uint32 `env:"ITERATIONS" envDefault:"3"`
	Parallelism uint8  `env:"PARALLELISM" envDefault:"2"`
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, errors.New("не удалось загрузить .env: проверь доступ к файлу и его синтаксис")
	}

	return load(env.Options{})
}

func load(options env.Options) (*Config, error) {
	var cfg Config
	if err := env.ParseWithOptions(&cfg, options); err != nil {
		return nil, fmt.Errorf("чтение конфигурации из окружения: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("проверка конфигурации: %w", err)
	}

	return &cfg, nil
}

func (c Config) validate() error {
	if len(c.HTTP.AllowedOrigins) == 0 {
		return fmt.Errorf("HTTP_ALLOWED_ORIGINS должен содержать разрешённые origins клиента")
	}
	_, port, err := net.SplitHostPort(c.HTTP.Addr)
	if err != nil {
		return fmt.Errorf("HTTP_ADDR должен иметь формат host:port")
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 0 || portNumber > 65535 {
		return fmt.Errorf("HTTP_ADDR содержит некорректный порт")
	}

	durations := []struct {
		name  string
		value time.Duration
	}{
		{"HTTP_READ_HEADER_TIMEOUT", c.HTTP.ReadHeaderTimeout},
		{"HTTP_READ_TIMEOUT", c.HTTP.ReadTimeout},
		{"HTTP_WRITE_TIMEOUT", c.HTTP.WriteTimeout},
		{"HTTP_IDLE_TIMEOUT", c.HTTP.IdleTimeout},
		{"HTTP_SHUTDOWN_TIMEOUT", c.HTTP.ShutdownTimeout},
		{"POSTGRES_MAX_CONN_LIFETIME", c.Postgres.MaxConnLifetime},
		{"POSTGRES_MAX_CONN_IDLE_TIME", c.Postgres.MaxConnIdleTime},
		{"REDIS_DIAL_TIMEOUT", c.Redis.DialTimeout},
		{"REDIS_READ_TIMEOUT", c.Redis.ReadTimeout},
		{"REDIS_WRITE_TIMEOUT", c.Redis.WriteTimeout},
		{"SESSION_TTL", c.SessionTTL},
		{"STARTUP_TIMEOUT", c.StartupTimeout},
	}
	for _, duration := range durations {
		if duration.value <= 0 {
			return fmt.Errorf("%s должен быть больше нуля", duration.name)
		}
	}

	if c.HTTP.MaxBodyBytes <= 0 {
		return fmt.Errorf("HTTP_MAX_BODY_BYTES должен быть больше нуля")
	}
	if c.Postgres.MaxConns <= 0 || c.Postgres.MinConns < 0 || c.Postgres.MinConns > c.Postgres.MaxConns {
		return fmt.Errorf("пул PostgreSQL требует 0 <= MIN_CONNS <= MAX_CONNS и MAX_CONNS > 0")
	}
	if c.Redis.DB < 0 || c.Redis.PoolSize <= 0 || c.Redis.MaxRetries < -1 {
		return fmt.Errorf("некорректные REDIS_DB, REDIS_POOL_SIZE или REDIS_MAX_RETRIES")
	}
	if c.Argon2.Parallelism == 0 || c.Argon2.Iterations == 0 || c.Argon2.Memory < 8*uint32(c.Argon2.Parallelism) {
		return fmt.Errorf("Argon2 требует ITERATIONS > 0, PARALLELISM > 0 и MEMORY >= 8 * PARALLELISM")
	}

	return nil
}
