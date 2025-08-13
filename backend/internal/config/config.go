package config

import (
	"os"
	"strings"

	"github.com/go-playground/validator/v10"
	_ "github.com/joho/godotenv/autoload"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/v2"
	"github.com/rs/zerolog"
)

type Config struct {
	Primary       Primary              `koanf:"primary" validate:"required"`
	Server        ServerConfig         `koanf:"server" validate:"required"`
	Database      DatabaseConfig       `koanf:"database" validate:"required"`
	Auth          AuthConfig           `koanf:"auth" validate:"required"`
	Redis         RedisConfig          `koanf:"redis" validate:"required"`
	Observability *ObservabilityConfig `koanf:"observability" validate:"required"`
}

type Primary struct {
	Evn string `koanf:"env" validate:"required"`
}

type ServerConfig struct {
	Port               string   `koanf:"port" validate:"required"`
	ReadTimeout        int      `koanf:"read_timeout" validate:"required"`
	WriteTimeout       int      `koanf:"write_timeout" validate:"required"`
	IdleTimeout        int      `koanf:"idle_timeout" validate:"required"`
	CORSAllowedOrigins []string `koanf:"cors_allowed_origins" validate:"required"`
}

type DatabaseConfig struct {
	Host             string `koanf:"host" validate:"required"`
	Port             int    `koanf:"port" validate:"required"`
	User             string `koanf:"user" validate:"required"`
	Password         string `koanf:"password" validate:"required"`
	Name             string `koanf:"name" validate:"required"`
	SSLMode          string `koanf:"ssl_mode" validate:"required"`
	MaxOpenConns     int    `koanf:"max_open_conns" validate:"required"`
	MaxIdleConns     int    `koanf:"max_idle_conns" validate:"required"`
	ConnMaxLifetime  int    `koanf:"conn_max_lifetime" validate:"required"`
	ConnMaxIdletTime int    `koanf:"conn_max_idle_time" validate:"required"`
}

type RedisConfig struct {
	Address string `koanf:"address" validate:"required"`
}

type AuthConfig struct {
	SecretKey string `koanf:"secret_key" validate:"required"`
}

func LoadConfig() (*Config, error) {

	// Set up logging so we can see what's happening during config loading
	logger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stderr}).With().Timestamp().Logger()

	// Create a new koanf config manager
	k := koanf.New(".")

	// Load environment variables that start with "BOILERPLATE_" and clean up their names
	// For example: BOILERPLATE_SERVER_PORT becomes server_port
	err := k.Load(env.Provider("BOILERPLATE_", ".", func(s string) string {
		return strings.ToLower(strings.TrimPrefix(s, "BOILERPLATE_"))
	}), nil)
	if err != nil {
		// Something went wrong reading the environment variables - bail out
		logger.Fatal().Err(err).Msg("Could not load initial env variables")
	}

	// Create an empty config struct to fill with our values
	mainConfig := &Config{}

	// Take all the config values we loaded and put them into our struct
	err = k.Unmarshal("", mainConfig)
	if err != nil {
		// Couldn't convert the raw config into our struct - this is bad
		logger.Fatal().Err(err).Msg("Could not unmarshal main config")
	}

	// Set up validation to make sure all required fields are present and valid
	validate := validator.New()

	// Check that our config has everything it needs to run the app
	err = validate.Struct(mainConfig)
	if err != nil {
		// Config is missing required fields or has invalid values
		logger.Fatal().Err(err).Msg("Config validation failed")
	}

	// Set default observability config if not provided
	if mainConfig.Observability == nil {
		mainConfig.Observability = DefaultObservabilityConfig()
	}

	// Override service name and environment from primary config
	mainConfig.Observability.ServiceName = "boilerplate"
	mainConfig.Observability.Environment = mainConfig.Primary.Evn

	// validate observability config
	if err := mainConfig.Observability.Validate(); err != nil {
		logger.Fatal().Err(err).Msg("Invalid observability config")
	}

	// Everything looks good - return the loaded config
	return mainConfig, nil
}
