package model

type Registration struct {
	ID         string    `json:"id,omitempty" firestore:"id,omitempty"`
	Country    string    `json:"country,omitempty" firestore:"country,omitempty"`
	IsoCode    string    `json:"isoCode,omitempty" firestore:"isoCode,omitempty"`
	Features   *Features `json:"features,omitempty" firestore:"features,omitempty"`
	LastChange string    `json:"lastChange,omitempty" firestore:"lastChange,omitempty"`
}
type Features struct {
	Temperature      bool     `json:"temperature"`
	Precipitation    bool     `json:"precipitation"`
	AirQuality       bool     `json:"airQuality"`
	Capital          bool     `json:"capital"`
	Coordinates      bool     `json:"coordinates"`
	Population       bool     `json:"population"`
	Area             bool     `json:"area"`
	TargetCurrencies []string `json:"targetCurrencies"`
}
