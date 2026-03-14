package model

import "time"

type ServiceHealth struct {
	Version string        `json:"version"`
	Uptime  time.Duration `json:"uptime"`
}
