package main

import (
	"fmt"
	"net/http"

	"tasktracker/internal/handlers"
)

func main() {
	// Регистрируем обработчики из пакета handlers
	http.HandleFunc("/health", handlers.HealthHandler)
	http.HandleFunc("/", handlers.NotFoundHandler)

	fmt.Println("Listening on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
