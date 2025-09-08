package main

import (
	"fmt"
	"log"
	"net/http"
	"postgres-go/router"
)

func main() {
	router := router.NewRouter()
	fmt.Println("Server is running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}