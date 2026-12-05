package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mdouchement/upathex"
	"go.yaml.in/yaml/v4"
)

type (
	CreateConfig struct {
		AskBeforeRunning bool     `yaml:"ask_before_running"`
		Image            string   `yaml:"image"`
		ShellScript      string   `yaml:"shell_script"`
		Environment      []string `yaml:"environment"`
	}

	UpdateConfig struct {
		AskBeforeRunning bool     `yaml:"ask_before_running"`
		ShellScript      string   `yaml:"shell_script"`
		Environment      []string `yaml:"environment"`
	}

	RunConfig struct {
		AskBeforeRunning bool     `yaml:"ask_before_running"`
		Command          string   `yaml:"command"`
		Volumes          []string `yaml:"volumes"`
		Environment      []string `yaml:"environment"`
		Host             struct {
			PreHook string `yaml:"pre_hook"`
		} `yaml:"host"`
	}

	Config struct {
		Description string       `yaml:"description"`
		DataDir     string       `yaml:"data_dir"`
		LocalImage  string       `yaml:"local_image"`
		Runtime     string       `yaml:"runtime"`
		Create      CreateConfig `yaml:"create"`
		Update      UpdateConfig `yaml:"update"`
		Run         RunConfig    `yaml:"run"`
	}
)

func Load(filename string) (Config, error) {
	var c Config

	payload, err := os.ReadFile(filename)
	if err != nil {
		return c, err
	}

	err = yaml.Unmarshal(payload, &c)
	if err != nil {
		return c, err
	}

	if c.LocalImage == "" {
		c.LocalImage = strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
	}

	if c.Runtime == "" {
		c.Runtime = RuntimePodman
	}
	if !slices.Contains([]string{RuntimeDocker, RuntimePodman}, c.Runtime) {
		return c, fmt.Errorf("unsupported runtime: %s", c.Runtime)
	}

	c.Run.Host.PreHook, err = upathex.ExpandTilde(c.Run.Host.PreHook)
	if err != nil {
		return c, fmt.Errorf("host: pre_hook: %s: %w", c.Run.Host.PreHook, err)
	}

	// Expand volumes pathes to their full path.
	for i, v := range c.Run.Volumes {
		parts := strings.Split(v, ":")
		if len(parts) < 2 || len(parts) > 3 {
			return c, fmt.Errorf("volume %s: invalid format", v)
		}

		parts[0], err = upathex.ExpandTilde(parts[0])
		if err != nil {
			return c, fmt.Errorf("volume %s: %w", v, err)
		}

		parts[1], err = upathex.ExpandTilde(parts[1])
		if err != nil {
			return c, fmt.Errorf("volume %s: %w", v, err)
		}

		c.Run.Volumes[i] = strings.Join(parts, ":")
	}

	// Expand with host env variables.
	for i, v := range c.Create.Environment {
		c.Create.Environment[i] = os.ExpandEnv(v)
	}
	for i, v := range c.Update.Environment {
		c.Update.Environment[i] = os.ExpandEnv(v)
	}
	for i, v := range c.Run.Environment {
		c.Run.Environment[i] = os.ExpandEnv(v)
	}

	return c, nil
}
