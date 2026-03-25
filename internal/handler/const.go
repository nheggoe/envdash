package handler

import "time"

const (
	EndpointNotification = "/notification"
	EndpointRegistration = "/registrations"
	EndpointStatus       = "/status"
)

const DefaultTimeout = 5 * time.Second
