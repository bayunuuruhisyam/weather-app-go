package handler

import (
	"html/template"
	"net/http"

	"github.com/bayunuuruhisyam/weather-app/internal/config"
	"github.com/bayunuuruhisyam/weather-app/internal/service"
)

var tmpl = template.Must(
	template.ParseFiles("web/templates/index.html"),
)

func Home(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{}

	city := r.URL.Query().Get("city")
	if city != "" {
		cfg := config.Load()

		weather, err := service.GetWeather(city, cfg.WeatherAPIKey)
		if err != nil {
			data["Error"] = "City not found or API error"
		} else {
			data["Weather"] = weather
		}
	}

	tmpl.Execute(w, data)
}
