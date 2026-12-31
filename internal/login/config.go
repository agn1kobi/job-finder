package login

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

type Config struct {
	PublicURL    string
	Email        string
	ClientID     string
	ClientSecret string
	Key          string
}

const shortestKey = 32

func ReadConfig(getenv func(string) string) (Config, error) {
	config := Config{}
	var problems []error
	for name, value := range map[string]*string{
		"PUBLIC_URL":           &config.PublicURL,
		"ALLOWED_EMAIL":        &config.Email,
		"GOOGLE_CLIENT_ID":     &config.ClientID,
		"GOOGLE_CLIENT_SECRET": &config.ClientSecret,
		"SESSION_KEY":          &config.Key,
	} {
		if *value = strings.TrimSpace(getenv(name)); *value == "" {
			problems = append(problems, fmt.Errorf("%s is not set", name))
		}
	}
	if len(problems) > 0 {
		return Config{}, errors.Join(problems...)
	}
	if len(config.Key) < shortestKey {
		return Config{}, fmt.Errorf("SESSION_KEY needs at least %d characters", shortestKey)
	}
	address, err := url.Parse(config.PublicURL)
	if err != nil || address.Host == "" || (address.Scheme != "https" && address.Hostname() != "localhost") {
		return Config{}, fmt.Errorf("PUBLIC_URL must start with https://, not %q", config.PublicURL)
	}
	config.PublicURL = address.Scheme + "://" + address.Host
	return config, nil
}
