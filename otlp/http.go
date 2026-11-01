package otlp

import (
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func NewHTTPHandler(
	mux *http.ServeMux,
	register func(handleFunc func(pattern string, handlerFunc func(http.ResponseWriter, *http.Request))),
) http.Handler {
	// mux.HandleFunc is enough: otelhttp picks up the matched pattern
	// from r.Pattern and sets http.route itself.
	register(mux.HandleFunc)

	// Add HTTP instrumentation for the whole server.
	return otelhttp.NewHandler(mux, "/")
}
