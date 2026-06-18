package api

import "net/http"

func (h *Handler) SetupRoutes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /notes", h.CreateNote)
	mux.HandleFunc("GET /notes/", h.GetNote)
	mux.HandleFunc("GET /notes", h.GetAllNotes)
	mux.HandleFunc("DELETE /notes/", h.DeleteNote)

	return mux
}
