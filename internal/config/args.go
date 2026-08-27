package config

import "flag"

func Parse(args []string) (Config, error) {
	cfg := Default()
	flags := flag.NewFlagSet("calibctl", flag.ContinueOnError)
	flags.StringVar(&cfg.Address, "addr", cfg.Address, "listen address")
	if err := flags.Parse(args); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
