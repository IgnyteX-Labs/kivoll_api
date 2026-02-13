package app

import (
	"fmt"
	"os"
)

// Config represents the configuration options for the application.
type Config struct {
	HTTPAddr                  string
	PostgresURL               string
	JobExecutorURL            string
	JobExecutorToken          string
	AuthentikIntrospectionURL string
	AuthentikClientID         string
	AuthentikClientSecret     string
	Version                   string
	Commit                    string
	BuildDate                 string
}

type Features struct {
	EnableAuthMiddleware      bool
	EnableOverviewPredictions bool
	EnableDataKletterzentrum  bool
	EnableDataPredictions     bool
	EnableDataWeather         bool
	EnableJobs                bool
}

// LoadConfig loads application configuration from environment variables.
// Returns a Config instance and an error if any required variable is missing.
func LoadConfig(version string, commit string, buildDate string) (Config, error) {
	httpAddr, err := getEnv("HTTP_ADDR")
	if err != nil {
		return Config{}, err
	}

	databaseUrl, err := getEnv("DATABASE_URL")
	if err != nil {
		return Config{}, err
	}

	appPassword, err := getEnv("API_APP_PASSWORD")
	if err != nil {
		return Config{}, err
	}

	_, err = getEnv("API_MIGRATOR_PASSWORD")
	if err != nil {
		return Config{}, err
	}

	postgresURL := fmt.Sprintf("postgres://api_app:%s@%s/", appPassword, databaseUrl)

	authentikIntrospectionURL, err := getEnv("AUTHENTIK_INTROSPECTION_URL")
	if err != nil {
		return Config{}, err
	}

	authentikClientID, err := getEnv("AUTHENTIK_CLIENT_ID")
	if err != nil {
		return Config{}, err
	}

	authentikClientSecret, err := getEnv("AUTHENTIK_CLIENT_SECRET")
	if err != nil {
		return Config{}, err
	}

	return Config{
		HTTPAddr:                  httpAddr,
		PostgresURL:               postgresURL,
		JobExecutorURL:            os.Getenv("JOB_EXECUTOR_URL"),
		JobExecutorToken:          os.Getenv("JOB_EXECUTOR_TOKEN"),
		AuthentikIntrospectionURL: authentikIntrospectionURL,
		AuthentikClientID:         authentikClientID,
		AuthentikClientSecret:     authentikClientSecret,
		Version:                   version,
		Commit:                    commit,
		BuildDate:                 buildDate,
	}, nil
}

func LoadFeatureConfig() (Features, error) {
	enableDataKletterzentrum := os.Getenv("FEATURE_DISABLE_DATA_KLETTERZENTRUM") != "true"

	enableOverviewPredictions := os.Getenv("FEATURE_DISABLE_OVERVIEW_PREDICTIONS") != "true"

	enableDataPredictions := os.Getenv("FEATURE_DISABLE_DATA_PREDICTIONS") != "true"

	enableDataWeather := os.Getenv("FEATURE_DISABLE_DATA_WEATHER") != "true"

	enableJobs := os.Getenv("FEATURE_DISABLE_JOBS") != "true"

	enableAuthMiddleware := os.Getenv("FEATURE_DISABLE_AUTH_MIDDLEWARE") != "true"

	return Features{
		EnableAuthMiddleware:      enableAuthMiddleware,
		EnableOverviewPredictions: enableOverviewPredictions,
		EnableDataKletterzentrum:  enableDataKletterzentrum,
		EnableDataPredictions:     enableDataPredictions,
		EnableDataWeather:         enableDataWeather,
		EnableJobs:                enableJobs,
	}, nil
}

// getEnv retrieves the value of the specified environment variable or returns an error.
func getEnv(key string) (string, error) {
	env, ok := os.LookupEnv(key)
	if !ok || env == "" {
		return "", fmt.Errorf("environment variable %s is required", key)
	}
	return env, nil
}
