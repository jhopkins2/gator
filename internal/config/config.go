package config

import (
	"os"
	"path/filepath"
	"fmt"
	"errors"
	"encoding/json"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DatabaseURL 		string		`json:"db_url"`
	CurrentUserName 	string		`json:"current_user_name"`
}

func Read() (Config, error) {

	configFilePath, fpErr := getConfigFilePath()
	if fpErr != nil {
		return Config{}, fpErr
	}

	data, readErr := os.ReadFile(configFilePath)
	if readErr != nil {
		return Config{}, fmt.Errorf("File Read Error: %v", readErr)
	}

	var cfg Config
	if decodeErr := json.Unmarshal(data, &cfg); decodeErr != nil {
		return Config{}, fmt.Errorf("Decode Data Error: %v", decodeErr)
	}

	return cfg, nil
}

func (c *Config) SetUser(userName string)  error {
	c.CurrentUserName = userName
	
	writeErr := write(*c)
	if writeErr != nil {
		return writeErr
	}

	return nil
}

func write(cfg Config) error {
	configFilePath, fpErr := getConfigFilePath()
	if fpErr != nil {
		return fpErr
	}

	data, dataErr := json.Marshal(cfg)
	if dataErr != nil {
		return fmt.Errorf("Encoding Error: %v", dataErr)
	}

	writeErr := os.WriteFile(configFilePath, data, 0644)
	if writeErr != nil {
		return fmt.Errorf("Write Error: %v", writeErr)
	}

	return nil
}

func getConfigFilePath() (string, error) {
	homeDir, homeErr := os.UserHomeDir()
	if homeErr != nil {
		return "", fmt.Errorf("Home Directory Error: %v", homeErr)
	}

	gatorConfigFilePath := filepath.Join(homeDir, configFileName)
	_, fileNotExistErr := os.Stat(gatorConfigFilePath)

	if errors.Is(fileNotExistErr, os.ErrNotExist) {
		return "", fmt.Errorf("File Not Exist Error: %v", fileNotExistErr)
	}

	return gatorConfigFilePath, nil
}
