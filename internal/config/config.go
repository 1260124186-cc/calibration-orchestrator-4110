package config

import "net"

type Config struct{ Address string }

func Default() Config        { return Config{Address: "127.0.0.1:18096"} }
func (c Config) Valid() bool { _, _, err := net.SplitHostPort(c.Address); return err == nil }
