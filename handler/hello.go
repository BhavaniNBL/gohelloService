package handler

import (
	"fmt"
	"net/http"
)

// HelloHandler responds with "Hello, <name>!"
func HelloHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "World"
	}
	fmt.Fprintf(w, "Hello, %s!", name)
}
