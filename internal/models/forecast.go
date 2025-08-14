package models

type Forecast struct {
	ShortForecast    string `json:"shortForecast"`
	Characterization string `json:"characterization"` //todo - make this an explicit enum
}
