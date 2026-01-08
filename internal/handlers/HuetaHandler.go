package handlers

import (
	"encoding/json"
	"huetcrud/internal/entity"
	"huetcrud/internal/storage"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type HuetaHandler struct {
	hs *storage.HuetaStorage
}

func NewHandler(storage *storage.HuetaStorage) *HuetaHandler {
	return &HuetaHandler{hs: storage}
}

func (h *HuetaHandler) GetAll(w http.ResponseWriter, r *http.Request) {

	huetas, err := h.hs.GetAllHueta()
	if err != nil {
		slog.Error(err.Error())
		http.Error(w, "Unable to get huetas", http.StatusInternalServerError)
	}

	data, err := json.Marshal(huetas)
	if err != nil {
		slog.Error(err.Error())
		http.Error(w, "Unable return huetas", http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

func (h *HuetaHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req entity.HuetaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error(err.Error())
		http.Error(w, "Invalid body", http.StatusInternalServerError)
	}

	err := h.hs.CreateHueta(req)
	if err != nil {
		slog.Error(err.Error())
		http.Error(w, "Cant create hueta", http.StatusInternalServerError)
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *HuetaHandler) Update(w http.ResponseWriter, r *http.Request) {
	idstr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idstr)
	if err != nil {
		slog.Error(err.Error())
		http.Error(w, "Invalid id", http.StatusInternalServerError)
	}

	var req entity.HuetaRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error(err.Error())
		http.Error(w, "Invalid body", http.StatusInternalServerError)
	}

	err = h.hs.UpdateHueta(id, req)
	if err != nil {
		slog.Error(err.Error())
		http.Error(w, "Cant update", http.StatusInternalServerError)
	}
	w.WriteHeader(http.StatusOK)
}

func (h *HuetaHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idstr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idstr)
	if err != nil {
		slog.Error(err.Error())
		http.Error(w, "Invalid id", http.StatusInternalServerError)
	}

	err = h.hs.DeleteHueta(id)
	if err != nil {
		slog.Error(err.Error())
		http.Error(w, "Cant delete", http.StatusInternalServerError)
	}

	w.WriteHeader(http.StatusOK)
}
