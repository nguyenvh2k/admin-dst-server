package config

import (
	"os"
	"strings"
)

var (
	ApiKey      string
	AuthEnabled bool
)

func Load() {
	ApiKey = os.Getenv("API_KEY")
	AuthEnabled = strings.ToLower(os.Getenv("AUTH_ENABLED")) == "true"
}
