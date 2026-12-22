package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

func getConfigFilePath() (string, error) {
	homeDirectory, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("couldn't find home directory: %w", err)
	}
	return filepath.Join(homeDirectory, configFileName), nil
}

func write(cfg Config) error {
	fullPath, err := getConfigFilePath()
	if err != nil {
		return err
	}

	file, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("couldn't write config file: %w", err)
	}
	defer file.Close()

	if err := json.NewEncoder(file).Encode(&cfg); err != nil {
		return fmt.Errorf("couldn't write config file %s: %w", fullPath, err)
	}
	return nil
}
