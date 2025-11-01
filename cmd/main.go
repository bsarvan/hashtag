package main

import (
	"encoding/json"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
)

// Comment represents a simple text post
type Comment struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// In-memory hashtag index
type HashtagIndex struct {
	mu    sync.RWMutex
	index map[string][]Comment
}

func NewHashtagIndex() *HashtagIndex {
	return &HashtagIndex{index: make(map[string][]Comment)}
}

// Extract hashtags using regex and index them
func (hi *HashtagIndex) IndexComment(c Comment) {
	re := regexp.MustCompile(`#\w+`)
	hashtags := re.FindAllString(c.Text, -1)

	hi.mu.Lock()
	defer hi.mu.Unlock()
	for _, tag := range hashtags {
		tag = strings.ToLower(tag)
		hi.index[tag] = append(hi.index[tag], c)
	}
}

// Retrieve comments for a hashtag
func (hi *HashtagIndex) GetComments(tag string) []Comment {
	hi.mu.RLock()
	defer hi.mu.RUnlock()
	return hi.index[strings.ToLower(tag)]
}

func main() {
	r := chi.NewRouter()
	index := NewHashtagIndex()

	// POST /comments — add and index a comment
	r.Post("/comments", func(w http.ResponseWriter, r *http.Request) {
		var c Comment
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		index.IndexComment(c)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"status": "indexed"})
	})

	// GET /hashtags/{tag} — retrieve all comments for a hashtag
	r.Get("/hashtags/{tag}", func(w http.ResponseWriter, r *http.Request) {
		tag := chi.URLParam(r, "tag")
		results := index.GetComments("#" + tag)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	})

	log.Println("Hashtag index service running on :8080")
	http.ListenAndServe(":8080", r)
}
