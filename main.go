package main

import (
	"embed"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"
)

//go:embed templates/*.html
var templateFiles embed.FS

func main() {
	address := os.Getenv("APP_ADDR")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	path := os.Getenv("APP_DATA")
	if path == "" {
		path = "data/requests.json"
	}

	store, err := openStore(path)
	if err != nil {
		log.Fatal(err)
	}
	pages, err := template.ParseFS(templateFiles, "templates/*.html")
	if err != nil {
		log.Fatal(err)
	}

	app := &application{store: store, pages: pages}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.list)
	mux.HandleFunc("GET /requests/{id}", app.detail)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	app.registerEditRoutes(mux)

	server := &http.Server{
		Addr:              address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Веб-приложение слушает %s", address)
	log.Fatal(server.ListenAndServe())
}

// Изменение 1
// Изменение 2
