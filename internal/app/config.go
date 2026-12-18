package app

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/kevinburke/ssh_config"
)

type Server struct {
	Name          string
	Hostname      string
	User          string
	Port          string // No point in using int
	IdentityFile  string
	UsingPassword bool
}

func LoadConfig() []Server {
	var list []Server

	homeDir, err := os.UserHomeDir()
	if err != nil {
		slog.Error("failed to get user home directory", slog.Any("err", err))
		return list
	}

	path := filepath.Join(homeDir, ".ssh", "config")
	// TODO: check file/directory exists and create it
	data, err := os.ReadFile(path)
	if err != nil {
		slog.Error("failed to read ssh config", slog.Any("err", err))
		return list
	}

	config, err := ssh_config.Decode(bytes.NewReader(data))
	if err != nil {
		slog.Error("failed to decode ssh config", slog.Any("err", err))
		return list
	}

	for _, h := range config.Hosts {
		for _, pattern := range h.Patterns {
			name := pattern.String()

			// Skip wildcard and negated patterns
			if strings.ContainsAny(name, "*?!") {
				continue
			}

			hostname, _ := config.Get(name, "HostName")
			user, _ := config.Get(name, "User")
			port, _ := config.Get(name, "Port")
			identityFiles, _ := config.GetAll(name, "IdentityFile")

			// TODO: support multiple? unsure
			var identityFile string
			if len(identityFiles) > 0 {
				identityFile = identityFiles[0]
			}

			// Default port to 22 if missing
			if port == "" {
				port = "22"
			}

			server := Server{
				Name:         name,
				Hostname:     hostname,
				User:         user,
				Port:         port,
				IdentityFile: identityFile,
			}

			list = append(list, server)
		}
	}

	return list
}
