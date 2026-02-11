package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ServerPort                  string
	PProfPort                   string
	PProfEnabled                bool
	DB                          DatabaseConfig
	CourierReleaseCheckInterval time.Duration
	OrderServiceGRPCAddress     string
	LogLevel                    string
	Kafka                       KafkaConfig
	RateLimit                   RateLimitConfig
	Retry                       RetryConfig
}

func Load() (*Config, error) {
	port, err := getEnv("PORT")
	if err != nil {
		return nil, err
	}

	dbHost, err := getEnv("POSTGRES_HOST")
	if err != nil {
		return nil, err
	}

	dbPort, err := getEnv("POSTGRES_PORT")
	if err != nil {
		return nil, err
	}

	dbName, err := getEnv("POSTGRES_DB")
	if err != nil {
		return nil, err
	}

	dbUser, err := getEnv("POSTGRES_USER")
	if err != nil {
		return nil, err
	}

	dbPassword, err := getEnv("POSTGRES_PASSWORD")
	if err != nil {
		return nil, err
	}

	orderServiceGRPCAddress, err := getEnv("ORDER_SERVICE_GRPC_ADDRESS")
	if err != nil {
		return nil, err
	}

	kafkaBrokers := getEnvWithDefault("KAFKA_BROKERS", "localhost:9093")
	kafkaTopic := getEnvWithDefault("KAFKA_TOPIC", "order-events")
	kafkaConsumerGroup := getEnvWithDefault("KAFKA_CONSUMER_GROUP", "courier-service-group")

	logLevel := getEnvWithDefault("LOG_LEVEL", "dev")

	intervalSec, err := getEnvWithDefaultInt("COURIER_RELEASE_CHECK_INTERVAL_SEC", 10)
	if err != nil {
		return nil, err
	}

	// rate limit
	rateLimitRateInt, err := getEnvWithDefaultInt("RATE_LIMIT_RATE", 5)
	if err != nil {
		return nil, err
	}

	rateLimitBucketSizeInt, err := getEnvWithDefaultInt("RATE_LIMIT_BUCKET_SIZE", 10)
	if err != nil {
		return nil, err
	}

	rateLimitCleanupAgeInt, err := getEnvWithDefaultInt("RATE_LIMIT_CLEANUP_AGE_SEC", 300)
	if err != nil {
		return nil, err
	}

	// retry
	retryMaxAttemptsInt, err := getEnvWithDefaultInt("RETRY_MAX_ATTEMPTS", 5)
	if err != nil {
		return nil, err
	}

	retryBaseDelayMsInt, err := getEnvWithDefaultInt("RETRY_BASE_DELAY_MS", 100)
	if err != nil {
		return nil, err
	}

	retryMaxDelayMsInt, err := getEnvWithDefaultInt("RETRY_MAX_DELAY_MS", 5000)
	if err != nil {
		return nil, err
	}

	// pprof
	pprofPort := getEnvWithDefault("PPROF_PORT", "6060")
	pprofEnabled := getEnvWithDefault("PPROF_ENABLED", "true") == "true"

	return &Config{
		ServerPort:   port,
		PProfPort:    pprofPort,
		PProfEnabled: pprofEnabled,
		DB: DatabaseConfig{
			Host:     dbHost,
			Port:     dbPort,
			Name:     dbName,
			User:     dbUser,
			Password: dbPassword,
		},
		LogLevel:                    logLevel,
		OrderServiceGRPCAddress:     orderServiceGRPCAddress,
		CourierReleaseCheckInterval: time.Duration(intervalSec) * time.Second,
		Kafka: KafkaConfig{
			Brokers:       strings.Split(kafkaBrokers, ","),
			Topic:         kafkaTopic,
			ConsumerGroup: kafkaConsumerGroup,
		},
		RateLimit: RateLimitConfig{
			Rate:       rateLimitRateInt,
			BucketSize: rateLimitBucketSizeInt,
			CleanupAge: time.Duration(rateLimitCleanupAgeInt) * time.Second,
		},
		Retry: RetryConfig{
			MaxAttempts: retryMaxAttemptsInt,
			baseDelay:   time.Duration(retryBaseDelayMsInt) * time.Millisecond,
			maxDelay:    time.Duration(retryMaxDelayMsInt) * time.Millisecond,
		},
	}, nil
}

func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		panic(err)
	}
	return cfg
}

func getEnv(key string) (string, error) {
	if value := os.Getenv(key); value != "" {
		return value, nil
	}
	return "", fmt.Errorf("%s is not set in environment or .env file", key)
}

func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvWithDefaultInt(key string, defaultValue int) (int, error) {
	valStr := getEnvWithDefault(key, fmt.Sprintf("%d", defaultValue))
	valInt, err := strconv.Atoi(valStr)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return valInt, nil
}
