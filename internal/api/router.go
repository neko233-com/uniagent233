package api

import (
	"net/http"

	"github.com/neko233/uniagent233/internal/database"
)

func NewRouter(db *database.DB) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	return mux
}
