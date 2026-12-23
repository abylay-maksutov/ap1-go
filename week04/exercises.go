//B3. A new endpoint.
func (s *server) bookCount(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]int{"count": len(s.books.All())})
}

mux.HandleFunc("GET /books/count", s.bookCount)
mux.HandleFunc("GET /books/summary", s.summary)
mux.HandleFunc("GET /books/{id}", s.getBook)

//B4. Query parameter.
func (s *server) listBooks(w http.ResponseWriter, r *http.Request) {
	all := s.books.All()
	q := r.URL.Query().Get("year")
	if q == "" {
		writeJSON(w, http.StatusOK, all)
		return
	}

	year, err := strconv.Atoi(q)
	if err != nil {
		writeError(w, http.StatusBadRequest, "year must be an integer")
		return
	}

	filtered := make([]catalog.Book, 0)
	for _, b := range all {
		if b.Year == year {
			filtered = append(filtered, b)
		}
	}
	writeJSON(w, http.StatusOK, filtered)
}

//I1.Find the bug.
func notFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "not found")
}

//I2. DELETE.
func (s *server) deleteBook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "id must be a positive integer")
		return
	}

	if err := s.books.Remove(id); errors.Is(err, catalog.ErrNotFound) {
		writeError(w, http.StatusNotFound, "book not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

mux.HandleFunc("DELETE /books/{id}", s.deleteBook)

//I3. Validation.
if err := json.NewDecoder(r.Body).Decode(&b); err != nil || b.ID < 1 || b.Title == "" {
	writeError(w, http.StatusBadRequest, "send JSON with a positive id and a title")
	return
}
if b.Year < 1450 || b.Year > 2100 {
	writeError(w, http.StatusBadRequest, "year must be between 1450 and 2100")
	return
}

//I4. Timeout per request.
ctx, cancel := context.WithTimeout(r.Context(), 50*time.Millisecond)
defer cancel()

count, err := batch.CountChannels(ctx, s.batch, after, 4)
if err != nil {
	writeError(w, http.StatusGatewayTimeout, "request timed out")
	return
}

//A1. Logging middleware.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start))
	})
}

func main(){
	log.Fatal(http.ListenAndServe(":8080", logRequests(newMux(s))))
}

//A3. Fix the race of A2.
type Catalog struct {
	mu    sync.RWMutex
	books map[int]Book
}

func (c *Catalog) All() []Book {
	c.mu.RLock()
	defer c.mu.RUnlock()
}

func (c *Catalog) FindByID(id int) (Book, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
}

func (c *Catalog) Add(b Book) error {
	c.mu.Lock()
	defer c.mu.Unlock()
}

//A4.PUT
func (s *server) updateBook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "id must be a positive integer")
		return
	}

	var input struct {
		Title string `json:"title"`
		Year  int    `json:"year"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Title == "" {
		writeError(w, http.StatusBadRequest, "send JSON with a non-empty title and year")
		return
	}

	updated, err := s.books.Update(id, input.Title, input.Year) // в catalog: Lock(), 404 если нет
	if errors.Is(err, catalog.ErrNotFound) {
		writeError(w, http.StatusNotFound, "book not found")
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

mux.HandleFunc("PUT /books/{id}", s.updateBook)