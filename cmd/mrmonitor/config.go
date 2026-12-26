package main

import (
	"cmp"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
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
	// databasePath is the file that keeps the marks of the viewer.
	databasePath string
	// watchedBranches are branches whose content the queue tells.
	watchedBranches []string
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
	if address := net.ParseIP(host); host != "localhost" && !address.IsLoopback() && !address.IsUnspecified() {
		// There is no sign-in, so the app answers only to the names of this machine.
		return config{}, fmt.Errorf("read HOST: want localhost, a loopback address, 0.0.0.0 or ::, not %q", host)
	}
	databasePath := getenv("DATABASE_PATH")
	if databasePath == "" {
		configDir, err := os.UserConfigDir()
		if err != nil {
			return config{}, fmt.Errorf("set DATABASE_PATH, because there is no folder for settings: %w", err)
		}
		databasePath = filepath.Join(configDir, "mr-monitor", "marks.db")
	}
	return config{
		gitlabURL:       gitlabURL,
		gitlabToken:     token,
		host:            host,
		port:            cmp.Or(getenv("PORT"), "8080"),
		webDir:          cmp.Or(getenv("WEB_DIR"), "dist"),
		databasePath:    databasePath,
		watchedBranches: splitList(getenv("WATCHED_BRANCHES")),
	}, nil
}

func parseGitLabURL(value string) (string, error) {
	address, err := url.Parse(value)
	if err != nil {
		// The error of url.Parse repeats the value, which can hold a password.
		return "", errors.New("not a web address")
	}
	if (address.Scheme != "https" && address.Scheme != "http") || address.Hostname() == "" {
		return "", errors.New("the address needs https:// or http:// and the name of a machine")
	}
	if address.User != nil {
		return "", errors.New("the address must not hold a name or a password")
	}
	return strings.TrimRight(address.Scheme+"://"+browserHost(address)+address.Path, "/"), nil
}

// browserHost returns the host with its port as a browser spells it.
func browserHost(address *url.URL) string {
	host := strings.ToLower(address.Host)
	defaultPort := map[string]string{"https": ":443", "http": ":80"}[address.Scheme]
	return strings.TrimSuffix(host, defaultPort)
}

// splitList returns the names between the commas of value, each once.
func splitList(value string) []string {
	var names []string
	for name := range strings.SplitSeq(value, ",") {
		if name = strings.TrimSpace(name); name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}
