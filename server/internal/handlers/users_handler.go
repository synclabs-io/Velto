package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/synclabs-io/Velto/internal/application/commands"
	handlers_body "github.com/synclabs-io/Velto/internal/handlers/body"
	http_response "github.com/synclabs-io/Velto/internal/http"
	context_response "github.com/synclabs-io/Velto/internal/http/context"
	mappers_errors "github.com/synclabs-io/Velto/internal/http/mappers"
)

type IUsersService interface {
	CreateUser(ctx context.Context, cmd *commands.CreateUserCommand) (*commands.CreateUserReturnCommand, error)
}

type UsersHandler struct {
	srv IUsersService
}

func NewUsersHandler(srv IUsersService) *UsersHandler {
	return &UsersHandler{srv: srv}
}

func (h *UsersHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req handlers_body.RegisterBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http_response.SendError(w, http.StatusBadRequest, err.Error())
		return
	}

	ip, ok := context_response.ClientIP(r.Context())
	if !ok {
		http_response.SendError(w, http.StatusInternalServerError, "не удалось обработать запрос")
		return
	}

	resp, err := h.srv.CreateUser(r.Context(), &commands.CreateUserCommand{
		Username:  req.Username,
		Password:  req.Password,
		IP:        ip,
		UserAgent: r.UserAgent(),
	})
	if err != nil {
		mapped := mappers_errors.MapRegistrationError(err)
		http_response.SendJSON(w, mapped.Status, mapped)
		return
	}

	http_response.SendJSON(w, http.StatusCreated, resp)
}
