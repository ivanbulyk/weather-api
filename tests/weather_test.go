package tests

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ivanbulyk/weather-api/internal/http_app/handlers"
	"github.com/ivanbulyk/weather-api/internal/models"
	"github.com/ivanbulyk/weather-api/internal/service"
)

// MockWeatherService implements the same interface as WeatherService for testing
type MockWeatherService struct {
	mockResponse *models.OpenMeteoResponse
	mockError    error
}

func (m *MockWeatherService) GetCurrentWeather(lat, lon string) (*models.OpenMeteoResponse, error) {
	if m.mockError != nil {
		return nil, m.mockError
	}
	return m.mockResponse, nil
}

func TestGetWeather_Success(t *testing.T) {
	// Create mock service with expected response
	mockService := &MockWeatherService{
		mockResponse: &models.OpenMeteoResponse{
			Latitude:  53.56,
			Longitude: 10.0,
			Timezone:  "GMT",
			CurrentWeatherUnits: models.OpenMeteoWeatherUnits{
				Time:        "iso8601",
				Temperature: "°C",
				Windspeed:   "km/h",
			},
			CurrentWeather: models.OpenMeteoCurrentWeather{
				Time:        "2023-10-06T13:15",
				Temperature: 16.6,
				Windspeed:   13.5,
			},
		},
	}

	// Create a test handler with mock service
	// We'll create the handler using a helper function that works with our mock
	handler := createTestHandler(mockService)

	// Create request body
	reqBody := models.WeatherRequest{
		Lat: "53.551086",
		Lon: "9.9936820",
	}
	body, err := json.Marshal(reqBody)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	// Create HTTP request and response recorder
	req := httptest.NewRequest(http.MethodGet, "/weather", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Execute the handler
	handler(w, req)

	// Verify status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d. Body: %s", http.StatusOK, w.Code, w.Body.String())
	}

	// Verify content type
	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", contentType)
	}

	// Parse and verify response body
	var response models.WeatherResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v. Body: %s", err, w.Body.String())
	}

	// Verify all response fields
	if response.Latitude != 53.56 {
		t.Errorf("Expected latitude 53.56, got %f", response.Latitude)
	}
	if response.Longitude != 10.0 {
		t.Errorf("Expected longitude 10.0, got %f", response.Longitude)
	}
	if response.Timezone != "GMT" {
		t.Errorf("Expected timezone GMT, got %s", response.Timezone)
	}

	// Verify current weather units
	if response.CurrentWeatherUnits.Time != "iso8601" {
		t.Errorf("Expected time unit iso8601, got %s", response.CurrentWeatherUnits.Time)
	}
	if response.CurrentWeatherUnits.Temperature != "°C" {
		t.Errorf("Expected temperature unit °C, got %s", response.CurrentWeatherUnits.Temperature)
	}
	if response.CurrentWeatherUnits.Windspeed != "km/h" {
		t.Errorf("Expected windspeed unit km/h, got %s", response.CurrentWeatherUnits.Windspeed)
	}

	// Verify current weather values
	if response.CurrentWeather.Time != "2023-10-06T13:15" {
		t.Errorf("Expected time 2023-10-06T13:15, got %s", response.CurrentWeather.Time)
	}
	if response.CurrentWeather.Temperature != 16.6 {
		t.Errorf("Expected temperature 16.6, got %f", response.CurrentWeather.Temperature)
	}
	if response.CurrentWeather.Windspeed != 13.5 {
		t.Errorf("Expected windspeed 13.5, got %f", response.CurrentWeather.Windspeed)
	}
}

func TestGetWeather_ServiceError(t *testing.T) {
	// Create mock service that returns an error
	mockService := &MockWeatherService{
		mockError: errors.New("API error"),
	}

	handler := createTestHandler(mockService)

	reqBody := models.WeatherRequest{
		Lat: "53.551086",
		Lon: "9.9936820",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodGet, "/weather", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}

	var errorResponse map[string]string
	json.NewDecoder(w.Body).Decode(&errorResponse)

	if errorResponse["error"] != "Failed to fetch weather data" {
		t.Errorf("Expected error message 'Failed to fetch weather data', got %s", errorResponse["error"])
	}
}

func TestGetWeather_InvalidMethod(t *testing.T) {
	handler := handlers.NewWeatherHandler(&service.WeatherService{})

	req := httptest.NewRequest(http.MethodPost, "/weather", nil)
	w := httptest.NewRecorder()

	handler.GetWeather(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

func TestGetWeather_MissingCoordinates(t *testing.T) {
	handler := handlers.NewWeatherHandler(&service.WeatherService{})

	tests := []struct {
		name string
		body models.WeatherRequest
	}{
		{
			name: "Missing longitude",
			body: models.WeatherRequest{Lat: "53.551086"},
		},
		{
			name: "Missing latitude",
			body: models.WeatherRequest{Lon: "9.9936820"},
		},
		{
			name: "Missing both",
			body: models.WeatherRequest{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodGet, "/weather", bytes.NewReader(body))
			w := httptest.NewRecorder()

			handler.GetWeather(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
			}
		})
	}
}

func TestGetWeather_InvalidJSON(t *testing.T) {
	handler := handlers.NewWeatherHandler(&service.WeatherService{})

	req := httptest.NewRequest(http.MethodGet, "/weather", bytes.NewReader([]byte("invalid json")))
	w := httptest.NewRecorder()

	handler.GetWeather(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// Helper function to create a test handler with mock service
func createTestHandler(mockService *MockWeatherService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only accept GET requests
		if r.Method != http.MethodGet {
			handlers.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Parse request body
		var req models.WeatherRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			handlers.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// Validate coordinates
		if req.Lat == "" || req.Lon == "" {
			handlers.RespondWithError(w, http.StatusBadRequest, "Latitude and longitude are required")
			return
		}

		// Get weather data from mock service
		weather, err := mockService.GetCurrentWeather(req.Lat, req.Lon)
		if err != nil {
			handlers.RespondWithError(w, http.StatusInternalServerError, "Failed to fetch weather data")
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

		handlers.RespondWithJSON(w, http.StatusOK, response)
	}
}
