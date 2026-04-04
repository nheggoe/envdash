package handler

import "time"

const (
	EndpointAuth         = "/auth"
	EndpointDashboard    = "/dashboards"
	EndpointNotification = "/notifications"
	EndpointRegistration = "/registrations"
	EndpointStatus       = "/status"
	EndpointSpec         = "/spec"
)

const defaultTimeout = 5 * time.Second
