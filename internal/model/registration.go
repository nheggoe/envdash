package model

type Registration struct {
	ID         string    `json:"id,omitempty" firestore:"id,omitempty"`
	Country    string    `json:"country,omitempty" firestore:"country,omitempty"`
	IsoCode    string    `json:"isoCode,omitempty" firestore:"isoCode,omitempty"`
	Features   *Features `json:"features,omitempty" firestore:"features,omitempty"`
	LastChange string    `json:"lastChange,omitempty" firestore:"lastChange,omitempty"`
}
type Features struct {
	Temperature      bool     `json:"temperature" firestore:"temperature"`
	Precipitation    bool     `json:"precipitation" firestore:"precipitation"`
	AirQuality       bool     `json:"airQuality" firestore:"airQuality"`
	Capital          bool     `json:"capital" firestore:"capital"`
	Coordinates      bool     `json:"coordinates" firestore:"coordinates"`
	Population       bool     `json:"population" firestore:"population"`
	Area             bool     `json:"area" firestore:"area"`
	TargetCurrencies []string `json:"targetCurrencies" firestore:"targetCurrencies"`
}

// RegistrationPatch represents a partial update to a Registration.
// Nil fields are omitted from the update.
type RegistrationPatch struct {
	Country  *string        `json:"country,omitempty"`
	IsoCode  *string        `json:"isoCode,omitempty"`
	Features *FeaturesPatch `json:"features,omitempty"`
}

// FeaturesPatch represents a partial update to Features.
// Pointer fields distinguish "not sent" from "explicitly set to false/empty".
type FeaturesPatch struct {
	Temperature      *bool     `json:"temperature,omitempty"`
	Precipitation    *bool     `json:"precipitation,omitempty"`
	AirQuality       *bool     `json:"airQuality,omitempty"`
	Capital          *bool     `json:"capital,omitempty"`
	Coordinates      *bool     `json:"coordinates,omitempty"`
	Population       *bool     `json:"population,omitempty"`
	Area             *bool     `json:"area,omitempty"`
	TargetCurrencies *[]string `json:"targetCurrencies,omitempty"`
}

// ToFields converts the patch into a map of only the provided fields.
//
// Feature fields are expanded into dot-notation paths (e.g. "features.temperature"), so
// Firestore merges them individually instead of replacing the entire features map.
func (p RegistrationPatch) ToFields() map[string]any {
	fields := make(map[string]any)
	if p.Country != nil {
		fields["country"] = *p.Country
	}
	if p.IsoCode != nil {
		fields["isoCode"] = *p.IsoCode
	}
	if p.Features != nil {
		f := p.Features
		if f.Temperature != nil {
			fields["features.temperature"] = *f.Temperature
		}
		if f.Precipitation != nil {
			fields["features.precipitation"] = *f.Precipitation
		}
		if f.AirQuality != nil {
			fields["features.airQuality"] = *f.AirQuality
		}
		if f.Capital != nil {
			fields["features.capital"] = *f.Capital
		}
		if f.Coordinates != nil {
			fields["features.coordinates"] = *f.Coordinates
		}
		if f.Population != nil {
			fields["features.population"] = *f.Population
		}
		if f.Area != nil {
			fields["features.area"] = *f.Area
		}
		if f.TargetCurrencies != nil {
			fields["features.targetCurrencies"] = *f.TargetCurrencies
		}
	}
	return fields
}
