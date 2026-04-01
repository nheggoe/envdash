package handler

import "time"

const (
	EndpointAuth         = "/auth"
	EndpointDashboard    = "/dashboards"
	EndpointNotification = "/notifications"
	EndpointRegistration = "/registrations"
	EndpointStatus       = "/status"
)

const defaultTimeout = 5 * time.Second
