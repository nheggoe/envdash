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

// RegistrationPatch represents a partial update to a Registration.
// Nil fields are omitted from the update.
type RegistrationPatch struct {
	Country  *string   `json:"country,omitempty"`
	IsoCode  *string   `json:"isoCode,omitempty"`
	Features *Features `json:"features,omitempty"`
}

// ToFields converts the patch into a map of only the provided fields.
func (p RegistrationPatch) ToFields() map[string]any {
	fields := make(map[string]any)
	if p.Country != nil {
		fields["country"] = *p.Country
	}
	if p.IsoCode != nil {
		fields["isoCode"] = *p.IsoCode
	}
	if p.Features != nil {
		fields["features"] = *p.Features
	}
	return fields
}
