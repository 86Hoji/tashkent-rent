package main

import (
	"fmt"
	"net/http"
)

func main() {
	connectDB()
	defer db.Close()

	http.HandleFunc("/api/properties", getPropertiesHandler)

	fmt.Println("Сервер запущен на порту 8080")
	http.ListenAndServe(":8080", nil)
}
