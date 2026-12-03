package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

type application struct {
	store *store
	pages *template.Template
}

func (app *application) render(w http.ResponseWriter, status int, page string, data any) {
	var body bytes.Buffer
	if err := app.pages.ExecuteTemplate(&body, page, data); err != nil {
		log.Printf("Шаблон %s: %v", page, err)
		http.Error(w, "Не удалось сформировать страницу", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = body.WriteTo(w)
}

func (app *application) list(w http.ResponseWriter, r *http.Request) {
	app.render(w, http.StatusOK, "index.html", app.store.list())
}

func (app *application) detail(w http.ResponseWriter, r *http.Request) {
	request, ok := app.find(w, r)
	if ok {
		app.render(w, http.StatusOK, "detail.html", request)
	}
}

func (app *application) find(w http.ResponseWriter, r *http.Request) (Request, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err == nil && id > 0 {
		if request, ok := app.store.get(id); ok {
			return request, true
		}
	}
	http.NotFound(w, r)
	return Request{}, false
}
