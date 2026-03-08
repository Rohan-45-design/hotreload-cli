package main

import (
	"fmt"
	"net/http"
)

func main() {

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		fmt.Println("request received")

		fmt.Fprintln(w, "Hello from test server")
	})

	fmt.Println("server running on :8080")

	http.ListenAndServe(":8080", nil)
}