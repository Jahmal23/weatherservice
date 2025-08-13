package web

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"weatherservice/internal/service"
)

type WebForecastHandler struct {
	Service service.WeatherHandler
}

func (wfh *WebForecastHandler) GetForecast(c *gin.Context, lat string, lon string) {
	//todo - improve validation as we see fit
	if lat == "" || lon == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "lat and lon query parameters are required",
		})
		return
	}

	forecast, err := wfh.Service.GetForecast(c, lat, lon)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("failed to get forecast: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, forecast)
}
