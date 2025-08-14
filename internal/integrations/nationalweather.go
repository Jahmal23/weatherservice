package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
	"weatherservice/internal/models"
)

// todo - move these to external configuration
const getPointsUrl = "https://api.weather.gov/points"
const defaultTimeoutSeconds = 2

type GetPointsResponse struct {
	Properties struct {
		ForecastLink string `json:"forecast"`
	} `json:"properties"`
}

type GetForecastResponse struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Properties struct {
		Context           []string  `json:"@context"`
		Geometry          string    `json:"geometry"`
		Units             string    `json:"units"`
		ForecastGenerator string    `json:"forecastGenerator"`
		GeneratedAt       time.Time `json:"generatedAt"`
		UpdateTime        time.Time `json:"updateTime"`
		ValidTimes        string    `json:"validTimes"`
		Periods           []Period  `json:"periods"`
	} `json:"properties"`
}

type Period struct {
	Number           int       `json:"number"`
	Name             string    `json:"name"`
	StartTime        time.Time `json:"startTime"`
	EndTime          time.Time `json:"endTime"`
	IsDaytime        bool      `json:"isDaytime"`
	Temperature      int       `json:"temperature"`
	TemperatureTrend string    `json:"temperatureTrend"`
	ShortForecast    string    `json:"shortForecast"`
	DetailedForecast string    `json:"detailedForecast"`
}

type NationalWeather struct{}

func (nw *NationalWeather) GetForecast(ctx context.Context, lat string, lon string) (models.Forecast, error) {
	var forecast models.Forecast

	points, err := nw.getPoints(ctx, lat, lon)
	if err != nil {
		return forecast, err
	}

	//the points response includes a direct link to get the actual forecast using
	//converted grid coordinates
	details, err := nw.getForecastDetails(ctx, points.Properties.ForecastLink)
	if err != nil {
		return forecast, err
	}

	//todo - assuming that first period is the most relevant forecast
	//todo - add logic to determine the best 'today's' forecast
	period := details.Properties.Periods[0]

	return models.Forecast{
		ShortDescription: period.ShortForecast,
		Characterization: nw.getCharacterizationForTemperature(period.Temperature),
	}, err
}

func (nw *NationalWeather) getCharacterizationForTemperature(temperature int) string {
	if temperature > 80 {
		return "hot"
	}
	if temperature < 40 {
		return "cold"
	}
	return "moderate"
}

func (nw *NationalWeather) getPoints(ctx context.Context, lat string, lon string) (GetPointsResponse, error) {
	//todo - add lat long validation
	var result GetPointsResponse
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/%s,%s", getPointsUrl, lat, lon), nil)
	if err != nil {
		//todo - use a structured logger like Zap
		fmt.Printf("could not create getPoints request: %v", err)
		return result, err
	}

	client := &http.Client{
		Timeout: defaultTimeoutSeconds * time.Second,
	}

	res, err := client.Do(req)
	if err != nil {
		fmt.Printf("could not send getPoints request: %v", err)
		return result, err
	}

	if res.StatusCode != http.StatusOK {
		msg := fmt.Sprintf("invalid status code returned from getPoints: %v", res.StatusCode)
		fmt.Println(msg)
		return result, errors.New(msg)
	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("could not read getPoints response body: %v", err)
		return result, err
	}

	err = json.Unmarshal(body, &result)
	if err != nil {
		fmt.Printf("error parsing getPoints JSON: %v", err)
		return result, err
	}

	return result, nil
}

func (nw *NationalWeather) getForecastDetails(ctx context.Context, forecastendpoint string) (GetForecastResponse, error) {
	var result GetForecastResponse
	req, err := http.NewRequestWithContext(ctx, "GET", forecastendpoint, nil)
	if err != nil {
		//todo - use a structured logger like Zap
		fmt.Printf("could not create getForecastDetails request: %v", err)
		return result, err
	}

	client := &http.Client{
		Timeout: defaultTimeoutSeconds * time.Second,
	}

	res, err := client.Do(req)
	if err != nil {
		fmt.Printf("could not send getForecastDetails request: %v", err)
		return result, err
	}

	if res.StatusCode != http.StatusOK {
		msg := fmt.Sprintf("invalid status code returned from getForecastDetails: %v", res.StatusCode)
		fmt.Println(msg)
		return result, errors.New(msg)
	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("could not read getForecastDetails response body: %v", err)
		return result, err
	}

	err = json.Unmarshal(body, &result)
	if err != nil {
		fmt.Printf("error parsing getForecastDetails JSON: %v", err)
		return result, err
	}

	return result, nil
}
