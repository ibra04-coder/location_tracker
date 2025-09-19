package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"location_tracker/internal/model"
	"location_tracker/internal/service"

	"github.com/gorilla/mux"
)

type LocationHandler struct {
	locationService service.LocationService
}

func NewLocationHandler(s service.LocationService) *LocationHandler {
	return &LocationHandler{
		locationService: s,
	}
}

func (h *LocationHandler) UpdateLocation(w http.ResponseWriter, r *http.Request) {
	var loc model.Location
	err := json.NewDecoder(r.Body).Decode(&loc)
	if err != nil {
		http.Error(w, "Некорректный формат запроса", http.StatusBadRequest)
		return
	}

	if loc.DeviceID == "" || loc.Latitude < -90 || loc.Latitude > 90 || loc.Longitude < -180 || loc.Longitude > 180 || loc.Timestamp == 0 {
		http.Error(w, "Некорректные данные местоположения", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	err = h.locationService.SaveLocation(ctx, &loc)
	if err != nil {
		log.Printf("Ошибка при сохранении местоположения для %s: %v", loc.DeviceID, err)
		http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *LocationHandler) GetLocation(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	deviceID := vars["device_id"]

	if deviceID == "" {
		http.Error(w, "Не указан device_id", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	loc, err := h.locationService.GetLastLocation(ctx, deviceID)
	if err != nil {
		log.Printf("Ошибка при получении местоположения для %s: %v", deviceID, err)
		http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	if loc == nil {
		http.Error(w, "Устройство не найдено", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(loc)
}

type BulkRequest struct {
	DeviceIDs []string `json:"device_ids"`
}

func (h *LocationHandler) GetLocationsBulk(w http.ResponseWriter, r *http.Request) {
	var req BulkRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Некорректный формат запроса", http.StatusBadRequest)
		return
	}

	if len(req.DeviceIDs) == 0 {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]*model.Location{})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	locations, err := h.locationService.GetLastLocationsBulk(ctx, req.DeviceIDs)
	if err != nil {
		log.Printf("Ошибка при получении пакетных местоположений: %v", err)
		http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(locations)
}
