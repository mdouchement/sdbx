package main

import (
	"strings"
)

const (
	RuntimeDocker = "docker"
	RuntimePodman = "podman"
)

func ApplyRuntimeAdapter(runtime string, cfg BoxConfig) BoxConfig {
	switch runtime {
	case RuntimeDocker:
		return runtimeAdapterDocker(cfg)
	case RuntimePodman:
		return runtimeAdapterPodman(cfg)
	default:
		return cfg
	}
}

func runtimeAdapterDocker(cfg BoxConfig) BoxConfig {
	for i, volume := range cfg.Volumes {
		cfg.Volumes[i] = strings.TrimSuffix(volume, ",U") // Trim podman suffix if present
	}

	return cfg
}

func runtimeAdapterPodman(cfg BoxConfig) BoxConfig {
	cfg.ExtraArgs = append(cfg.ExtraArgs,
		"--userns", "keep-id",
	)

	return cfg
}
