package integrations

import (
	"context"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestNationalWeatherService(t *testing.T) {
	//todo - skip these tests since they rely on an internet connection
	//todo - we could use a mock server here removing the dependency on the weather api service
	// instead of depending on the actual weather service
	nw := &NationalWeather{}
	t.Run("should get points", func(t *testing.T) {
		result, err := nw.getPoints(context.Background(), "32.780544", "-96.806458")
		assert.NoError(t, err)
		assert.NotEmpty(t, result)
		assert.NotEmpty(t, result.Properties.ForecastLink)
	})

	t.Run("should handle get points failures", func(t *testing.T) {
		result, err := nw.getPoints(context.Background(), "bad", "data")
		assert.NotNil(t, err)
		assert.Contains(t, err.Error(), "invalid status code")
		assert.Empty(t, result)
	})

	t.Run("should get forecast details", func(t *testing.T) {
		result, err := nw.getForecastDetails(context.Background(), "https://api.weather.gov/gridpoints/FWD/89,104/forecast")
		assert.NoError(t, err)
		assert.NotEmpty(t, result)
		assert.NotEmpty(t, result.Properties)
	})

	t.Run("should handle get forecast details failure", func(t *testing.T) {
		result, err := nw.getForecastDetails(context.Background(), "bad endpoint")
		assert.NotNil(t, err)
		assert.Contains(t, err.Error(), "unsupported protocol")
		assert.Empty(t, result)
	})

	t.Run("should support interface level get forecasts", func(t *testing.T) {
		result, err := nw.GetForecast(context.Background(), "32.780544", "-96.806458")
		assert.NoError(t, err)
		assert.NotEmpty(t, result)
		assert.NotEmpty(t, result.ShortForecast)
		assert.NotEmpty(t, result.Characterization)
	})

	t.Run("should get characterizations", func(t *testing.T) {
		assert.Equal(t, "hot", nw.getCharacterizationForTemperature(81))
		assert.Equal(t, "moderate", nw.getCharacterizationForTemperature(80))
		assert.Equal(t, "moderate", nw.getCharacterizationForTemperature(77))
		assert.Equal(t, "cold", nw.getCharacterizationForTemperature(33))
	})
}
