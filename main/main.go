package main

import (
	"fmt"
	"net/http"

	"go_url_short/handler"
	"go_url_short/store"
)

func main() {

	fmt.Println("Server starting..........")

	store := store.NewStore()
	h := handler.NewHandler(store)
	http.HandleFunc("/shortener", h.HAndle_shortner)
	http.HandleFunc("/", h.HAndle_redirect)

	if err := http.ListenAndServe(":8080", nil); err != nil {

		fmt.Println("Server erro", err)
	}
}
