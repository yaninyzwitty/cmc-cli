package config

import "github.com/yaninyzwitty/cmc-cli/shared/log"

type loadOptions struct {
	env            string
	configDir      string
	zone           string
	configFilePath string
	// useEmbeddedOnly bool
}

type loadOption func(*loadOptions)

// WithEnv sets the environment name  configuration loading (e.g., "development", "production").
// if empty it sets to development
func WithEnv(env string) loadOption {
	return func(lo *loadOptions) {
		if env != "" {
			lo.env = env
		}
	}
}

// this set the directory file path where configuration files will be located
func WithConfigDir(configDir string) loadOption {
	return func(lo *loadOptions) {
		if configDir != "" {
			lo.configDir = configDir

		}
	}
}

// WithConfigFile sets a specific configuration file path to load.
func WithConfigFile(configFile string) loadOption {
	return func(lo *loadOptions) {
		if configFile != "" {
			lo.configFilePath = configFile
		}
	}
}

func Load(opts ...loadOption) (*log.Config, error) {
	cfg := &log.Config{}
	options := &loadOptions{}

	for _, opt := range opts {
		opt(options)
	}
	if err := options.load(cfg); err != nil {
		return nil, err
	}
	return cfg, nil

}

func (opts *loadOptions) load(config any) error {
	return nil

}
