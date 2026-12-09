package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

const (
	modeLocal   = "local"
	modeAPI     = "api"
	defaultPort = "6543"
)

type config struct {
	Mode string `toml:"mode"`
	Addr string `toml:"addr"`
}

func loadConfig(path string) (config, error) {
	cfg := config{Mode: modeLocal}
	meta, err := toml.DecodeFile(path, &cfg)
	if errors.Is(err, os.ErrNotExist) {
		if err := createDefaultConfig(path); err != nil {
			return config{}, err
		}
		meta, err = toml.DecodeFile(path, &cfg)
	}
	if err != nil {
		return config{}, fmt.Errorf("%s: %w", path, err)
	}
	if unknown := meta.Undecoded(); len(unknown) > 0 {
		return config{}, fmt.Errorf("%s: 未知配置项 %s", path, unknown[0])
	}
	var defaultAddr string
	switch cfg.Mode {
	case modeLocal:
		defaultAddr = "127.0.0.1:" + defaultPort
	case modeAPI:
		defaultAddr = "0.0.0.0:" + defaultPort
	default:
		return config{}, fmt.Errorf("%s: mode 必须为 %q 或 %q，当前值为 %q", path, modeLocal, modeAPI, cfg.Mode)
	}
	if cfg.Addr == "" {
		cfg.Addr = defaultAddr
	}
	return cfg, nil
}

func createDefaultConfig(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if errors.Is(err, os.ErrExist) {
		return nil // Another process created the config after the first read.
	}
	if err != nil {
		return err
	}
	_, err = f.WriteString("# local 托管前端和 API，api 只提供 API。\nmode = \"local\"\n\n# addr = \"127.0.0.1:" + defaultPort + "\"\n")
	if err = errors.Join(err, f.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}
