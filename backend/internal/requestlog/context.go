package requestlog

import "context"

type idKey struct{}

// WithID associa o ID do acesso HTTP ao contexto passado aos adaptadores.
func WithID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, idKey{}, id)
}

// ID retorna o ID do acesso HTTP, se houver.
func ID(ctx context.Context) string {
	id, _ := ctx.Value(idKey{}).(string)
	return id
}
