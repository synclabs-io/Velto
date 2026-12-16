package middlewares

import (
	"net"
	"net/http"

	http_response "github.com/synclabs-io/Velto/internal/http"
	context_response "github.com/synclabs-io/Velto/internal/http/context"
)

type UsersMiddleware struct{}

func (m *UsersMiddleware) ClientIP(next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			http_response.SendJSON(w, http.StatusInternalServerError, "не удалось определить IP-адрес")
			return
		}

		ctx := context_response.WithClientIP(r.Context(), ip)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}
