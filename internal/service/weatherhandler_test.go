package service

import (
	"context"
	"github.com/stretchr/testify/assert"
	"testing"
	"weatherservice/internal/integrations"
)

func TestWeatherHandler(t *testing.T) {
	t.Run("should get get forecast", func(t *testing.T) {
		mock := &integrations.MockWeatherIntegrator{}
		result, err := mock.GetForecast(context.Background(), "32.780544", "-96.806458")
		assert.NoError(t, err)
		assert.NotEmpty(t, result)
		assert.Equal(t, "Partly Cloudy", result.ShortForecast)
		assert.Equal(t, "moderate", result.Characterization)
	})

	t.Run("should get get forecast error", func(t *testing.T) {
		mock := &integrations.MockErrorWeatherIntegrator{}
		result, err := mock.GetForecast(context.Background(), "32.780544", "-96.806458")
		assert.Error(t, err)
		assert.Empty(t, result)
	})
}
