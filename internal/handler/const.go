package handler

import "time"

const (
	EndpointNotification = "/notifications"
	EndpointRegistration = "/registrations"
	EndpointStatus       = "/status"
)

const defaultTimeout = 5 * time.Second
