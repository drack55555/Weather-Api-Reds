package models

type WeatherResponse struct {
	Name    string        `json:"name"`
	Main    MainData      `json:"main"`
	Weather []WeatherInfo `json:"weather"`
}

type MainData struct {
	Temp        float64 `json:"temp"`
	TempCelsius float64 `json:"temp_celsius,omitempty"`
}

// WeatherInfo represents an object inside the "weather" array.
type WeatherInfo struct {
	Description string `json:"description"`
	Main        string `json:"main"`
}
