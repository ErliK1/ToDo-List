package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"todo/models"
)

type StorageHandler struct {
	store *models.Store
}

func New(store *models.Store) *StorageHandler {
	return &StorageHandler{store}
}

func (handler *StorageHandler) handleToDos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handler.GetAll(w, r)
	case http.MethodPost:
		handler.CreateToDo(w, r)
	}
}

func (h *StorageHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/todos", h.handleToDos)
}

func (handler *StorageHandler) CreateToDo(w http.ResponseWriter, r *http.Request) {
	var reqData models.ToDoModelRequest

	if err := json.NewDecoder(r.Body).Decode(&reqData); err != nil {
		respondError(w, 400, "Data provided is not right")
		return
	}

	if err := reqData.Validate(); err != nil {
		respondError(w, 400, "Name is not an optional value!")
		return
	}
	data, err := handler.store.CreateToDo(reqData)
	fmt.Println("data:", data, "err:", err) // add this temporarily
	if err != nil {
		respondError(w, http.StatusInternalServerError, "COuld not create, somnething went wrong "+fmt.Sprint(err))
		return
	}
	respondJson(w, 201, *data)
}

func (h *StorageHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	data, err := h.store.GetAllData()
	if err != nil {
		respondError(w, 500, "Could not pull data "+fmt.Sprint(err))
		return
	}
	respondJson(w, 201, data)
}

func respondJson(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respData := map[string]string{"error": message}
	respondJson(w, status, respData)
}
