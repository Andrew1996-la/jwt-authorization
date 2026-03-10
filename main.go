package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("Start server")

	http.HandleFunc("/", HomeHandler)
	http.HandleFunc("/login", LoginHandler)
	http.HandleFunc("/profile", ProfileHandler)

	http.ListenAndServe(":8080", nil)
}
