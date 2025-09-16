package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHelloHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/hello?name=GoLang", nil)
	w := httptest.NewRecorder()

	HelloHandler(w, req)

	resp := w.Result()
	body := w.Body.String()

	expected := "Hello, GoLang!"
	if body != expected {
		t.Errorf("expected %q but got %q", expected, body)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200 but got %d", resp.StatusCode)
	}
}
