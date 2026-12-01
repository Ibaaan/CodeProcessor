package config

import "time"

const (
	MaxLifetime time.Duration = time.Duration(5 * time.Minute)
	GCInterval  time.Duration = time.Duration(2.5 * float64(time.Minute))
)
