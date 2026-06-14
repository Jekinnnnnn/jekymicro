package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// CommonConfig defines the minimal runtime configuration for a service.
// Users can extend this with application-specific fields.
type CommonConfig struct {
	Log            LogConfig            `yaml:"Log"`
	Version        string               `yaml:"Version"`
	Weight         string               `yaml:"Weight"`
	GRPCReportAddr string               `yaml:"GRPCReportAddr"`
	GRPCListenAddr string               `yaml:"GRPCListenAddr"`
	BinName        string               `yaml:"BinName"`
	GRPCServiceName string              `yaml:"GRPCServiceName"`
	GRPCServerType string               `yaml:"GRPCServerType"`
	PPROFAddr      string               `yaml:"PPROFAddr"`
	ServiceAlertWebhook string          `yaml:"ServiceAlertWebhook"`
	Nacos          map[string]NacosConfig `yaml:"Nacos"`
	Service        map[string]ServiceConfig `yaml:"Service"`
}

// LogConfig defines logger configuration.
type LogConfig struct {
	Level    string `yaml:"Level"`
	FilePath string `yaml:"FilePath"`
	FileName string `yaml:"FileName"`
}

// NacosConfig defines Nacos client configuration.
type NacosConfig struct {
	Addr        []string `yaml:"Addr"`
	Group       string   `yaml:"Group"`
	NamespaceId string   `yaml:"NamespaceId"`
	DataId      string   `yaml:"DataId"`
}

// ServiceConfig defines downstream service call constraints.
type ServiceConfig struct {
	Version []string `yaml:"Version"`
}

// LoadConfig reads and parses a YAML config file.
func LoadConfig(path string) (*CommonConfig, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := new(CommonConfig)
	if err := yaml.Unmarshal(file, cfg); err != nil {
		return nil, err
	}
	if cfg.BinName == "" {
		cfg.BinName = "service"
	}
	cfg.Log.FileName = cfg.BinName
	return cfg, nil
}
