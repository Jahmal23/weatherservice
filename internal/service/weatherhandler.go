package service

import (
	"context"
	"weatherservice/internal/integrations"
	"weatherservice/internal/models"
)

type WeatherHandler struct {
	integrations.WeatherIntegrator
}

func (wh *WeatherHandler) GetForecast(ctx context.Context, lat string, lon string) (models.Forecast, error) {
	//todo - add exponential backoff for recoverable failures (i.e. simple timeouts)
	//todo - add radius based caching to reduce api calls, increase performance.  geohashing might be a good fight here
	//todo - add all the business logic you need here, as well as additional logging

	return wh.WeatherIntegrator.GetForecast(ctx, lat, lon)
}
