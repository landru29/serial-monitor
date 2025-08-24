package main

import (
	"errors"
	"strings"

	"github.com/kelseyhightower/envconfig"
	"github.com/landru29/serial-monitor/internal/transport/serial"
	"github.com/spf13/viper"
)

type options struct {
	PortName serial.PortName `default:"default" json:"portName" mapstructure:"portname" yaml:"portName"`
	BitRate  int             `default:"115200"  json:"bitRate"  mapstructure:"bit_rate"  yaml:"bitRate"`
}

func processOptions(opts *options) error {
	viperConfiguration := viper.New()

	viperConfiguration.SetConfigName("serial-monitor")
	viperConfiguration.SetConfigType("yaml")
	viperConfiguration.AddConfigPath(".")
	viperConfiguration.AddConfigPath("$HOME/.serial-monitor")
	viperConfiguration.AddConfigPath("/etc/serial-monitor/")
	viperConfiguration.SetEnvPrefix("SERIAL_MONITOR")
	viperConfiguration.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viperConfiguration.AutomaticEnv()
	err := viperConfiguration.ReadInConfig()
	if err != nil {
		var notFoundErr viper.ConfigFileNotFoundError

		if !errors.As(err, &notFoundErr) {
			return err
		}
	}

	if err := envconfig.Process("cnc", opts); err != nil {
		return err
	}

	if err := viperConfiguration.Unmarshal(opts); err != nil {
		return err
	}

	return nil
}
