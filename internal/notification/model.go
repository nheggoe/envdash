package notification

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"net/url"
	"strings"

	"envdash/internal/util"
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

func ParseEvent(s string) (Event, error) {
	e := Event(strings.ToUpper(strings.TrimSpace(s)))
	switch e {
	case EventRegister, EventChange, EventDelete, EventInvoke, EventThreshold:
		return e, nil
	default:
		return "", &ErrInvalidNotification{message: fmt.Sprintf("invalid event: %q", s)}
	}
}

func (e *Event) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var s string
	if err := json.UnmarshalDecode(dec, &s); err != nil {
		return err
	}
	parsed, err := ParseEvent(s)
	if err != nil {
		return err
	}
	*e = parsed
	return nil
}

type ThresholdField string

const (
	FieldPm25          ThresholdField = "pm25"
	FieldPm10          ThresholdField = "pm10"
	FieldTemperature   ThresholdField = "temperature"
	FieldPrecipitation ThresholdField = "precipitation"
)

func ParseThresholdField(s string) (ThresholdField, error) {
	f := ThresholdField(strings.TrimSpace(s))
	switch f {
	case FieldPm25, FieldPm10, FieldTemperature, FieldPrecipitation:
		return f, nil
	default:
		return "", &ErrInvalidNotification{message: fmt.Sprintf("invalid field to monitor: %q", s)}
	}
}

func (f *ThresholdField) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var s string
	if err := json.UnmarshalDecode(dec, &s); err != nil {
		return err
	}
	parsed, err := ParseThresholdField(s)
	if err != nil {
		return err
	}
	*f = parsed
	return nil
}

type Operator string

const (
	OperatorGreaterThan      Operator = ">"
	OperatorGreaterThanEqual Operator = ">="
	OperatorLessThan         Operator = "<"
	OperatorLessThanEqual    Operator = "<="
)

func ParseOperator(s string) (Operator, error) {
	o := Operator(strings.TrimSpace(s))
	switch o {
	case OperatorGreaterThan, OperatorGreaterThanEqual, OperatorLessThan, OperatorLessThanEqual:
		return o, nil
	default:
		return "", &ErrInvalidNotification{message: fmt.Sprintf("invalid comparison operator: %q", s)}
	}
}

func (o *Operator) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var s string
	if err := json.UnmarshalDecode(dec, &s); err != nil {
		return err
	}
	parsed, err := ParseOperator(s)
	if err != nil {
		return err
	}
	*o = parsed
	return nil
}

type ErrInvalidNotification struct {
	message string
}

func (e *ErrInvalidNotification) Error() string {
	return e.message
}

type Threshold struct {
	Field    ThresholdField `json:"field" firestore:"field"`
	Operator Operator       `json:"operator" firestore:"operator"`
	Value    *float64       `json:"value" firestore:"value"`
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
	Threshold      *Threshold `json:"threshold,omitzero" firestore:"threshold,omitempty"`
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
	if notif.CountryISOCode != "" && !util.IsValidCountryCode(notif.CountryISOCode) {
		return &ErrInvalidNotification{message: fmt.Sprintf("invalid ISO 3166-1 alpha-2 code: %q", notif.CountryISOCode)}
	}
	if notif.Event == EventThreshold {
		if notif.Threshold == nil {
			return &ErrInvalidNotification{message: "missing threshold"}
		}
		if _, err := ParseThresholdField(string(notif.Threshold.Field)); err != nil {
			return err
		}
		if _, err := ParseOperator(string(notif.Threshold.Operator)); err != nil {
			return err
		}
		if notif.Threshold.Value == nil {
			return &ErrInvalidNotification{message: "missing threshold value"}
		}
	}
	return nil
}
