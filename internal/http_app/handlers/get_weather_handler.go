package handlers

import (
	"encoding/json"
	"log"
	"log/slog"
	"net/http"
	"sync/atomic"

	"github.com/ivanbulyk/weather-api/internal/logging"
	"github.com/ivanbulyk/weather-api/internal/models"
	"github.com/ivanbulyk/weather-api/internal/service"
)

type WeatherHandler struct {
	Service        *service.WeatherService
	IsShuttingDown *atomic.Bool
	Logger         *slog.Logger
}

func NewWeatherHandler(service *service.WeatherService) *WeatherHandler {
	return &WeatherHandler{
		Service:        service,
		IsShuttingDown: &atomic.Bool{},
		Logger:         slog.Default(),
	}
}

func (h *WeatherHandler) GetWeather(w http.ResponseWriter, r *http.Request) {
	// Only accept GET requests
	if r.Method != http.MethodGet {
		RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Parse request body
	var req models.WeatherRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate coordinates
	if req.Lat == "" || req.Lon == "" {
		RespondWithError(w, http.StatusBadRequest, "Latitude and longitude are required")
		return
	}

	// Get weather data
	weather, err := h.Service.GetCurrentWeather(req.Lat, req.Lon)
	if err != nil {
		h.Logger.Error("Error fetching weather: \n", logging.Err(err))
		RespondWithError(w, http.StatusInternalServerError, "Failed to fetch weather data")
		return
	}

	// Build response
	response := models.WeatherResponse{
		Latitude:  weather.Latitude,
		Longitude: weather.Longitude,
		Timezone:  weather.Timezone,
		CurrentWeatherUnits: models.CurrentWeatherUnits{
			Time:        weather.CurrentWeatherUnits.Time,
			Temperature: weather.CurrentWeatherUnits.Temperature,
			Windspeed:   weather.CurrentWeatherUnits.Windspeed,
		},
		CurrentWeather: models.CurrentWeather{
			Time:        weather.CurrentWeather.Time,
			Temperature: weather.CurrentWeather.Temperature,
			Windspeed:   weather.CurrentWeather.Windspeed,
		},
	}

	RespondWithJSON(w, http.StatusOK, response)
}

func RespondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling response: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func RespondWithError(w http.ResponseWriter, code int, message string) {
	RespondWithJSON(w, code, map[string]string{"error": message})
}
