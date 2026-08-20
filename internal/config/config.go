package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/7e3b/go-otx"
)

type AdminConfig struct{}

type ServerConfig struct {
	Addr            string     `json:"addr"`
	StartupTimeout  Duration   `json:"startup_timeout"`
	ShutdownTimeout Duration   `json:"shutdown_timeout"`
	HandlerTimeout  Duration   `json:"handler_timeout"`
	Otx             otx.Config `json:"otx"`
}

type Duration struct {
	Value time.Duration
}

func (d *Duration) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		err = fmt.Errorf("json.Unmarshal %q: %w", string(data), err)
		return err
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		err = fmt.Errorf("time.ParseDuration %q: %w", value, err)
		return err
	}
	d.Value = duration
	return nil
}

func LoadServer(path string) (*ServerConfig, error) {
	config := &ServerConfig{}
	if err := load(path, &config); err != nil {
		err = fmt.Errorf("load %q: %w", path, err)
		return nil, err
	}
	return config, nil
}

func LoadAdmin(path string) (AdminConfig, error) {
	config := AdminConfig{}
	if err := load(path, &config); err != nil {
		err = fmt.Errorf("load %q: %w", path, err)
		return AdminConfig{}, err
	}
	return config, nil
}

func load(path string, output any) error {
	bytes, err := os.ReadFile(path)
	if err != nil {
		err = fmt.Errorf("os.ReadFile %q: %w", path, err)
		return err
	}
	if err = json.Unmarshal(bytes, output); err != nil {
		err = fmt.Errorf("json.Unmarshal %q: %w", path, err)
		return err
	}
	return nil
}
