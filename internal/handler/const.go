package handler

import "time"

const (
	EndpointNotification = "/notifications"
	EndpointRegistration = "/registrations"
	EndpointStatus       = "/status"
)

const DefaultTimeout = 5 * time.Second
