package config

import (
	"os"
	"wheres-my-pizza/Tracking-service/internal/core/domain"

	"gopkg.in/yaml.v3"
)

func Load() (*domain.Config, error) {

	data, err := os.ReadFile("./../config.yml")
	// fmt.Println(string(data))
	if err != nil {
		return nil, err
	}

	return ParseYmlfile(data)
}

func ParseYmlfile(raw []byte) (*domain.Config, error) {
	var res domain.Config

	err := yaml.Unmarshal(raw, &res)
	if err != nil {
		return nil, err
	}

	return &res, nil
}
