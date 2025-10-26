package main

import (
	"log"
	"os"
	handler "weather-api/Handlers"
	services "weather-api/Services"

	"github.com/gin-gonic/gin"
)

func main() {

	// apiKey := ""

	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		log.Fatal("API Key in ENV Variable NOT SET")
	}

	cacheService, err := services.NewCacheService("localhost:6379")
	if err != nil {
		log.Printf("Failed to initialized Redis Service: %v", err)
	}
	// Create an instance of our WeatherService
	weatherService := services.NewWeatherService(apiKey, cacheService)

	// We'll tell it to create a database file named "weather.db" in the current folder.
	storageService, err := services.NewStorageService("./weather.db")

	if err != nil {
		log.Fatalf("Failed to initialize storage service: %v", err)
	}

	//Dependency Injection
	weatherHandler := handler.NewWeatherHandler(weatherService, storageService)

	// Gin router with Default() middleware: it will direct incoming requests to correct code
	r := gin.Default() //Default() router gives automatic logging and recovering from errors

	// when request made to '/' this on localhost:8080:: below func will execute
	r.GET("/", func(c *gin.Context) {
		//c.JSON sends a JSON response
		c.JSON(200, gin.H{"message": "Weather API Running"}) // gin.H help exclude write data type of the object use in JSON
	})

	r.GET("/weather/:city", weatherHandler.GetWeather)

	// r.GET("/weather/:city", handler.Handler)

	r.Run() //this will run forvever by default on port 8080
	// it will tell Router to start Server on 8080 and keep listening for Requests there

}
