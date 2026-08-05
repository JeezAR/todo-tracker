package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

var (
	todos  = make(map[int]Todo)
	nextID = 1
	mu     sync.Mutex
)

func main() {
	http.HandleFunc("/todos", todosHandler)
	http.HandleFunc("/todos/", todoHandler)
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	println("Server listening on :8080")
	http.ListenAndServe(":8080", nil)
}

func todosHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		mu.Lock()
		defer mu.Unlock()

		list := make([]Todo, 0, len(todos))
		for _, t := range todos {
			list = append(list, t)
		}
		json.NewEncoder(w).Encode(list)

	case http.MethodPost:
		var t Todo
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}

		mu.Lock()
		t.ID = nextID
		nextID++
		todos[t.ID] = t
		mu.Unlock()

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(t)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func todoHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/todos/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	existing, ok := todos[id]
	if !ok {
		http.Error(w, "todo not found", http.StatusNotFound)
		return
	}

	switch r.Method {
	case http.MethodPut:
		var updated Todo
		if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		updated.ID = id
		todos[id] = updated
		json.NewEncoder(w).Encode(updated)

	case http.MethodDelete:
		delete(todos, id)
		w.WriteHeader(http.StatusNoContent)

	default:
		_ = existing
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
