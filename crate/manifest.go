package crate

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Manifest struct {
	Description string    `yaml:"description"`
	Image       string    `yaml:"image"`
	Env         StringMap `yaml:"env"`
	Mounts      []string  `yaml:"mounts"`
	Ports       []string  `yaml:"ports"`
	Services    []Service `yaml:"services"`
}

type Service struct {
	Name    string    `yaml:"name"`
	Image   string    `yaml:"image"`
	Env     StringMap `yaml:"env"`
	Ports   []string  `yaml:"ports"`
	Volumes []string  `yaml:"volumes"`
	Command []string  `yaml:"command"`
}

type StringMap map[string]string

func ParseManifest(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &m, nil
}

func (m *Manifest) IsMultiContainer() bool {
	return m != nil && len(m.Services) > 0
}
