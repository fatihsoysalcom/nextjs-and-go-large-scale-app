package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// PageData represents the educational content for one of our 1500 pages
type PageData struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
}

// Simulated in-memory database holding 1500 pages for high-performance retrieval
var pagesCache = make(map[int]PageData)
var mu sync.RWMutex

func initPages() {
	start := time.Now()
	mu.Lock()
	defer mu.Unlock()
	for i := 1; i <= 1500; i++ {
		pagesCache[i] = PageData{
			ID:          i,
			Title:       fmt.Sprintf("Study Module %d: Advanced Concepts", i),
			Description: fmt.Sprintf("Detailed explanation and exercises for lesson page %d.", i),
			Category:    "Engineering",
		}
	}
	fmt.Printf("Loaded 1,500 pages into memory in %v\n", time.Since(start))
}

// Handler simulates the high-throughput Go backend requested by Next.js frontend
func pageHandler(w http.ResponseWriter, r *http.Request) {
	// Extract page ID from URL path: /api/pages/{id}
	path := r.URL.Path
	var idStr string
	_, err := fmt.Sscanf(path, "/api/pages/%s", &idStr)
	if err != nil {
		http.Error(w, "Invalid endpoint", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 || id > 1500 {
		http.Error(w, "Page not found (1-1500 allowed)", http.StatusNotFound)
		return
	}

	mu.RLock()
	page, exists := pagesCache[id]
	mu.RUnlock()

	if !exists {
		http.Error(w, "Page not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json");
	w.Header().Set("Access-Control-Allow-Origin", "*");
	json.NewEncoder(w).Encode(page)
}

func main() {
	initPages()

	http.HandleFunc("/api/pages/", pageHandler)

	port := ":8080"
	fmt.Printf("Go backend server running on http://localhost%s\n", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		fmt.Printf("Server failed: %v\n", err)
	}
}