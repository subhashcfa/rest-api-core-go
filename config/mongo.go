package config

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Client *mongo.Client

func ConnectDb(url string) {
	// Database connection logic will go here
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	log.Println("ctx----", ctx)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(url))
	if err != nil {
		log.Fatal(err)
	}
	Client = client
	log.Println("MongoDB connected")
}
