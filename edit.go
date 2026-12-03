package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"
)

var categories = []string{"Доступ", "Оборудование", "Программы"}
var priorities = []string{"Обычный", "Высокий"}

type formPage struct {
	Request    Request
	Action     string
	Categories []string
	Priorities []string
	Error      string
}

func (app *application) registerEditRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /requests/new", app.newForm)
	mux.HandleFunc("POST /requests", app.create)
	mux.HandleFunc("GET /requests/{id}/edit", app.editForm)
	mux.HandleFunc("POST /requests/{id}", app.update)
	mux.HandleFunc("POST /requests/{id}/delete", app.remove)
}

func (app *application) showForm(w http.ResponseWriter, status int, request Request, problem string) {
	action := "/requests"
	if request.ID != 0 {
		action = fmt.Sprintf("/requests/%d", request.ID)
	}
	app.render(w, status, "form.html", formPage{
		Request: request, Action: action, Categories: categories, Priorities: priorities, Error: problem,
	})
}

func (app *application) newForm(w http.ResponseWriter, r *http.Request) {
	app.showForm(w, http.StatusOK, Request{}, "")
}

func (app *application) editForm(w http.ResponseWriter, r *http.Request) {
	request, ok := app.find(w, r)
	if ok {
		app.showForm(w, http.StatusOK, request, "")
	}
}

// Ограничение тела запроса действует и при отправке формы напрямую.
func readRequest(w http.ResponseWriter, r *http.Request) (Request, string) {
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if err := r.ParseForm(); err != nil {
		return Request{}, "Не удалось прочитать поля формы."
	}
	request := Request{
		Author:      strings.TrimSpace(r.PostForm.Get("author")),
		Title:       strings.TrimSpace(r.PostForm.Get("title")),
		Description: strings.TrimSpace(r.PostForm.Get("description")),
		Category:    r.PostForm.Get("category"),
		Priority:    r.PostForm.Get("priority"),
	}
	if request.Author == "" || request.Title == "" || request.Description == "" {
		return request, "Заполните автора, тему и описание."
	}
	if utf8.RuneCountInString(request.Author) > 80 ||
		utf8.RuneCountInString(request.Title) > 120 ||
		utf8.RuneCountInString(request.Description) > 2000 {
		return request, "Допустимо до 80 символов в имени, 120 в теме и 2000 в описании."
	}
	if !slices.Contains(categories, request.Category) || !slices.Contains(priorities, request.Priority) {
		return request, "Выберите категорию и приоритет из списков."
	}
	return request, ""
}

func (app *application) create(w http.ResponseWriter, r *http.Request) {
	request, problem := readRequest(w, r)
	if problem != "" {
		app.showForm(w, http.StatusBadRequest, request, problem)
		return
	}
	id, err := app.store.create(request)
	if err != nil {
		saveError(w, r, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/requests/%d", id), http.StatusSeeOther)
}

func (app *application) update(w http.ResponseWriter, r *http.Request) {
	current, ok := app.find(w, r)
	if !ok {
		return
	}
	request, problem := readRequest(w, r)
	request.ID = current.ID
	if problem != "" {
		app.showForm(w, http.StatusBadRequest, request, problem)
		return
	}
	if err := app.store.update(request); err != nil {
		saveError(w, r, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/requests/%d", request.ID), http.StatusSeeOther)
}

func (app *application) remove(w http.ResponseWriter, r *http.Request) {
	request, ok := app.find(w, r)
	if !ok {
		return
	}
	if err := app.store.remove(request.ID); err != nil {
		saveError(w, r, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func saveError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errNotFound) {
		http.NotFound(w, r)
		return
	}
	log.Printf("Запись заявок: %v", err)
	http.Error(w, "Не удалось записать изменения", http.StatusInternalServerError)
}
