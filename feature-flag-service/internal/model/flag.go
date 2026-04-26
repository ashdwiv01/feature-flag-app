// internal/model/flag.go
package model

import "time"

type Environment string
type FlagStatus string

const (
	EnvironmentProd      Environment = "prod"
	EnvironmentStaging   Environment = "staging"
	FlagStatusActive     FlagStatus  = "active"
	FlagStatusDeprecated FlagStatus  = "deprecated"
)

func IsValidEnvironment(env string) bool {
	return env == string(EnvironmentProd) || env == string(EnvironmentStaging)
}

type FeatureFlag struct {
	ID          int64       `json:"id"`
	AppName     string      `json:"app_name"`
	Key         string      `json:"key"`
	Environment Environment `json:"environment"`
	Status      FlagStatus  `json:"status"`
	Enabled     bool        `json:"enabled"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}
