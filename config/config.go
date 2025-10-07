package config

import (
	"regexp"
)

type Config struct {
	RunMode           string `mapstructure:"runMode"` // dev or prod
	LogMode           string `mapstructure:"logMode"` // file or ""
	RabbitAddress     string `mapstructure:"rabbitAddress"`
	DatabaseAddress   string `mapstructure:"databaseAddress"`
	PrometheusAddress string `mapstructure:"prometheusAddress"`
	KubeConfigPath    string `mapstructure:"kubeConfigPath"`
}

func (c *Config) GetRabbitHost() string {
	regex := regexp.MustCompile(`amqps?://\w+:\w+@([a-zA-Z0-9-.]+)(:\d{2,5})?`)
	matches := regex.FindStringSubmatch(c.RabbitAddress)
	return matches[1]
}

func (c *Config) GetRabbitPort() string {
	regex := regexp.MustCompile(`amqps?://\w+:\w+@([a-zA-Z0-9-.]+)(:(\d{2,5}))?`)
	matches := regex.FindStringSubmatch(c.RabbitAddress)
	return matches[3]
}
