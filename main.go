package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("Start server")

	http.ListenAndServe(":8080", nil)
}
