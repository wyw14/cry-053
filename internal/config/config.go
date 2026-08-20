package config

import "os"

type Config struct {
	ListenAddr  string
	MasterKey   string
	Environment string
}

func FromEnv() Config {
	addr := os.Getenv("CONFIG_GOVERNANCE_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	key := os.Getenv("CONFIG_GOVERNANCE_MASTER_KEY")
	if key == "" {
		key = "local-development-key"
	}
	env := os.Getenv("CONFIG_GOVERNANCE_ENV")
	if env == "" {
		env = "development"
	}
	return Config{ListenAddr: addr, MasterKey: key, Environment: env}
}
