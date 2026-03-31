package handler

import "time"

const (
	EndpointDashboard    = "/dashboards"
	EndpointNotification = "/notifications"
	EndpointRegistration = "/registrations"
	EndpointStatus       = "/status"
)

const defaultTimeout = 5 * time.Second
