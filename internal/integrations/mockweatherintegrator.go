package integrations

import (
	"context"
	"errors"
	"weatherservice/internal/models"
)

// todo - use a mocking framework, like gomock
type MockWeatherIntegrator struct{}

func (m *MockWeatherIntegrator) GetForecast(ctx context.Context, lat string, lon string) (models.Forecast, error) {
	return models.Forecast{
		ShortForecast:    "Partly Cloudy",
		Characterization: "moderate",
	}, nil
}

type MockErrorWeatherIntegrator struct{}

func (me *MockErrorWeatherIntegrator) GetForecast(ctx context.Context, lat string, lon string) (models.Forecast, error) {
	return models.Forecast{}, errors.New("something went wrong")
}
