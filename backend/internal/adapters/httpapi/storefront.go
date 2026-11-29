package httpapi

import (
	"io/fs"
	"net/http"
)

// WithStorefront serve o Vite na mesma origem da API.
func WithStorefront(api http.Handler, dist fs.FS) http.Handler {
	mux := http.NewServeMux()
	servePage := func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, dist, "index.html")
	}
	mux.HandleFunc("GET /{$}", servePage)
	mux.HandleFunc("GET /pedidos", servePage)
	files := http.FileServerFS(dist)
	mux.Handle("GET /assets/{file}", files)
	mux.Handle("GET /covers/{file}", files)
	mux.Handle("/", api)
	return mux
}
