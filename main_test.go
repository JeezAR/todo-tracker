package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateAndListTodo(t *testing.T) {
	todos = make(map[int]Todo)
	nextID = 1

	body := strings.NewReader(`{"title":"test todo","done":false}`)
	req := httptest.NewRequest(http.MethodPost, "/todos", body)
	rec := httptest.NewRecorder()

	todosHandler(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rec.Code)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/todos", nil)
	rec2 := httptest.NewRecorder()

	todosHandler(rec2, req2)

	if !strings.Contains(rec2.Body.String(), "test todo") {
		t.Fatalf("expected response to contain 'test todo', got %s", rec2.Body.String())
	}
}
