package api

import (
	"awesomeProject3/internal/models"
	"awesomeProject3/internal/service"
	"awesomeProject3/internal/storage"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Handler struct {
	storage storage.Storage
}

func NewHandler(storage storage.Storage) *Handler {
	return &Handler{storage: storage}
}

type CreateNoteRequest struct {
	Content string `json:"content"`
	Title   string `json:"title"`
}

func (h *Handler) CreateNote(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Status not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req CreateNoteRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)

	}
	if req.Content == "" {
		http.Error(w, "Content is required", http.StatusBadRequest)
		return
	}
	if req.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	id, err := service.GeneratorID()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	note := models.Note{
		ID:        id,
		Title:     req.Title,
		Content:   req.Content,
		CreatedAt: time.Now().Format(time.RFC3339),
	}

	err = h.storage.Create(note)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(note)
}

func (h *Handler) GetNote(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Status not allowed", http.StatusMethodNotAllowed)
		return
	}
	//id := r.PathValue("id")
	id := strings.TrimPrefix(r.URL.Path, "/notes/")
	fmt.Println("🔍 Ищем заметку с ID:", id)
	note, err := h.storage.Get(id)
	if err == storage.ErrNotFound {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(note)
}

func (h *Handler) GetAllNotes(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Status not allowed", http.StatusMethodNotAllowed)
		return
	}
	notes, err := h.storage.GetAll()
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(notes)
}

func (h *Handler) DeleteNote(w http.ResponseWriter, r *http.Request) {
	if r.Method != "DELETE" {
		http.Error(w, "Status not allowed", http.StatusMethodNotAllowed)
		return
	}
	//id := r.PathValue("id")
	id := strings.TrimPrefix(r.URL.Path, "/notes/")
	err := h.storage.Delete(id)
	if err == storage.ErrNotFound {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
}
