package integrations

import (
	"context"
	"weatherservice/internal/models"
)

type WeatherIntegrator interface {
	GetForecast(ctx context.Context, lat string, lon string) (models.Forecast, error)
}
