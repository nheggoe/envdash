package model

type Country struct {
	Name   string
	LatLng []float64 `json:"latlng"`
}
