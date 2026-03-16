package models

type Notification struct {
	ID        string     `json:"id,omitempty" firestore:"id,omitempty"`
	URL       string     `json:"url" firestore:"url"`
	Country   string     `json:"country,omitempty" firestore:"country,omitempty"`
	Event     string     `json:"event" firestore:"event"`
	Threshold *Threshold `json:"threshold,omitempty" firestore:"threshold,omitempty"`
}

type Threshold struct {
	Field    string  `json:"field" firestore:"field"`
	Operator string  `json:"operator" firestore:"operator"`
	Value    float64 `json:"value" firestore:"value"`
}
