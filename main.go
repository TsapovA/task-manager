package main

import (
	"errors"
	"log"
	"task-manager/cmd"

	"github.com/spf13/viper"
)

func main() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			log.Fatalf("Error reading config: %s", err)
		}
		// no config file — fall back to default
	}
	path := viper.GetString("path")
	if path == "" {
		path = "tasks.json"
	}

	cmd.Execute(path)
}
