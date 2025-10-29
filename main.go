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
		log.Fatalf("API Key in ENV Variable NOT SET")
	}

	cacheService, err := services.NewCacheService("localhost:6379")
	if err != nil {
		log.Fatalf("Failed to initialized Redis Service: %v", err)
	}
	// Create an instance of our WeatherService
	weatherService := services.NewWeatherService(apiKey, cacheService)

	// We'll tell it to create a database file named "weather.db" in the current folder.
	storageService, err := services.NewStorageService("./weather.db")

	if err != nil {
		log.Fatalf("Failed to initialize storage service: %v", err)
	}

	jwtSecretString := os.Getenv("JWT_SECRET")
	if jwtSecretString == "" {
		log.Fatal("JWT_SECRET environment variable not set")
	}
	jwtSecret := []byte(jwtSecretString)

	authHandler := handler.NewAuthHandler(storageService, []byte(jwtSecret))

	//Dependency Injection
	weatherHandler := handler.NewWeatherHandler(weatherService, storageService)

	// Gin router with Default() middleware: it will direct incoming requests to correct code
	r := gin.Default() //Default() router gives automatic logging and recovering from errors

	// when request made to '/' this on localhost:8080:: below func will execute
	r.GET("/", func(c *gin.Context) {
		//c.JSON sends a JSON response
		c.JSON(200, gin.H{"message": "Weather API Running"}) // gin.H help exclude write data type of the object use in JSON
	})

	authRoutes := r.Group("/auth")
	{
		//Post auth/register
		authRoutes.POST("/register", authHandler.Register)
		//Post auth/login
		authRoutes.POST("/login", authHandler.Login)
	}

	// now we'll tell GIN that routes inside this group should
	// go by the BOUNCER(middleware check)
	apiRoute := r.Group("/api")
	apiRoute.Use(authHandler.AuthMiddleware())
	{
		// now our city temp check route changed to
		// /api/weather/:city
		// ALSO to access it, user should provide a valid JWT
		// and if they don't the AuthMiddleware will stop them before :city api is called
		apiRoute.GET("/weather/:city", weatherHandler.GetWeather)

	}

	// r.GET("/weather/:city", weatherHandler.GetWeather)

	r.Run() //this will run forvever by default on port 8080
	// it will tell Router to start Server on 8080 and keep listening for Requests there

}
