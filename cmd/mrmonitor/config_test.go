package main

import (
	"strings"
	"testing"
)

func TestReadConfig(t *testing.T) {
	tests := []struct {
		name        string
		environment map[string]string
		want        config
	}{
		{
			name:        "defaults",
			environment: map[string]string{"GITLAB_TOKEN": "made-up"},
			want: config{
				gitlabURL:   "https://gitlab.com",
				gitlabToken: "made-up",
				host:        "127.0.0.1",
				port:        "8080",
				webDir:      "dist",
			},
		},
		{
			name: "everything set",
			environment: map[string]string{
				"GITLAB_URL":   "https://git.example.com/gitlab/",
				"GITLAB_TOKEN": "made-up",
				"HOST":         "0.0.0.0",
				"PORT":         "9000",
				"WEB_DIR":      "web",
			},
			want: config{
				gitlabURL:   "https://git.example.com/gitlab",
				gitlabToken: "made-up",
				host:        "0.0.0.0",
				port:        "9000",
				webDir:      "web",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := readConfig(func(name string) string { return test.environment[name] })
			if err != nil {
				t.Fatalf("readConfig() error = %v", err)
			}
			if got != test.want {
				t.Errorf("readConfig() = %+v, want %+v", got, test.want)
			}
		})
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
