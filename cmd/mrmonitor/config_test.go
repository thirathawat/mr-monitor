package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestReadConfig(t *testing.T) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name        string
		environment map[string]string
		want        config
	}{
		{
			name:        "defaults",
			environment: map[string]string{"GITLAB_TOKEN": "made-up"},
			want: config{
				gitlabURL:    "https://gitlab.com",
				gitlabToken:  "made-up",
				host:         "127.0.0.1",
				port:         "8080",
				webDir:       "dist",
				databasePath: filepath.Join(configDir, "mr-monitor", "marks.db"),
			},
		},
		{
			name: "everything set",
			environment: map[string]string{
				"GITLAB_URL":       "https://git.example.com/gitlab/",
				"GITLAB_TOKEN":     "made-up",
				"HOST":             "0.0.0.0",
				"PORT":             "9000",
				"WEB_DIR":          "web",
				"DATABASE_PATH":    "data/marks.db",
				"WATCHED_BRANCHES": " beta, release/next ,,beta",
			},
			want: config{
				gitlabURL:       "https://git.example.com/gitlab",
				gitlabToken:     "made-up",
				host:            "0.0.0.0",
				port:            "9000",
				webDir:          "web",
				databasePath:    "data/marks.db",
				watchedBranches: []string{"beta", "release/next"},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := readConfig(func(name string) string { return test.environment[name] })
			if err != nil {
				t.Fatalf("readConfig() error = %v", err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("readConfig() = %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestReadConfigAcceptsTheNameOfThisMachine(t *testing.T) {
	environment := map[string]string{"GITLAB_TOKEN": "made-up", "HOST": "localhost"}

	got, err := readConfig(func(name string) string { return environment[name] })

	if err != nil || got.host != "localhost" {
		t.Errorf("readConfig() = %+v, %v, want the host localhost", got, err)
	}
}

func TestReadConfigRefusesUnusableValues(t *testing.T) {
	tests := []struct {
		name        string
		environment map[string]string
	}{
		{name: "no token", environment: map[string]string{}},
		{name: "address without scheme", environment: map[string]string{"GITLAB_TOKEN": "made-up", "GITLAB_URL": "git.example.com"}},
		{name: "address of another scheme", environment: map[string]string{"GITLAB_TOKEN": "made-up", "GITLAB_URL": "ftp://git.example.com"}},
		{name: "address without a name", environment: map[string]string{"GITLAB_TOKEN": "made-up", "GITLAB_URL": "https://:8080"}},
		{name: "address of another machine to listen on", environment: map[string]string{"GITLAB_TOKEN": "made-up", "HOST": "192.0.2.7"}},
		{name: "address with a password", environment: map[string]string{"GITLAB_TOKEN": "made-up", "GITLAB_URL": "https://me:made-up@git.example.com"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := readConfig(func(name string) string { return test.environment[name] }); err == nil {
				t.Error("readConfig() error = nil, want an error")
			}
		})
	}
}

func TestReadConfigKeepsThePasswordOutOfTheError(t *testing.T) {
	environment := map[string]string{"GITLAB_TOKEN": "made-up", "GITLAB_URL": "https://me:hunter2@git.example.com:x"}

	_, err := readConfig(func(name string) string { return environment[name] })

	if err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Errorf("readConfig() error = %v, want one without the password", err)
	}
}

// The address is compared with links from a browser, which spells it one way.
func TestReadConfigSpellsTheAddressAsABrowserDoes(t *testing.T) {
	for value, want := range map[string]string{
		"HTTPS://Git.Example.com/GitLab/": "https://git.example.com/GitLab",
		"https://git.example.com:443":     "https://git.example.com",
		"http://git.example.com:80/":      "http://git.example.com",
		"https://git.example.com:8443":    "https://git.example.com:8443",
		"http://[::1]:80":                 "http://[::1]",
	} {
		environment := map[string]string{"GITLAB_TOKEN": "made-up", "GITLAB_URL": value}
		if got, err := readConfig(func(name string) string { return environment[name] }); err != nil || got.gitlabURL != want {
			t.Errorf("readConfig() of %s = %q, %v, want %q", value, got.gitlabURL, err, want)
		}
	}
}

func TestReadConfigAsksForAPlaceWithoutAHomeFolder(t *testing.T) {
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(name, "")
	}
	environment := map[string]string{"GITLAB_TOKEN": "made-up"}

	_, err := readConfig(func(name string) string { return environment[name] })

	if err == nil || !strings.HasPrefix(err.Error(), "set DATABASE_PATH") {
		t.Errorf("readConfig() error = %v, want one that starts with what to do", err)
	}
}
