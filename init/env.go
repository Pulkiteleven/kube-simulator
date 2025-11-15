package init

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/spf13/viper"
)

// LoadEnvFile loads environment variables from a file
func LoadEnvFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			// Remove quotes if present
			if (strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"")) ||
				(strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'")) {
				value = value[1 : len(value)-1]
			}
			os.Setenv(key, value)
			fmt.Printf("Loaded env var: %s=%s\n", key, value)
		}
	}
	return scanner.Err()
}

type StaticConfig struct {
	Profile string `mapstructure:"profile"`

	// Direct configuration sections
	DB     DBConfig     `mapstructure:"db"`
	Server ServerConfig `mapstructure:"server"`
	Kwok   KwokConfig   `mapstructure:"kwok"`
}

type KwokConfig struct {
	OutputDir        string `mapstructure:"outputDir"`
	DaemonSetDir     string `mapstructure:"daemonSetDir"`
	NodePrefixesFile string `mapstructure:"nodePrefixesFile"`
}

type DBConfig struct {
	Host     string `mapstructure:"host"`
	Name     string `mapstructure:"name"`
	Port     string `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
}

type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port string `mapstructure:"port"`
}

type DynamicConfig struct {
	// Add dynamic config fields if needed
}

type AppConfig struct {
	StaticConfig  StaticConfig
	DynamicConfig DynamicConfig
}

func (c *AppConfig) GetStaticConfig() interface{} {
	return &c.StaticConfig
}

func (c *AppConfig) GetDynamicConfig() interface{} {
	return &c.DynamicConfig
}

var (
	configInstance AppConfig
	once           sync.Once
	configLoaded   bool
)

func GetConfig() *AppConfig {
	once.Do(func() {
		_, err := loadConfigInternal(".")
		if err != nil {
			// Log error but don't panic - let the caller handle it
			fmt.Printf("Warning: Failed to load config: %v\n", err)
		}
		configLoaded = true
	})
	return &configInstance
}

func LoadConfig(path string) (appConfig AppConfig, err error) {
	once.Do(func() {
		appConfig, err = loadConfigInternal(path)
		configLoaded = true
	})
	if configLoaded {
		appConfig = configInstance
	}
	return
}

func loadConfigInternal(path string) (appConfig AppConfig, err error) {
	// Always try to load app.env if it exists in development
	if _, err := os.Stat("app.env"); err == nil {
		_ = LoadEnvFile("app.env")
	}

	// Initialize viper
	environment := os.Getenv("ENVIRONMENT")
	if environment == "" {
		environment = "stg" // default environment
	}

	configName := fmt.Sprintf("application-%s", environment)
	viper.SetConfigName(configName)
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs/kwok-simulator")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()

	// Set defaults
	viper.SetDefault("profile", "development")
	viper.SetDefault("db.host", "localhost")
	viper.SetDefault("db.port", "3306")
	viper.SetDefault("db.name", "kwok_simulator")
	viper.SetDefault("db.user", "kwok")
	viper.SetDefault("db.password", "password")
	viper.SetDefault("server.host", "localhost")
	viper.SetDefault("server.port", "8080")

	// Read config file
	if err := viper.ReadInConfig(); err != nil {
		fmt.Printf("Warning: Could not read config file '%s.yml': %v\n", configName, err)
	}

	// Unmarshal config
	if err := viper.Unmarshal(&configInstance); err != nil {
		return appConfig, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	appConfig = configInstance
	return
}
