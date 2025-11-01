// main.go
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

type Book struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Price int64  `json:"price"`
	Genre string `json:"genre"`
}

func main() {
	dsn := "postgres://user:123456@localhost:5435/db?sslmode=disable"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	http.HandleFunc("/books", func(w http.ResponseWriter, r *http.Request) {
		handleGetBooks(w, r, db)
	})

	addr := ":8080"
	log.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func handleGetBooks(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	q := r.URL.Query()

	genre := strings.TrimSpace(q.Get("genre"))
	sort := strings.TrimSpace(q.Get("sort"))
	limitStr := strings.TrimSpace(q.Get("limit"))
	offsetStr := strings.TrimSpace(q.Get("offset"))

	querySQL := "SELECT id, title, price, genre FROM public.books"

	if genre != "" {
		querySQL += fmt.Sprintf(" WHERE genre = '%s'", genre)
	}

	switch sort {
	case "price_asc":
		querySQL += " ORDER BY price ASC"
	case "price_desc":
		querySQL += " ORDER BY price DESC"
	}

	if limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil {
			http.Error(w, "invalid limit value", http.StatusBadRequest)
			return
		}
		querySQL += fmt.Sprintf(" LIMIT %d", limit)
	}

	if offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err != nil {
			http.Error(w, "invalid offset value", http.StatusBadRequest)
			return
		}
		querySQL += fmt.Sprintf(" OFFSET %d", offset)
	}

	start := time.Now()
	rows, err := db.QueryContext(r.Context(), querySQL)
	elapsed := time.Since(start)

	w.Header().Set("X-Query-Time", fmt.Sprintf("%dms", elapsed.Milliseconds()))
	log.Printf("query executed: %s duration=%s", querySQL, elapsed)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var books []Book
	for rows.Next() {
		var b Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Price, &b.Genre); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		books = append(books, b)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(books)
}