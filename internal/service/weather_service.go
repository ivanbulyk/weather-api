package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/ivanbulyk/weather-api/internal/models"
)

const openMeteoBaseURL = "https://api.open-meteo.com/v1/forecast"

type WeatherService struct {
	httpClient *http.Client
}

func NewWeatherService(client *http.Client) *WeatherService {
	return &WeatherService{
		httpClient: client,
	}
}

func (s *WeatherService) GetCurrentWeather(lat, lon string) (*models.OpenMeteoResponse, error) {
	// Build URL with query parameters
	apiURL, err := url.Parse(openMeteoBaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse base URL: %w", err)
	}

	query := apiURL.Query()
	query.Set("latitude", lat)
	query.Set("longitude", lon)
	query.Set("current", "temperature_2m,wind_speed_10m")
	apiURL.RawQuery = query.Encode()

	// Make HTTP request
	resp, err := s.httpClient.Get(apiURL.String())
	if err != nil {
		return nil, fmt.Errorf("failed to fetch weather data: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("open-meteo API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var weatherData models.OpenMeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&weatherData); err != nil {
		return nil, fmt.Errorf("failed to decode weather data: %w", err)
	}

	return &weatherData, nil
}
