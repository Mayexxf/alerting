package main

import (
	"fmt"
	"github.com/joho/godotenv"
	"github.com/robfig/cron/v3"
	"github.com/spf13/pflag"
	"log"
	"os"
	"sanador-alert/internal/config"
	"sanador-alert/internal/trigger"
)

func main() {

	var configPath string

	fs := pflag.NewFlagSet(os.Args[0], pflag.ExitOnError)
	fs.StringVar(&configPath, "config", "config.yaml", "config file path")
	if err := fs.Parse(os.Args[1:]); err != nil {
		log.Fatal(err)
	}

	cfg, err := config.ParseConfig(configPath)
	if err != nil {
		log.Fatal(err)
	}

	c := cron.New()
	_, err = c.AddFunc("* 9 * * *", func() {
		if err := trigger.OnTrigger(cfg); err != nil {
			log.Fatal(err)
		}
	})
	if err != nil {
		log.Fatal(err)
	}
	c.Start()
	fmt.Println("cron started")

	//if err := trigger.OnTrigger(cfg); err != nil {
	//	log.Fatal(err.Error())
	//}

	select {}
}

func init() {
	if err := godotenv.Load("config.local.yaml"); err != nil {
		log.Println("Warning: config.local.yaml file not found, will use environment variables")
	}
}
