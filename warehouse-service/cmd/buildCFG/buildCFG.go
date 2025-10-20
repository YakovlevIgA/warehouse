package buildCFG

import (
	"fmt"
	"time"

	"github.com/rs/zerolog"
	"github.com/wb-go/wbf/config"
	"github.com/wb-go/wbf/dbpg"
)

type ServerConfig struct {
	Port         string
	Name         string
	WriteTimeout time.Duration
}

func BuildServerConfig(cfg *config.Config, log *zerolog.Logger) (ServerConfig, error) {
	port := cfg.GetString("server.port")
	serverName := cfg.GetString("server.name")
	if serverName == "" {
		return ServerConfig{}, fmt.Errorf("server.name cannot be empty")
	}

	writeTimeoutStr := cfg.GetString("server.write_timeout")
	writeTimeout, err := time.ParseDuration(writeTimeoutStr)
	if err != nil {
		return ServerConfig{}, fmt.Errorf("invalid server.write_timeout: %w", err)
	}

	log.Info().Msgf("Starting %s on port %s (timeout %s)", serverName, port, writeTimeout)

	return ServerConfig{
		Port:         port,
		Name:         serverName,
		WriteTimeout: writeTimeout,
	}, nil
}

func BuildDBConfig(cfg *config.Config, log *zerolog.Logger) (string, []string, *dbpg.Options, error) {
	dbHost := cfg.GetString("database.host")
	if dbHost == "" {
		return "", nil, nil, fmt.Errorf("database.host cannot be empty")
	}

	dbPort := cfg.GetInt("database.port")
	if dbPort <= 0 || dbPort > 65535 {
		return "", nil, nil, fmt.Errorf("invalid database.port: %d", dbPort)
	}

	dbName := cfg.GetString("database.name")
	dbUser := cfg.GetString("database.user")
	dbPass := cfg.GetString("database.password")
	sslMode := cfg.GetString("database.ssl_mode")

	maxOpenConns := cfg.GetInt("database.max_conns")
	if maxOpenConns <= 0 {
		return "", nil, nil, fmt.Errorf("invalid database.max_conns: %d", maxOpenConns)
	}

	maxIdleConns := cfg.GetInt("database.max_idle_conns")
	if maxIdleConns < 0 {
		return "", nil, nil, fmt.Errorf("invalid database.max_idle_conns: %d", maxIdleConns)
	}

	connMaxLifetimeStr := cfg.GetString("database.max_conn_lifetime")
	connMaxLifetime, err := time.ParseDuration(connMaxLifetimeStr)
	if err != nil {
		return "", nil, nil, fmt.Errorf("invalid database.max_conn_lifetime: %w", err)
	}

	log.Info().Msgf("Database config: host=%s port=%d dbname=%s user=%s sslmode=%s",
		dbHost, dbPort, dbName, dbUser, sslMode)

	opts := &dbpg.Options{
		MaxOpenConns:    maxOpenConns,
		MaxIdleConns:    maxIdleConns,
		ConnMaxLifetime: connMaxLifetime,
	}

	masterDSN := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		dbHost, dbPort, dbUser, dbPass, dbName, sslMode,
	)
	slaveDSNs := []string{}

	log.Info().Msgf("Master DSN prepared, pool options: %+v", opts)

	return masterDSN, slaveDSNs, opts, nil
}
