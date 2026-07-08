package config

import (
	"errors"
	"os"

	"github.com/jekymicro/jekymicro/config"
	"gopkg.in/yaml.v3"
)

var (
	errMissingMongoURI        = errors.New("mail config: MongoDB URI is required")
	errMissingMongoDatabase   = errors.New("mail config: MongoDB Database is required")
	errMissingMongoCollection = errors.New("mail config: MongoDB Collection is required")
)

const (
	defaultUserCount = 1000
	defaultMailNum   = 30
)

// MongoConfig defines MongoDB connection settings for the mail service.
type MongoConfig struct {
	URI        string `yaml:"URI"`
	Database   string `yaml:"Database"`
	Collection string `yaml:"Collection"`
	TimeoutSec int    `yaml:"TimeoutSec"`
}

// CacheConfig defines Ristretto cache settings.
type CacheConfig struct {
	UserCount int `yaml:"UserCount"`
	MailNum   int `yaml:"MailNum"`
}

// MailConfig extends jekymicro's CommonConfig with mail-specific fields.
type MailConfig struct {
	*config.CommonConfig `yaml:",inline"`
	Mongo MongoConfig `yaml:"MongoDB"`
	Cache CacheConfig `yaml:"Cache"`
}

// LoadMailConfig reads and parses the mail service YAML configuration.
func LoadMailConfig(path string) (*MailConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &MailConfig{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Validate checks that required fields are present and applies defaults.
func (c *MailConfig) Validate() error {
	if c.Mongo.URI == "" {
		return errMissingMongoURI
	}
	if c.Mongo.Database == "" {
		return errMissingMongoDatabase
	}
	if c.Mongo.Collection == "" {
		return errMissingMongoCollection
	}
	if c.Cache.UserCount == 0 {
		c.Cache.UserCount = defaultUserCount
	}
	if c.Cache.MailNum == 0 {
		c.Cache.MailNum = defaultMailNum
	}
	return nil
}
