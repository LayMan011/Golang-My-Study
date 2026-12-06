package core_config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	TimeZone           *time.Location
	LessonsGRPCAddress string
}

func NewConfig() (*Config, error) {
	tz := os.Getenv("TIME_ZONE")
	if tz == "" {
		tz = "UTC"
	}

	zone, err := time.LoadLocation(tz)
	if err != nil {
		return nil, fmt.Errorf("load time zone: %s: %w", tz, err)
	}

	// Local default; deployments override it with the address reachable from the app.
	lessonsAddress := strings.TrimSpace(os.Getenv("LESSONS_GRPC_ADDR"))
	if lessonsAddress == "" {
		lessonsAddress = "localhost:9092"
	}

	return &Config{
		LessonsGRPCAddress: lessonsAddress,
		TimeZone:           zone,
	}, err
}

func NewConfigMust() *Config {
	config, err := NewConfig()
	if err != nil {
		err = fmt.Errorf("get core config: %w", err)
		panic(err)
	}

	return config
}
