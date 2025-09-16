package main

import (
	"helloservice/handler"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/hello", handler.HelloHandler)

	log.Println("Server started on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
