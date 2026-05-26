package store

import (
	"encoding/json"
	"errors"
	"os"

	types "github.com/epicseven-cup/rakan/model"
)

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	return json.Unmarshal(data, v)
}

func LoadHistory() ([]types.HistoryEntry, error) {
	p, err := HistoryPath()
	if err != nil {
		return nil, err
	}
	var entries []types.HistoryEntry
	return entries, readJSON(p, &entries)
}

func SaveHistory(entries []types.HistoryEntry) error {
	if len(entries) > 500 {
		entries = entries[:500]
	}
	p, err := HistoryPath()
	if err != nil {
		return err
	}
	return writeJSON(p, entries)
}

func LoadCollections() ([]types.Collection, error) {
	p, err := CollectionsPath()
	if err != nil {
		return nil, err
	}
	var cols []types.Collection
	return cols, readJSON(p, &cols)
}

func SaveCollections(cols []types.Collection) error {
	p, err := CollectionsPath()
	if err != nil {
		return err
	}
	return writeJSON(p, cols)
}

func LoadEnvironments() ([]types.Environment, error) {
	p, err := EnvironmentsPath()
	if err != nil {
		return nil, err
	}
	var envs []types.Environment
	return envs, readJSON(p, &envs)
}

func SaveEnvironments(envs []types.Environment) error {
	p, err := EnvironmentsPath()
	if err != nil {
		return err
	}
	return writeJSON(p, envs)
}

func LoadConfig() (types.Config, error) {
	p, err := ConfigPath()
	if err != nil {
		return types.Config{}, err
	}
	var cfg types.Config
	return cfg, readJSON(p, &cfg)
}

func SaveConfig(cfg types.Config) error {
	p, err := ConfigPath()
	if err != nil {
		return err
	}
	return writeJSON(p, cfg)
}
