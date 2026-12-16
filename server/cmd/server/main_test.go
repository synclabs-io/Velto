package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/synclabs-io/Velto/internal/application/commands"
	"github.com/synclabs-io/Velto/internal/config"
	domainerrors "github.com/synclabs-io/Velto/internal/domain/errors"
	"github.com/synclabs-io/Velto/internal/handlers"
	"github.com/synclabs-io/Velto/internal/middlewares"
)

type usersServiceStub struct {
	command *commands.CreateUserCommand
	err     error
}

func (s *usersServiceStub) CreateUser(_ context.Context, cmd *commands.CreateUserCommand) (*commands.CreateUserReturnCommand, error) {
	s.command = cmd
	if s.err != nil {
		return nil, s.err
	}
	return &commands.CreateUserReturnCommand{Success: true}, nil
}

func TestRegistrationRoutePassesRequestMetadata(t *testing.T) {
	service := &usersServiceStub{}
	router := newRouter(handlers.NewUsersHandler(service), &middlewares.UsersMiddleware{}, 65536)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(
		`{"username":"alex_01","password":"example long password"}`,
	))
	req.RemoteAddr = "[2001:db8::1]:54321"
	req.Header.Set("User-Agent", "Velto-test/1.0")
	req.Header.Set("X-Forwarded-For", "198.51.100.1")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)

	if response.Code != http.StatusCreated {
		t.Fatalf("статус %d: %s", response.Code, response.Body.String())
	}
	if service.command == nil || service.command.IP != "2001:db8::1" || service.command.UserAgent != "Velto-test/1.0" {
		t.Fatalf("неожиданные метаданные: %+v", service.command)
	}
	if service.command.Username != "alex_01" || service.command.Password != "example long password" {
		t.Fatal("тело запроса не передано сервису")
	}
}

func TestRegistrationRouteMapsConflict(t *testing.T) {
	service := &usersServiceStub{err: domainerrors.ErrUserAlreadyExists}
	router := newRouter(handlers.NewUsersHandler(service), &middlewares.UsersMiddleware{}, 65536)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(
		`{"username":"alex_01","password":"example long password"}`,
	))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	if response.Code != http.StatusConflict {
		t.Fatalf("ожидался 409, получен %d", response.Code)
	}
}

func TestRegistrationRouteLimitsBody(t *testing.T) {
	service := &usersServiceStub{}
	router := newRouter(handlers.NewUsersHandler(service), &middlewares.UsersMiddleware{}, 32)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(
		`{"username":"alex_01","password":"`+strings.Repeat("a", 100)+`"}`,
	))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	if response.Code != http.StatusBadRequest || service.command != nil {
		t.Fatal("слишком большое тело не должно доходить до сервиса")
	}
}

func TestHealthRoute(t *testing.T) {
	router := newRouter(nil, &middlewares.UsersMiddleware{}, 65536)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))
	var body map[string]string
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusOK || body["status"] != "ok" {
		t.Fatal("неожиданный ответ health")
	}
}

func TestConnectPostgresDoesNotExposeURL(t *testing.T) {
	_, err := connectPostgres(context.Background(), config.PostgresConfig{
		URL: "postgres://user:example-secret@%zz/velto",
	})
	if err == nil || strings.Contains(err.Error(), "example-secret") {
		t.Fatal("ошибка не должна содержать пароль подключения")
	}
}

func TestRegistrationRouteDoesNotExposeInternalError(t *testing.T) {
	service := &usersServiceStub{err: errors.New("private database details")}
	router := newRouter(handlers.NewUsersHandler(service), &middlewares.UsersMiddleware{}, 65536)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{}`)))
	if response.Code != http.StatusInternalServerError || strings.Contains(response.Body.String(), "private database details") {
		t.Fatal("внутренняя ошибка не должна попадать в HTTP-ответ")
	}
}

func TestRegistrationCORS(t *testing.T) {
	for _, origin := range []string{"http://localhost:1420", "http://127.0.0.1:1420", "tauri://localhost", "http://tauri.localhost", "https://tauri.localhost"} {
		t.Run(origin, func(t *testing.T) {
			service := &usersServiceStub{}
			router := newRouter(handlers.NewUsersHandler(service), &middlewares.UsersMiddleware{}, 65536, origin)
			req := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/register", nil)
			req.Header.Set("Origin", origin)
			req.Header.Set("Access-Control-Request-Method", http.MethodPost)
			req.Header.Set("Access-Control-Request-Headers", "content-type,authorization")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, req)
			if response.Header().Get("Access-Control-Allow-Origin") != origin || service.command != nil {
				t.Fatal("preflight должен разрешать origin клиента, не вызывая сервис")
			}
		})
	}
	t.Run("чужой origin", func(t *testing.T) {
		router := newRouter(nil, &middlewares.UsersMiddleware{}, 65536, "http://localhost:1420")
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/register", nil)
		req.Header.Set("Origin", "https://unrelated.example")
		req.Header.Set("Access-Control-Request-Method", http.MethodPost)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		if response.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatal("чужой origin не должен быть разрешён")
		}
	})
}
