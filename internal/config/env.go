package config

import "os"

func FromEnv() Config {
	cfg := Default()
	if value := os.Getenv("CALIBRATION_ADDR"); value != "" {
		cfg.Address = value
	}
	return cfg
}
func Merge(base, override Config) Config {
	if override.Address != "" {
		base.Address = override.Address
	}
	return base
}
