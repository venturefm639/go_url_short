package handler

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {

	return &Handler{

		store: store,
	}
}

func (h *Handler) HAndle_shortner(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "GOHttp Erro", http.StatusMethodNotAllowed)

		return

	}

	body, err := io.ReadAll(r.Body)

	if err != nil {
		http.Error(w, "failed to fread Request body", http.StatusBadRequest)
		return
	}
	long_url := string(body)
	shortcode := h.store.Save(long_url) // access the store struct find a method call save then execute the  save method
	fmt.Fprintf(w, shortcode)
}

func (h *Handler) HAndle_redirect(w http.ResponseWriter, r *http.Request) {

	shortcode := strings.TrimPrefix(r.URL.Path, "/") // trim just the short_code removing  forward slasjes  which is also getting it form the  url
	long_url, ok := h.store.Get(shortcode)           //  look at the get function which we use to grab the short which also points to the store struct
	if !ok {
		http.Error(w, "url not found", http.StatusNotFound) // if the url not found in the map write to the browser the erro
		return
	}

	http.Redirect(w, r, long_url, http.StatusFound) // if found go to the database and load the  long url

	// what happens here is after getting the short code trimmed from the url path
	// we send it to the client that is to the browser

}
