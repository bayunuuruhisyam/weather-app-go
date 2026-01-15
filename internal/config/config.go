package config

import "os"

type Config struct {
	WeatherAPIKey string
}

func Load() Config {
	return Config{
		WeatherAPIKey: os.Getenv("WEATHER_API_KEY"),
	}
}
