package web

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"net/http"
	"net/http/httptest"
	"testing"
	"weatherservice/internal/integrations"
	"weatherservice/internal/models"
	"weatherservice/internal/service"
)

func TestWebForecastHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("should get forecast", func(t *testing.T) {

		//todo - at the web level, probably could mocked the entire service layer, but running out of time
		mock := &integrations.MockWeatherIntegrator{}
		svc := service.WeatherHandler{WeatherIntegrator: mock}
		handler := &WebForecastHandler{Service: svc}

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		handler.GetForecast(c, "32.780544", "-96.806458")

		assert.Equal(t, http.StatusOK, w.Code)

		//todo - make a web version of this dto instead of reaching all the way into the model layer...to reduce coupling
		var forecast models.Forecast
		err := json.Unmarshal(w.Body.Bytes(), &forecast)
		assert.NoError(t, err)
		assert.Equal(t, "Partly Cloudy", forecast.ShortDescription)
		assert.Equal(t, "moderate", forecast.Characterization)

	})

	//todo - add more negative tests
	//todo - add loading testing scripts

}
