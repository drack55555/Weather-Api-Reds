package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"
	models "weather-api/Models"

	"context"
	"log"
	"strings"

	"github.com/go-redis/redis/v8"
)

var ErrNotFound = errors.New("request item not found")

var client = &http.Client{
	Timeout: time.Second * 10,
}

type WeatherService interface {
	GetWeatherData(ctx context.Context, city string) (*models.WeatherResponse, error)
}

type OpenWeatherMapService struct {
	apiKey  string
	baseURL string
	//this will hold our cache service
	cache *CacheService
}

func NewWeatherService(key string, cacheSvc *CacheService) *OpenWeatherMapService {
	return &OpenWeatherMapService{
		apiKey:  key,
		baseURL: "https://api.openweathermap.org/data/2.5",
		cache:   cacheSvc,
	}
}

func (s *OpenWeatherMapService) GetWeatherData(ctx context.Context, city string) (*models.WeatherResponse, error) {

	start := time.Now()

	cacheKey := "Weather-" + strings.ToUpper(city)

	cacheCtx, cancel := context.WithTimeout(ctx, 2*time.Second)

	cachedData, err := s.cache.GetCachedData(cacheCtx, cacheKey)

	cancel() // not deffering here cause we clean up immediately after use of cache connection

	if err == nil {
		// CACHE HIT! We found data.
		log.Printf("Cache HIT for city: %s", city)

		// The 'cachedData' is just a JSON string. We need to
		// convert it back into our Go struct.
		var weatherResp models.WeatherResponse
		var unmarshalErr error

		// json.Unmarshal takes the string (as bytes) and parses
		// it into our 'weatherResp' struct.
		if unmarshalErr := json.Unmarshal([]byte(cachedData), &weatherResp); unmarshalErr == nil {
			// Success! We have a valid struct. Return it.
			// The function stops here.
			return &weatherResp, nil
		}

		// If unmarshalling failed, the data in our cache is corrupt.
		// We should log it and proceed as if it were a cache miss.
		log.Printf("Corrupt data in cache for key %s: %v", cacheKey, unmarshalErr)
	}

	// Step 3d: Handle Cache Miss or Cache Error
	// We only log if it's a *real* error (not just 'not found')
	if err != redis.Nil {
		log.Printf("Cache GET error for key %s: %v", cacheKey, err)
	}

	// 'redis.Nil' is a normal "cache miss" event.
	log.Printf("Cache MISS for city (No Cached Data): %s", city)

	url := fmt.Sprintf("%s/weather?q=%s&appid=%s", s.baseURL, city, s.apiKey)

	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		// If we get a 404, return our specific ErrNotFound.
		return nil, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		// If we get a different status (like 404 Not Found),
		// we create a new, more informative error.
		return nil, fmt.Errorf("weather API returned non-200 status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var weatherResp models.WeatherResponse

	err = json.Unmarshal(body, &weatherResp)
	if err != nil {
		return nil, err
	}

	weatherResp.Main.TempCelsius = math.Round((weatherResp.Main.Temp-273.15)*100) / 100

	// add to redis cache with expiration of 1hr
	//marshal so that request is json string
	jsonData, err := json.Marshal(&weatherResp)
	if err != nil {
		log.Printf("Failed to marshal data for cache (key %s): %v", cacheKey, err)
	} else { //we save even user leave and closes the browser, so use .Background()
		setCtx, setCancel := context.WithTimeout(context.Background(), 2*time.Second)

		//saving to redis with 2hr time expire
		if setErr := s.cache.SetForCache(setCtx, cacheKey, string(jsonData), 2*time.Hour); setErr != nil {
			log.Printf("Failed to set cache for key %s: %v", cacheKey, setErr)
		}
		setCancel()
	}
	elapsed := time.Since(start).Milliseconds()
	log.Printf("Fetched from API. TAT: %dms", elapsed)
	return &weatherResp, nil
	// return body, nil

}
