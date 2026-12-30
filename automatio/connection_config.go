package automatio

import "github.com/turbot/steampipe-plugin-sdk/v6/plugin"

type automatioConfig struct {
	APIKey *string `hcl:"api_key"`
}

func configInstance() interface{} {
	return &automatioConfig{}
}

func getConfig(connection *plugin.Connection) automatioConfig {
	if connection == nil {
		return automatioConfig{}
	}
	switch config := connection.GetConfig().(type) {
	case automatioConfig:
		return config
	case *automatioConfig:
		if config != nil {
			return *config
		}
	}
	return automatioConfig{}
}
