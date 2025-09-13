package config

import (
	"github.com/spf13/viper"
	"strings"
)

type (
	Config struct {
		Service struct {
			ProxyMarketURL    string `mapstructure:"proxy_market_url"`
			ProxyMarketAPIKey string `mapstructure:"proxy_market_api_key"`
			SMSRuURL          string `mapstructure:"sms_ru_url"`
			SMSRuAPIKey       string `mapstructure:"sms_ru_api_key"`
		} `mapstructure:"service"`
		Email struct {
			SMTPHost string `mapstructure:"smtp_host"`
			SMTPPort int    `mapstructure:"smtp_port"`
			SMTPUser string `mapstructure:"smtp_user"`
			SMTPPass string `mapstructure:"smtp_pass"`
			EmailTo  string `mapstructure:"email_to"`
		} `mapstructure:"email"`
	}
)

func ParseConfig(path string) (*Config, error) {
	viper.AutomaticEnv()
	viper.SetConfigType("yaml")
	viper.AddConfigPath(path)
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	config := &Config{}

	return config, viper.Unmarshal(config)
}
