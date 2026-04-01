package broker

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// LoadAll loads and validates all broker YAML files from the brokers/ directory
// adjacent to the running executable.
func LoadAll() ([]*Broker, error) {
	dir, err := brokersDir()
	if err != nil {
		return nil, err
	}
	return LoadDir(dir)
}

// LoadDir loads and validates all .yaml files in the given directory.
func LoadDir(dir string) ([]*Broker, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read brokers dir %q: %w", dir, err)
	}

	var brokers []*Broker
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		b, err := LoadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		brokers = append(brokers, b)
	}
	return brokers, nil
}

// LoadFile parses and validates a single broker YAML file.
func LoadFile(path string) (*Broker, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read broker file %q: %w", path, err)
	}

	var b Broker
	if err := yaml.Unmarshal(data, &b); err != nil {
		return nil, fmt.Errorf("parse broker file %q: %w", path, err)
	}

	if err := b.Validate(); err != nil {
		return nil, fmt.Errorf("invalid broker %q: %w", path, err)
	}

	return &b, nil
}

// FindByID returns the first broker with the given ID, or nil.
func FindByID(brokers []*Broker, id string) *Broker {
	for _, b := range brokers {
		if b.ID == id {
			return b
		}
	}
	return nil
}

func brokersDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("locate executable: %w", err)
	}
	return filepath.Join(filepath.Dir(exe), "brokers"), nil
}
