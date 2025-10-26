package handler

import (
	"errors"
	"fmt"
	"net/http"
	services "weather-api/Services"

	"github.com/gin-gonic/gin"
)

// Dependency Injection
type WeatherHandler struct {
	Service        services.WeatherService
	StorageService *services.StorageService
}

func NewWeatherHandler(weatherSvc services.WeatherService, storageSvc *services.StorageService) *WeatherHandler {
	return &WeatherHandler{
		Service:        weatherSvc,
		StorageService: storageSvc,
	}
}

func (h *WeatherHandler) GetWeather(c *gin.Context) {
	city := c.Param("city")

	weatherData, err := h.Service.GetWeatherData(c.Request.Context(), city)
	if err != nil {
		// We use errors.Is() to check if the error is our specific ErrNotFound.
		if errors.Is(err, services.ErrNotFound) {
			// If it is, we send a 404 Not Found response.
			c.JSON(http.StatusNotFound, gin.H{"error": "City not found"})
			return
		}
		// For all other errors, we send a 500 Internal Server Error.
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get weather data"})
		return
	}

	// we use goroutine to write logs in db as we don't want use to wait for the log to be written
	// in db then see the data in webpage. it delay, so show the data to user and upload to db in background.
	go func() {
		err := h.StorageService.LogRequest(city, weatherData.Main.TempCelsius)
		if err != nil {
			// Print error message on console if logging fails
			fmt.Printf("Failed to log request: %v\n", err)
		}
	}()

	// The handler sends the successful response.
	// c.Data(http.StatusOK, "application/json", weatherData)

	// Insted of c.Data we'll use now c.JSON as we have a model and not []byte
	c.JSON(http.StatusOK, weatherData)
}

// func Handler(c *gin.Context) {

// 	weatherApi := "0a27aeecbcda4081120eb911ab29407c"

// 	city := c.Param("city") // city will hold the PARAMATER defined in the route path

// 	url := fmt.Sprintf("https://api.openweathermap.org/data/2.5/weather?q=%s&appid=%s", city, weatherApi)

// 	resp, err := http.Get(url) // returns response and err if any from url

// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to weather service"})
// 		return
// 	}
// 	defer resp.Body.Close() // close the response body when function completes to avoid memory leaks

// 	body, err := io.ReadAll(resp.Body) // read the response body into []byte

// 	if err != nil {

// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error reading weather service response"})
// 		return
// 	}

// 	//now body has []byte response from api
// 	// now to send to the response to web browser to client
// 	// give status 200 OK, Content-Type as Json, and the actual []byte body
// 	c.Data(http.StatusOK, "application/json", body)

// 	// c.JSON(200, gin.H{
// 	// 	"message": "Fetching Weather details for city:",
// }
