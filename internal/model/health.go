package model

import "time"

type ServiceHealth struct {
	CountriesStatus    int           `json:"countries_api"`
	MeteoStatus        int           `json:"meteo_api"`
	OpenAQStatus       int           `json:"openaq_api"`
	NominatimStatus    int           `json:"nominatim_api"`
	CurrencyStatus     int           `json:"currency_api"`
	NotificationStatus int           `json:"notification_db"`
	Webhooks           int           `json:"webhooks"`
	Version            string        `json:"version"`
	Uptime             time.Duration `json:"uptime"`
}
