package main

import (
	"fmt"
	"log"
	"net/http"
	"todo/handlers"
	"todo/models"
)

func SayHello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World From %v", "Erli")
}

func main() {
	store, err := models.New()
	if err != nil {
		log.Fatal("Failed to conenct to db from main", err)
	}
	defer store.Close()
	mux := http.NewServeMux()
	handler := handlers.New(store)
	handler.RegisterRoutes(mux)
	if err := http.ListenAndServe(":8080", mux); err != nil {
		fmt.Println(err)
	}

}
