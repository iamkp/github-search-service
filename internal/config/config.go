package config

import "os"

type Config struct {
	Port        string
	GithubToken string
}

func FromEnv() Config {
	return Config{
		Port:        getEnv("PORT", "50051"),
		GithubToken: os.Getenv("GITHUB_TOKEN"),
	}
}

func getEnv(key, def string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return def
}
