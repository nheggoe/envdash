package model

import (
	"envdash/internal/util"
	"fmt"
	"net/url"
)

// Event represents a webhook event type.
type Event string

const (
	EventRegister  Event = "REGISTER"
	EventChange    Event = "CHANGE"
	EventDelete    Event = "DELETE"
	EventInvoke    Event = "INVOKE"
	EventThreshold Event = "THRESHOLD"
)

type ThresholdField string

const (
	FieldPm25          ThresholdField = "pm25"
	FieldPm10          ThresholdField = "pm10"
	FieldTemperature   ThresholdField = "temperature"
	FieldPrecipitation ThresholdField = "precipitation"
)

type Operator string

const (
	OperatorGreaterThan      Operator = ">"
	OperatorGreaterThanEqual Operator = ">="
	OperatorLessThan         Operator = "<"
	OperatorLessThanEqual    Operator = "<="
)

type ErrInvalidNotification struct {
	message string
}

func (e *ErrInvalidNotification) Error() string {
	return e.message
}

type Threshold struct {
	Field    ThresholdField `json:"field" firestore:"field"`
	Operator Operator       `json:"operator" firestore:"operator"`
	Value    float64        `json:"value" firestore:"value"`
}

// Notification
// | Field                | Description                                                                 |
// | -------------------- | --------------------------------------------------------------------------- |
// | `url`                | URL to POST to when the event fires                                         |
// | `country`            | ISO 3166-1 alpha-2 code filter. Omit or leave empty to match all countries. |
// | `event`              | One of: `REGISTER`, `CHANGE`, `DELETE`, `INVOKE`, `THRESHOLD`               |
// | `threshold.field`    | Field to monitor: `pm25` \| `pm10` \| `temperature` \| `precipitation`      |
// | `threshold.operator` | Comparison operator: `>` or `<`                                             |
// | `threshold.value`    | Numeric threshold value                                                     |
type Notification struct {
	ID             string     `json:"id,omitempty" firestore:"id,omitempty"`
	URL            string     `json:"url" firestore:"url"`
	CountryISOCode string     `json:"country,omitempty" firestore:"country,omitempty"`
	Event          Event      `json:"event" firestore:"event"`
	Threshold      *Threshold `json:"threshold,omitempty" firestore:"threshold,omitempty"`
}

// Validate checks the Notification's fields for validity, returning an error if
// any field is invalid.
func (notif *Notification) Validate() error {
	if notif.URL == "" {
		return &ErrInvalidNotification{message: "missing URL"}
	}
	if notif.Event == "" {
		return &ErrInvalidNotification{message: "missing event"}
	}
	parsedURL, err := url.ParseRequestURI(notif.URL)
	if err != nil || parsedURL.Scheme == "" || parsedURL.Host == "" {
		return &ErrInvalidNotification{message: fmt.Sprintf("invalid url: %q", notif.URL)}
	}
	switch notif.Event {
	case EventRegister, EventChange, EventDelete, EventInvoke, EventThreshold:
	default:
		return &ErrInvalidNotification{message: fmt.Sprintf("invalid event: %q", notif.Event)}
	}
	if notif.CountryISOCode != "" && !util.IsValidCountryCode(notif.CountryISOCode) {
		return &ErrInvalidNotification{message: fmt.Sprintf("invalid ISO 3166-1 alpha-2 code: %q", notif.CountryISOCode)}
	}
	if notif.Event == EventThreshold && notif.Threshold == nil {
		return &ErrInvalidNotification{message: "missing threshold"}
	}
	if notif.Threshold != nil {
		switch notif.Threshold.Field {
		case FieldPm25, FieldPm10, FieldTemperature, FieldPrecipitation:
		default:
			return &ErrInvalidNotification{message: fmt.Sprintf("invalid field to monitor: %q", notif.Threshold.Field)}
		}

		switch notif.Threshold.Operator {
		case OperatorLessThan, OperatorLessThanEqual, OperatorGreaterThan, OperatorGreaterThanEqual:
		default:
			return &ErrInvalidNotification{message: fmt.Sprintf("invalid comparison operator: %q", notif.Threshold.Operator)}
		}
	}
	return nil
}
