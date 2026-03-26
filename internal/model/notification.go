package model

// Event represents a webhook event type.
type Event string

const (
	EventRegister  Event = "REGISTER"
	EventChange    Event = "CHANGE"
	EventDelete    Event = "DELETE"
	EventInvoke    Event = "INVOKE"
	EventThreshold Event = "THRESHOLD"
)

type Notification struct {
	ID             string     `json:"id,omitempty" firestore:"id,omitempty"`
	URL            string     `json:"url" firestore:"url"`
	CountryISOCode string     `json:"country,omitempty" firestore:"country,omitempty"`
	Event          Event      `json:"event" firestore:"event"`
	Threshold      *Threshold `json:"threshold,omitempty" firestore:"threshold,omitempty"`
}

type Threshold struct {
	Field    string  `json:"field" firestore:"field"`
	Operator string  `json:"operator" firestore:"operator"`
	Value    float64 `json:"value" firestore:"value"`
}
