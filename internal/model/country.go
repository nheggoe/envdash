package model

type Country struct {
	Name struct {
		Common string `json:"common"`
	} `json:"name"`
	LatLng     []float64 `json:"latlng"`
	Capital    []string  `json:"capital"`
	Population int       `json:"population"`
	Area       float64   `json:"area"`
}
