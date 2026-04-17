package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config holds the git-doodle configuration.
type Config struct {
	Active string          `json:"active"`
	Repos  map[string]Repo `json:"repos"`
}

// Repo represents a registered doodle repository.
type Repo struct {
	Path   string `json:"path"`
	Remote string `json:"remote"`
}

// ConfigDir returns the config directory path (~/.config/git-doodle).
func ConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "git-doodle"), nil
}

// ConfigPath returns the config file path.
func ConfigPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// Load reads the config from disk. Returns an empty config if the file doesn't exist.
func Load() (*Config, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &Config{Repos: make(map[string]Repo)}, nil
	}
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}
	if cfg.Repos == nil {
		cfg.Repos = make(map[string]Repo)
	}
	return &cfg, nil
}

// Save writes the config to disk.
func (c *Config) Save() error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}

// AddRepo registers a new repo and sets it as active.
func (c *Config) AddRepo(name, path, remote string) {
	c.Repos[name] = Repo{Path: path, Remote: remote}
	c.Active = name
}

// SetActive sets the active repo by name.
func (c *Config) SetActive(name string) error {
	if _, ok := c.Repos[name]; !ok {
		return fmt.Errorf("repo %q not found in config", name)
	}
	c.Active = name
	return nil
}

// ActiveRepo returns the currently active repo.
func (c *Config) ActiveRepo() (*Repo, error) {
	if c.Active == "" {
		return nil, fmt.Errorf("no active repo set — run 'git-doodle init <name>' first")
	}
	repo, ok := c.Repos[c.Active]
	if !ok {
		return nil, fmt.Errorf("active repo %q not found in config", c.Active)
	}
	return &repo, nil
}

// ResolveRepo returns the repo for the given name flag, or the active repo if empty.
func (c *Config) ResolveRepo(name string) (*Repo, string, error) {
	if name != "" {
		repo, ok := c.Repos[name]
		if !ok {
			return nil, "", fmt.Errorf("repo %q not found in config", name)
		}
		return &repo, name, nil
	}
	repo, err := c.ActiveRepo()
	if err != nil {
		return nil, "", err
	}
	return repo, c.Active, nil
}
