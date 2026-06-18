package couchdb

import (
	"github.com/spf13/viper"
)

// Config represents the client configuration commonly mapped by tools like Viper.
type Config struct {
	URL      string `mapstructure:"url" json:"url" yaml:"url"`
	Username string `mapstructure:"username" json:"username" yaml:"username"`
	Password string `mapstructure:"password" json:"password" yaml:"password"`
}

// NewClientFromConfig creates a new CouchDB client using a defined Config struct.
func NewClientFromConfig(cfg Config) (*Client, error) {
	return NewClient(cfg.URL, cfg.Username, cfg.Password)
}

// NewClientFromViper extracts CouchDB configuration natively from a Viper instance.
// It is recommended to pass a scoped sub-tree (e.g. `viper.Sub("couchdb")`).
func NewClientFromViper(v *viper.Viper) (*Client, error) {
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return NewClientFromConfig(cfg)
}
