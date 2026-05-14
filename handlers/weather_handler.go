package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"r4qq/external-api/models"

	"github.com/gin-gonic/gin"
)

func GetForecast(c *gin.Context) {
	apiUrl := "https://api.open-meteo.com/v1/forecast"

	params := url.Values{}
	params.Add("latitude", "52.52")
	params.Add("longitude", "13.41")
	params.Add("hourly", "temperature_2m")
	params.Add("forecast_days", "1")
	params.Add("timzeone", "GMT")

	fullUrl := fmt.Sprintf("%s?%s", apiUrl, params.Encode())

	resp, err := http.Get(fullUrl)
	if err != nil {
		fmt.Printf("err: %s", err)
		return
	}

	defer resp.Body.Close()

	var resData models.ForecastModel
	json.NewDecoder(resp.Body).Decode(&resData)

	c.JSON(http.StatusOK, resData)
}

func GetAverageTemp(c *gin.Context) {
	apiUrl := "https://api.open-meteo.com/v1/forecast"

	params := url.Values{}
	params.Add("latitude", "52.52")
	params.Add("longitude", "13.41")
	params.Add("hourly", "temperature_2m")
	params.Add("forecast_days", "1")
	params.Add("timzeone", "GMT")

	fullUrl := fmt.Sprintf("%s?%s", apiUrl, params.Encode())

	resp, err := http.Get(fullUrl)
	if err != nil {
		fmt.Printf("err: %s", err)
		return
	}

	defer resp.Body.Close()

	var resData models.ForecastModel
	json.NewDecoder(resp.Body).Decode(&resData)

	sum := 0.0

	for _, val := range resData.Hourly.Temperature2m {
		sum += val
	}

	avg := sum / float64(len(resData.Hourly.Temperature2m))

	tempRes := models.AverageTemp{
		Temperature: avg,
	}

	c.JSON(http.StatusOK, tempRes)
}
