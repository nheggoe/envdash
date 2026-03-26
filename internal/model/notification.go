package model

import (
	"envdash/internal/util"
	"errors"
	"fmt"
	"net/url"
)

// Event represents a webhook event type.
type Event string

const (
	EventRegister  Event = "REGISTER"
	EventChange    Event = "CHANGE"
	EventDelete    Event = "DELETE"
	EventInvoke    Event = "INVOKE"    // FIXME currently there are no notifier for the INVOKE event
	EventThreshold Event = "THRESHOLD" // FIXME currently there are no notifier for the THRESHOLD event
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
	OperatorGreaterThan      = ">"
	OperatorGreaterThanEqual = ">="
	OperatorLessThan         = "<"
	OperatorLessThanEqual    = "<="
)

var (
	ErrMissingURL         = errors.New("missing URL")
	ErrMissingEvent       = errors.New("missing event")
	ErrInvalidURL         = errors.New("invalid URL format")
	ErrInvalidCountryCode = errors.New("invalid ISO 3166-1 alpha-2 code")
	ErrInvalidField       = errors.New("invalid field to monitor")
	ErrInvalidOperator    = errors.New("invalid comparison operator")
)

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
	ID             string `json:"id,omitempty" firestore:"id,omitempty"`
	URL            string `json:"url" firestore:"url"`
	CountryISOCode string `json:"country,omitempty" firestore:"country,omitempty"`
	Event          Event  `json:"event" firestore:"event"`
	Threshold      *struct {
		Field    ThresholdField `json:"field" firestore:"field"`
		Operator Operator       `json:"operator" firestore:"operator"`
		Value    float64        `json:"value" firestore:"value"`
	} `json:"threshold,omitempty" firestore:"threshold,omitempty"`
}

// Validate checks the Notification's fields for validity, returning an error if
// any field is invalid.
func (notif *Notification) Validate() error {
	if notif.URL == "" {
		return ErrMissingURL
	}
	if notif.Event == "" {
		return ErrMissingEvent
	}
	const errTemplate = "%w: %q"
	if _, err := url.Parse(notif.URL); err != nil {
		return fmt.Errorf(errTemplate, ErrInvalidURL, notif.URL)
	}
	if notif.CountryISOCode != "" && !util.IsValidCountryCode(notif.CountryISOCode) {
		return fmt.Errorf(errTemplate, ErrInvalidCountryCode, notif.CountryISOCode)
	}
	if notif.Threshold != nil {
		switch notif.Threshold.Field {
		case FieldPm25, FieldPm10, FieldTemperature, FieldPrecipitation:
		default:
			return fmt.Errorf(errTemplate, ErrInvalidField, notif.Threshold.Field)
		}
		switch notif.Threshold.Operator {
		case OperatorGreaterThan, OperatorGreaterThanEqual, OperatorLessThan, OperatorLessThanEqual:
		default:
			return fmt.Errorf(errTemplate, ErrInvalidOperator, notif.Threshold.Operator)
		}
	}
	return nil
}
