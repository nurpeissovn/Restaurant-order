package config

import (
	"encoding/json"
	"fmt"
	"os"
	"wheres-my-pizza/Tracking-service/internal/core/domain"
)

func Load() (*domain.DatabaseConfig, error) {

	data, err := os.ReadFile("./../config.yml")
	fmt.Println(string(data))
	if err != nil {
		return nil, err
	}
	fmt.Println("passed readfile", "why")
	var cfg domain.DatabaseConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	fmt.Println(cfg)
	return &cfg, nil
}

func ParseYmlfile(raw []byte) domain.DatabaseConfig {

	

	return 
}