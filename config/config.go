package config

import "github.com/spf13/viper"

func New() *viper.Viper {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	return v
}

func Init(v *viper.Viper) error {
	return v.ReadInConfig()
}
