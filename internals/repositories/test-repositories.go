package repositories

import (
	"context"
	"time"

	"github.com/subhashcfa/config"
	"github.com/subhashcfa/internals/modals"
	"go.mongodb.org/mongo-driver/mongo"
)

type TestRepository struct {
	Collection *mongo.Collection
}

func NewTestRepository() *TestRepository {
	// return &TestRepository{
	// 	Collection: config.Client.Database("testdb").Collection("test"),
	// }

	Repo := TestRepository{
		Collection: config.Client.Database("testdb").Collection("test"),
	}
	return &Repo
}

func (r *TestRepository) Insert(ctx context.Context, data modals.Test) (interface{}, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	result, err := r.Collection.InsertOne(ctx, data)
	if err != nil {
		return nil, err
	}

	return result.InsertedID, nil
}
