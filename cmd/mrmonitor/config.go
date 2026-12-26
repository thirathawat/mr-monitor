package main

import (
	"cmp"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
)

// config is what the environment sets.
type config struct {
	// gitlabURL has no slash at its end.
	gitlabURL   string
	gitlabToken string
	host        string
	port        string
	webDir      string
}

func readConfig(getenv func(string) string) (config, error) {
	gitlabURL, err := parseGitLabURL(cmp.Or(getenv("GITLAB_URL"), "https://gitlab.com"))
	if err != nil {
		return config{}, fmt.Errorf("read GITLAB_URL: %w", err)
	}
	token := getenv("GITLAB_TOKEN")
	if token == "" {
		return config{}, fmt.Errorf("GITLAB_TOKEN is not set: create a token with the read_api scope at %s/-/user_settings/personal_access_tokens", gitlabURL)
	}
	host := cmp.Or(getenv("HOST"), "127.0.0.1")
	if address := net.ParseIP(host); !address.IsLoopback() && !address.IsUnspecified() {
		// There is no sign-in, so the app answers only to the names of this machine.
		return config{}, fmt.Errorf("read HOST: want a loopback address, 0.0.0.0 or ::, not %q", host)
	}
	return config{
		gitlabURL:   gitlabURL,
		gitlabToken: token,
		host:        host,
		port:        cmp.Or(getenv("PORT"), "8080"),
		webDir:      cmp.Or(getenv("WEB_DIR"), "dist"),
	}, nil
}

func parseGitLabURL(value string) (string, error) {
	address, err := url.Parse(value)
	if err != nil {
		// The error of url.Parse repeats the value, which can hold a password.
		return "", errors.New("not a web address")
	}
	if (address.Scheme != "https" && address.Scheme != "http") || address.Hostname() == "" {
		return "", errors.New("the address has to start with https:// or http://")
	}
	if address.User != nil {
		return "", errors.New("the address must not hold a name or a password")
	}
	return strings.TrimRight(address.Scheme+"://"+address.Host+address.Path, "/"), nil
}
