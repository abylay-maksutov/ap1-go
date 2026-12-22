package main

import (
	"fmt"
	"strings"

	"catalogapp/catalog"
)

// B1. Struct Member
type Member struct {
	ID    int
	Name  string
	Email string
}

func runB1() {
	m1 := Member{ID: 1, Name: "Aigerim", Email: "aigerim@example.com"}

	var m2 Member
	m2.ID = 2
	m2.Name = "Daniyar"
	m2.Email = "daniyar@example.com"

	fmt.Printf("%+v\n", m1)
	fmt.Printf("%+v\n", m2)

}

// B2. Predict len and cap
func runB2() {
	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)
	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))
}

// B3. Missing or zero?
func runB3() {
	scores := map[string]int{"aigerim": 0, "daniyar": 85}
	names := []string{"aigerim", "daniyar", "timur"}

	for _, name := range names {
		score, ok := scores[name]
		switch {
		case !ok:
			fmt.Printf("%s: no such student\n", name)
		case score == 0:
			fmt.Printf("%s: score 0 (present)\n", name)
		default:
			fmt.Printf("%s: score %d\n", name, score)
		}
	}

}

// B4. Count by year
func runB4(books []catalog.Book) {
	byYear := make(map[int]int)
	for _, b := range books {
		byYear[b.Year]++
	}
	fmt.Println("books from 2022:", byYear[2022])
}

// I1 (11). Fix the bug: pointer receiver
type Shelf struct {
	titles []string
}

func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

// I2 (12). Group by author
func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	grouped := make(map[string][]catalog.Book)
	for _, b := range books {
		grouped[b.Author] = append(grouped[b.Author], b)
	}
	return grouped
}

func runI2(books []catalog.Book) {
	grouped := byAuthor(books)
	author := "Alex Edwards"
	for _, b := range grouped[author] {
		fmt.Println(b.Title)
	}
}

// I3 (13). Predict sharing
func runI3() {
	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)
	fmt.Println(nums)
}

// I4 (14). Your own Finder
type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, fmt.Errorf("find %d: %w", id, catalog.ErrNotFound)
}

// A4. Second Finder implementation using a slice
type SliceCatalog struct {
	books []catalog.Book
}

func (s *SliceCatalog) FindByID(id int) (catalog.Book, error) {
	for _, b := range s.books {
		if b.ID == id {
			return b, nil
		}
	}
	return catalog.Book{}, fmt.Errorf("find %d: %w", id, catalog.ErrNotFound)
}

// Optional helper to demo Search logic locally if needed
func searchBooks(books []catalog.Book, q string) []catalog.Book {
	query := strings.ToLower(q)
	var res []catalog.Book
	for _, b := range books {
		if strings.Contains(strings.ToLower(b.Title), query) {
			res = append(res, b)
		}
	}
	return res
}
