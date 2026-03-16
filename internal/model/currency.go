package model

type Currency struct {
	Base  string             `json:"base"`
	Rates map[string]float64 `json:"rates"`
}
