package models

type Forecast struct {
	ShortDescription string `json:"shortDescription"`
	Characterization string `json:"characterization"` //todo - make this an explicit enum
}
