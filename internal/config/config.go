package config

import (
	"os"
	"strings"
)

const defaultAddr = ":8080"

func Addr() string {
	value := strings.TrimSpace(os.Getenv("ADDR"))
	if value == "" {
		return defaultAddr
	}
	return value
}
