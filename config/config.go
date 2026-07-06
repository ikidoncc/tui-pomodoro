package config

import (
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

type Config struct {
	WorkDuration       int    `toml:"work_duration"`        // in minutes
	ShortBreakDuration int    `toml:"short_break_duration"` // in minutes
	LongBreakDuration  int    `toml:"long_break_duration"`  // in minutes
	LongBreakInterval  int    `toml:"long_break_interval"`  // work cycles count before long break
	AutoStartBreak     bool   `toml:"auto_start_break"`     // automatically start break session
	AutoStartWork      bool   `toml:"auto_start_work"`      // automatically start focus session after break
	SoundEnabled       bool   `toml:"sound_enabled"`        // audio chime alert
	NotificationEnable bool   `toml:"notification_enabled"` // desktop notifications
	Theme              string `toml:"theme"`                // "dracula", "nord", "tokyo_night", "gruvbox", "default"
}

func DefaultConfig() Config {
	return Config{
		WorkDuration:       25,
		ShortBreakDuration: 5,
		LongBreakDuration:  15,
		LongBreakInterval:  4,
		AutoStartBreak:     false,
		AutoStartWork:      false,
		SoundEnabled:       true,
		NotificationEnable: true,
		Theme:              "dracula",
	}
}

func GetConfigPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		configDir = filepath.Join(home, ".config")
	}
	appDir := filepath.Join(configDir, "tui-pomodoro")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(appDir, "config.toml"), nil
}

func LoadConfig() (Config, error) {
	cfg := DefaultConfig()
	path, err := GetConfigPath()
	if err != nil {
		return cfg, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			_ = SaveConfig(cfg)
			return cfg, nil
		}
		return cfg, err
	}

	err = toml.Unmarshal(data, &cfg)
	if err != nil {
		return DefaultConfig(), err
	}
	return cfg, nil
}

func SaveConfig(cfg Config) error {
	path, err := GetConfigPath()
	if err != nil {
		return err
	}
	data, err := toml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
