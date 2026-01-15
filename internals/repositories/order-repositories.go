package repositories

import (
	"context"
	"time"

	"github.com/subhashcfa/config"
	"github.com/subhashcfa/internals/modals"
	"go.mongodb.org/mongo-driver/mongo"
)

type OrderRepository struct {
	Collection *mongo.Collection
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{
		Collection: config.Client.Database("testdb").Collection("orders"),
	}
}

func (o *OrderRepository) CreateOrder(order modals.Orders, ctx context.Context) (interface{}, error) {

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	orderData, err := o.Collection.InsertOne(ctx, order)
	if err != nil {
		return nil, err
	}

	return orderData.InsertedID, nil

}
