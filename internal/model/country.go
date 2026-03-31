package model

type Country struct {
	Name struct {
		Common string `json:"common"`
	} `json:"name"`
	CCA2       string    `json:"cca2"`
	LatLng     []float64 `json:"latlng"`
	Capital    []string  `json:"capital"`
	Population int       `json:"population"`
	Area       float64   `json:"area"`
}
