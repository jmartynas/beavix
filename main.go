package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"

	"github.com/BurntSushi/toml"
)

var config struct {
	Servers []server `toml:"servers"`
}

func main() {
	loadConfig()

	closeConns := connectToServers(config.Servers)
	for _, close := range closeConns {
		defer close()
	}
	dbconns := make([]*sql.DB, 0)
	for _, server := range config.Servers {
		conns := connectToDatabases(server.Databases)
		dbconns = append(dbconns, conns...)
	}
}

func loadConfig() {
	configDir, err := os.UserConfigDir()
	if err != nil {
		slog.With(err).Error("Could not find user dir")
		os.Exit(1)
	}

	configFile := fmt.Sprintf("%s/beavix/config.toml", configDir)
	b, err := os.ReadFile(configFile)
	if err != nil {
		slog.With(err).Error("Could not find config.toml")
		os.Exit(1)
	}

	if err := toml.Unmarshal(b, &config); err != nil {
		slog.With(err).Error("could not unmarshal toml")
		os.Exit(1)
	}
}
