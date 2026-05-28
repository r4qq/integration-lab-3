package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"r4qq/external-api/models"

	"github.com/gin-gonic/gin"
)

func fetchWeatherData() (*models.ForecastModel, error) {
	apiUrl := "https://api.open-meteo.com/v1/forecast"

	params := url.Values{}
	params.Add("latitude", "52.52")
	params.Add("longitude", "13.41")
	params.Add("hourly", "temperature_2m")
	params.Add("forecast_days", "1")
	params.Add("timezeone", "GMT")

	fullUrl := fmt.Sprintf("%s?%s", apiUrl, params.Encode())

	resp, err := http.Get(fullUrl)
	if err != nil {
		fmt.Printf("err: %s", err)
		return nil, err
	}

	defer resp.Body.Close()

	var resData models.ForecastModel
	if err := json.NewDecoder(resp.Body).Decode(&resData); err != nil {
		return nil, err
	}

	return &resData, err
}

func GetForecast(ctx *gin.Context) {
	resp, err := fetchWeatherData()
	if err != nil {
		fmt.Printf("err: %s", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

func GetAverageTemp(ctx *gin.Context) {
	resp, err := fetchWeatherData()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	sum := 0.0
	for _, val := range resp.Hourly.Temperature2m {
		sum += val
	}
	avg := sum / float64(len(resp.Hourly.Temperature2m))

	tempRes := models.AverageTemp{
		Temperature: avg,
	}

	ctx.JSON(http.StatusOK, tempRes)
}
