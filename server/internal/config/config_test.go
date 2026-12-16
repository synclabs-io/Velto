package config

import (
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/caarlos0/env/v11"
)

func TestLoadDefaults(t *testing.T) {
	cfg, err := load(env.Options{Environment: map[string]string{
		"POSTGRES_URL": "postgres://localhost/velto",
		"REDIS_ADDR":   "",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.Addr != "127.0.0.1:8080" || cfg.SessionTTL != 168*time.Hour {
		t.Fatalf("неожиданные настройки HTTP или сессии: %s, %s", cfg.HTTP.Addr, cfg.SessionTTL)
	}
	if cfg.LogLevel != slog.LevelInfo || cfg.Redis.Addr != "127.0.0.1:6379" {
		t.Fatal("значения по умолчанию не применены")
	}
}

func TestLoadOverrides(t *testing.T) {
	cfg, err := load(env.Options{Environment: map[string]string{
		"POSTGRES_URL":       "postgres://localhost/velto",
		"HTTP_ADDR":          "0.0.0.0:9090",
		"HTTP_READ_TIMEOUT":  "25s",
		"SESSION_TTL":        "24h",
		"REDIS_DB":           "2",
		"POSTGRES_MAX_CONNS": "20",
		"ARGON2_PARALLELISM": "4",
		"LOG_LEVEL":          "DEBUG",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.Addr != "0.0.0.0:9090" || cfg.HTTP.ReadTimeout != 25*time.Second || cfg.SessionTTL != 24*time.Hour {
		t.Fatal("строки или длительности не прочитаны из окружения")
	}
	if cfg.Redis.DB != 2 || cfg.Postgres.MaxConns != 20 || cfg.Argon2.Parallelism != 4 || cfg.LogLevel != slog.LevelDebug {
		t.Fatal("числа или уровень логирования не прочитаны из окружения")
	}
}

func TestLoadRejectsInvalidConfig(t *testing.T) {
	cases := []struct {
		name  string
		key   string
		value string
	}{
		{"пустой URL базы", "POSTGRES_URL", ""},
		{"адрес без порта", "HTTP_ADDR", "localhost"},
		{"некорректный порт", "HTTP_ADDR", "localhost:70000"},
		{"некорректная длительность", "SESSION_TTL", "tomorrow"},
		{"бессрочная сессия", "SESSION_TTL", "0s"},
		{"отрицательный таймаут", "HTTP_READ_TIMEOUT", "-1s"},
		{"нулевой размер тела", "HTTP_MAX_BODY_BYTES", "0"},
		{"отрицательный индекс Redis", "REDIS_DB", "-1"},
		{"нулевой пул", "POSTGRES_MAX_CONNS", "0"},
		{"минимальный пул больше максимального", "POSTGRES_MIN_CONNS", "11"},
		{"некорректный уровень логирования", "LOG_LEVEL", "LOUD"},
		{"нулевое число проходов Argon2", "ARGON2_ITERATIONS", "0"},
		{"нулевой параллелизм Argon2", "ARGON2_PARALLELISM", "0"},
		{"недостаточно памяти Argon2", "ARGON2_MEMORY", "1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := load(env.Options{Environment: map[string]string{
				"POSTGRES_URL": "postgres://localhost/velto",
				tc.key:         tc.value,
			}})
			if err == nil {
				t.Fatal("ожидалась ошибка конфигурации")
			}
		})
	}
}

func TestLoadRequiresPostgresURL(t *testing.T) {
	_, err := load(env.Options{Environment: map[string]string{}})
	if err == nil || !strings.Contains(err.Error(), "POSTGRES_URL") {
		t.Fatal("ожидалась ошибка обязательной переменной POSTGRES_URL")
	}
}

func TestLoadDotEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, key := range []string{"POSTGRES_URL", "VELTO_TEST_DB_HOST", "REDIS_ADDR"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	content := "VELTO_TEST_DB_HOST=localhost\n" +
		"POSTGRES_URL=postgres://${VELTO_TEST_DB_HOST}/velto\n" +
		"REDIS_ADDR=127.0.0.1:6380\n"
	if err := os.WriteFile(".env", []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Postgres.URL != "postgres://localhost/velto" || cfg.Redis.Addr != "127.0.0.1:6380" {
		t.Fatal(".env не загружен или подстановка переменных не выполнена")
	}

	t.Setenv("POSTGRES_URL", "postgres://external/velto")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Postgres.URL != "postgres://external/velto" {
		t.Fatal(".env не должен перезаписывать переменные процесса")
	}
}

func TestLoadWithoutDotEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("POSTGRES_URL", "postgres://localhost/velto")
	if _, err := Load(); err != nil {
		t.Fatalf("должен работать запуск из окружения без .env: %v", err)
	}
}

func TestLoadRejectsMalformedDotEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile(".env", []byte("POSTGRES_URL=\"unterminated\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil {
		t.Fatal("ожидалась ошибка некорректного файла .env")
	}
}
