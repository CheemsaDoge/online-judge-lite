package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr          string
	DatabaseURL       string
	RedisAddr         string
	AdminToken        string
	AutoMigrate       bool
	WorkerConcurrency int
	Judge             JudgeConfig
}

type JudgeConfig struct {
	DockerImage       string
	DockerVolumesFrom string
	RunnerTempRoot    string
	CompileTimeout    time.Duration
}

func Load() Config {
	return Config{
		HTTPAddr:          envString("HTTP_ADDR", ":8080"),
		DatabaseURL:       envString("DATABASE_URL", "postgres://oj:oj@localhost:5432/oj?sslmode=disable"),
		RedisAddr:         envString("REDIS_ADDR", "localhost:6379"),
		AdminToken:        envString("ADMIN_TOKEN", "dev-admin-token"),
		AutoMigrate:       envBool("AUTO_MIGRATE", false),
		WorkerConcurrency: envInt("WORKER_CONCURRENCY", 2),
		Judge: JudgeConfig{
			DockerImage:       envString("JUDGE_DOCKER_IMAGE", "online-judge-lite-runner-cpp17:local"),
			DockerVolumesFrom: envString("JUDGE_DOCKER_VOLUMES_FROM", ""),
			RunnerTempRoot:    envString("RUNNER_TEMP_ROOT", ""),
			CompileTimeout:    time.Duration(envInt("COMPILE_TIMEOUT_SECONDS", 10)) * time.Second,
		},
	}
}

func envString(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}
