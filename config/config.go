package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Database DatabaseConfig
	Temporal TemporalConfig
	Nats     NatsConfig
	Internal InternalConfig
}

type InternalConfig struct {
	SampayBankAccountID  string
	XAPIKey              string
	SampayPublicKey      string
	SampayBankPrivateKey string
}

type TemporalConfig struct {
	Host string
}

type NatsConfig struct {
	URL string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
	TimeZone string
}

// Load reads the configuration from environment variables and returns a Config struct.
func Load() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		Database: DatabaseConfig{
			Host:     os.Getenv("SAMPAY_BANK_DB_HOST"),
			Port:     os.Getenv("SAMPAY_BANK_DB_PORT"),
			User:     os.Getenv("SAMPAY_BANK_DB_USER"),
			Password: os.Getenv("SAMPAY_BANK_DB_PASSWORD"),
			Name:     os.Getenv("SAMPAY_BANK_DB_NAME"),
			SSLMode:  os.Getenv("SAMPAY_BANK_DB_SSLMODE"),
			TimeZone: os.Getenv("SAMPAY_BANK_DB_TIMEZONE"),
		},
		Temporal: TemporalConfig{
			Host: os.Getenv("SAMPAY_BANK_TEMPORAL_HOST"),
		},
		Nats: NatsConfig{
			URL: os.Getenv("SAMPAY_BANK_NATS_URL"),
		},
		Internal: InternalConfig{
			SampayBankAccountID: os.Getenv("SAMPAY_INTERNAL_BANK_ACCOUNT_ID"),
			XAPIKey:             os.Getenv("X-API-KEY"),
			SampayPublicKey:     os.Getenv("SAMPAY_PUBLIC_KEY"),
			SampayBankPrivateKey: os.Getenv("SAMPAY_BANK_PRIVATE_KEY"),
		},
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (cfg Config) validate() error {
	if cfg.Database.Host == "" {
		return errors.New("missing required configuration: SAMPAY_DB_HOST")
	}
	if cfg.Database.Port == "" {
		return errors.New("missing required configuration: SAMPAY_DB_PORT")
	}
	if cfg.Database.User == "" {
		return errors.New("missing required configuration: SAMPAY_DB_USER")
	}
	if cfg.Database.Password == "" {
		return errors.New("missing required configuration: SAMPAY_DB_PASSWORD")
	}
	if cfg.Database.Name == "" {
		return errors.New("missing required configuration: SAMPAY_DB_NAME")
	}
	if cfg.Database.SSLMode == "" {
		return errors.New("missing required configuration: SAMPAY_DB_SSLMODE")
	}
	if cfg.Database.TimeZone == "" {
		return errors.New("missing required configuration: SAMPAY_DB_TIMEZONE")
	}
	if cfg.Temporal.Host == "" {
		return errors.New("missing required configuration: SAMPAY_TEMPORAL_HOST")
	}
	if cfg.Nats.URL == "" {
		return errors.New("missing required configuration: SAMPAY_BANK_NATS_URL")
	}
	if cfg.Internal.SampayBankAccountID == "" {
		return errors.New("missing required configuration: SAMPAY_INTERNAL_BANK_ACCOUNT_ID")
	}
	if cfg.Internal.XAPIKey == "" {
		return errors.New("missing required configuration: X-API-KEY")
	}
	if cfg.Internal.SampayPublicKey == "" {
		return errors.New("missing required configuration: SAMPAY_PUBLIC_KEY")
	}
	if cfg.Internal.SampayBankPrivateKey == "" {
		return errors.New("missing required configuration: SAMPAY_BANK_PRIVATE_KEY")
	}
	return nil
}
