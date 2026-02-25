package main

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v2"
)

func GetDotfilesPath() string {
	configHome, ok := os.LookupEnv("XDG_CONFIG_HOME")
	if !ok {
		fmt.Println("dpc")
		os.Exit(ErrMissingHome)
	}

	f, err := os.OpenFile(fmt.Sprintf("%s/ocdot/%s", configHome, "config.yaml"), os.O_RDONLY, 0o644)
	if err != nil {
		fmt.Println("Can not open the file:", err)
		os.Exit(98)
	}

	config := ConfigFile{}
	encoderYaml := yaml.NewDecoder(f)
	err = encoderYaml.Decode(&config)
	if err != nil {
		fmt.Println("Error encoding YAML:", err)
		os.Exit(1)
	}

	if config.Path == "" {
		fmt.Println("path is not defined in yaml")
		os.Exit(ErrMissingHome)
	}

	return config.Path
}

func GetRealDotfileByFile(file string) string {
	envHome, ok := os.LookupEnv("HOME")
	if !ok {
		fmt.Println("environment $HOME is ot defined")
		os.Exit(ErrMissingHome)
	}
	return fmt.Sprintf("%v/%v", envHome, file)
}
