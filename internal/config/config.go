package config

import (
	"encoding/json"
	"os"
	"fmt"
)

type Config struct {
	Db_url 		  string `json:"db_url"`
	Current_user_name string `json:"current_user_name"`
}

func getPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("Error while getting home dir: %v", err)
	}
	path := homeDir + "/.gatorconfig.json"
	return path, nil	
}

func Read(jsonFromPath... string) (Config, error) {
	path, err := getPath() 
	if err != nil {
		return Config{}, err
	}

	if len(jsonFromPath) > 0 {
		path = jsonFromPath[0]
	}
	
	// Read the json data
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("Error while opening file: %v", err)
	}

	config, err := getConfig(data)
	if err != nil {
		return Config{}, err
	}
	return config, nil
	
}

func getConfig(data []byte) (Config, error) {
	// Unmarshall the json
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf("Error while Unmarshaling json: %v", err)
	}

	return config, nil
	
}

func (cfg *Config) SetUser(username string) error {
	cfg.Current_user_name = username
	path, err := getPath()
	if err != nil {
		return err
	}

	// Marshal the cfg
	data, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("Error while Marshaling JSON: %v", err)
	}
	
	// Write the cfg
	err = os.WriteFile(path, data, 0644)
	if err != nil {
		return fmt.Errorf("Error trying write cfg: %v", err)
	}
	return nil
} 
