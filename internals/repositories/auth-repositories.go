package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/subhashcfa/config"
	"github.com/subhashcfa/internals/modals"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuthRepo struct {
	Collection *mongo.Collection
}

func AuthRepository() *AuthRepo {
	return &AuthRepo{
		Collection: config.Client.Database("testdb").Collection("users"),
	}
}

func (o *AuthRepo) CheckAcount(ctx context.Context, email string) (*modals.User, error) {
	fmt.Println("called repo", email)
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	user := &modals.User{}
	err := o.Collection.FindOne(ctx, bson.M{"email": email}).Decode(user)
	if err != nil {
		fmt.Println("Error finding user:", err)
		return nil, err
	}

	fmt.Println("user", user)
	return user, nil
}
