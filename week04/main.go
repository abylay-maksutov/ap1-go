package main

import (
	"catalogserver/batch"
	"catalogserver/catalog"
	"encoding/json"
	"errors"
	"log"
	"strconv"

	"net/http"
)

type server struct {
	books *catalog.Catalog
	batch []batch.Book
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("ok"))
}

func (s *server) listBooks(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.books.All())
}

func (s *server) getBook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "id must be a positive integer")
		return
	}

	b, err := s.books.FindByID(id)
	if errors.Is(err, catalog.ErrNotFound) {
		writeError(w, http.StatusNotFound, "book not found")
		return
	}

	writeJSON(w, http.StatusOK, b)
}

func (s *server) createBook(w http.ResponseWriter, r *http.Request) {
	var b catalog.Book

	if err := json.NewDecoder(r.Body).Decode(&b); err != nil || b.ID < 1 || b.Title == "" {
		writeError(w, http.StatusBadRequest, "send JSON with a positive id and a title")
		return
	}

	if err := s.books.Add(b); errors.Is(err, catalog.ErrDuplicateID) {
		writeError(w, http.StatusConflict, "a book with this id already exists")
		return
	}

	writeJSON(w, http.StatusCreated, b)
}

func (s *server) summary(w http.ResponseWriter, r *http.Request) {
	after := 2000

	if q := r.URL.Query().Get("after"); q != "" {
		n, err := strconv.Atoi(q)
		if err != nil {
			writeError(w, http.StatusBadRequest, "after must be a year")
			return
		}
		after = n
	}

	count, err := batch.CountChannels(r.Context(), s.batch, after, 4)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "request cancelled")
		return
	}

	writeJSON(w, http.StatusOK, map[string]int{"after": after, "count": count, "total": len(s.batch)})
}

func newMux(s *server) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /books", s.listBooks)
	mux.HandleFunc("GET /books/summary", s.summary)
	mux.HandleFunc("GET /books/{id}", s.getBook)
	mux.HandleFunc("POST /books", s.createBook)

	return mux
}

func main() {
	s := &server{books: catalog.New(), batch: batch.Generate(1000)}

	s.books.Add(catalog.Book{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015})
	s.books.Add(catalog.Book{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022})

	log.Println("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", newMux(s)))
}
