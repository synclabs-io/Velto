package context_response

import "context"

type ClientIPKey struct{}

func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, ClientIPKey{}, ip)
}

func ClientIP(ctx context.Context) (string, bool) {
	ip, ok := ctx.Value(ClientIPKey{}).(string)
	return ip, ok
}
