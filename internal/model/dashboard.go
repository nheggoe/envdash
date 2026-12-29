package model

type Dashboard struct {
	Country       string           `json:"country"`
	IsoCode       string           `json:"isoCode"`
	Features      DashboardFeature `json:"features"`
	LastRetrieval string           `json:"lastRetrieval"`
}

type DashboardFeature struct {
	Temperature      *float64           `json:"temperature,omitzero"`
	Precipitation    *float64           `json:"precipitation,omitzero"`
	AirQuality       *AirQuality        `json:"airQuality,omitzero"`
	Capital          *string            `json:"capital,omitzero"`
	Coordinates      *Coordinates       `json:"coordinates,omitzero"`
	Population       *int               `json:"population,omitzero"`
	Area             *float64           `json:"area,omitzero"`
	TargetCurrencies map[string]float64 `json:"targetCurrencies,omitempty"`
}

type AirQuality struct {
	PM25  float64 `json:"pm25"`
	PM10  float64 `json:"pm10"`
	Level string  `json:"level"`
}

type Coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
