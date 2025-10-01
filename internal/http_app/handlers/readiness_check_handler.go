package handlers

import "net/http"

type H map[string]any

func (h *WeatherHandler) ReadinessHandler(w http.ResponseWriter, r *http.Request) {
	if h.IsShuttingDown.Load() {
		RespondWithError(w, http.StatusServiceUnavailable, "service is shutting down")
		return
	}
	RespondWithJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
