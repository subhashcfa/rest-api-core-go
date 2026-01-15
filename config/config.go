package config

import (
	"log"
	"os"
)

// type Config struct {
// 	DatabaseURL string
// 	Port        int
// }

type Configs struct {
	DatabaseURL string
	Port        string
}

func LoadConfig() *Configs {
	conf := Configs{}
	db := os.Getenv("DATABASE_URL")
	if db == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	port := os.Getenv("PORT")

	if port == "" {
		log.Fatal("PORT is not set")
	}

	conf.DatabaseURL = db
	conf.Port = port

	return &conf

	// port, _ := strconv.Atoi(os.Getenv("PORT"))
	// fmt.Println("yes called here", port)
	// return &Config{
	// 	DatabaseURL: os.Getenv("DATABASE_URL"),
	// 	Port:        port,
	// }
}
