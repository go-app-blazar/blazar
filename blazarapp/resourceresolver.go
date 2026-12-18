package blazarapp

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type ResourceResolver struct {
	mux *http.ServeMux
}

var _ app.ResourceResolver = (*ResourceResolver)(nil)
var _ http.Handler = (*ResourceResolver)(nil)

func (r *ResourceResolver) Resolve(path string) string {
	slog.DebugContext(context.TODO(), "ResourceResolver.Resolve", "path", path)
	return path
}

func (r *ResourceResolver) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	slog.DebugContext(request.Context(), "ResourceResolver.ServeHTTP", "path", request.URL.Path)
	r.mux.ServeHTTP(writer, request)
}
