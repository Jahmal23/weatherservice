package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"weatherservice/internal/integrations"
	"weatherservice/internal/service"
	"weatherservice/web"
)

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	//todo - consider adding authentication, or a simple api key
	r.GET("/forecast/:lat/:lon", func(c *gin.Context) {
		lat := c.Param("lat")
		lon := c.Param("lon")

		//todo - plug and play with different weather api's on the fly if you wish
		svc := service.WeatherHandler{WeatherIntegrator: &integrations.NationalWeather{}}

		handler := &web.WebForecastHandler{Service: svc}
		handler.GetForecast(c, lat, lon)
	})

	r.Run() // listen and serve on 0.0.0.0:8080 (for windows "localhost:8080")
}
