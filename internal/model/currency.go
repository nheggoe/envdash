package model

type Currency struct {
	Rates map[string]float64 `json:"rates"`
}
