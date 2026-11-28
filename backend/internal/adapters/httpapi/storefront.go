package httpapi

import (
	"io/fs"
	"net/http"
)

// WithStorefront serve o Vite na mesma origem da API.
func WithStorefront(api http.Handler, dist fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, dist, "index.html")
	})
	mux.Handle("GET /assets/{file}", http.FileServerFS(dist))
	mux.Handle("/", api)
	return mux
}
