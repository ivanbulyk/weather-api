package models

type WeatherRequest struct {
	Lat string `json:"lat"`
	Lon string `json:"lon"`
}

type WeatherResponse struct {
	Latitude            float64             `json:"latitude"`
	Longitude           float64             `json:"longitude"`
	Timezone            string              `json:"timezone"`
	CurrentWeatherUnits CurrentWeatherUnits `json:"currentWeatherUnits"`
	CurrentWeather      CurrentWeather      `json:"currentWeather"`
}

type CurrentWeatherUnits struct {
	Time        string `json:"time"`
	Temperature string `json:"temperature"`
	Windspeed   string `json:"windspeed"`
}

type CurrentWeather struct {
	Time        string  `json:"time"`
	Temperature float64 `json:"temperature"`
	Windspeed   float64 `json:"windspeed"`
}

// OpenMeteoResponse represents the API response from Open-Meteo
type OpenMeteoResponse struct {
	Latitude            float64                 `json:"latitude"`
	Longitude           float64                 `json:"longitude"`
	Timezone            string                  `json:"timezone"`
	CurrentWeatherUnits OpenMeteoWeatherUnits   `json:"current_units"`
	CurrentWeather      OpenMeteoCurrentWeather `json:"current"`
}

type OpenMeteoWeatherUnits struct {
	Time        string `json:"time"`
	Temperature string `json:"temperature_2m"`
	Windspeed   string `json:"wind_speed_10m"`
}

type OpenMeteoCurrentWeather struct {
	Time        string  `json:"time"`
	Temperature float64 `json:"temperature_2m"`
	Windspeed   float64 `json:"wind_speed_10m"`
}
