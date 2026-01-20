package repositories

import (
	"context"
	"time"

	"github.com/subhashcfa/config"
	"github.com/subhashcfa/internals/modals"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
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

func (o *OrderRepository) GetOrders(ctx context.Context) ([]modals.Orders, error) {

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cursor, err := o.Collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	orders := []modals.Orders{}
	cursor.All(ctx, &orders)

	return orders, nil

}

func (o *OrderRepository) UpdateOrder(order modals.Orders, ctx context.Context) (interface{}, error) {

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	orderData, err := o.Collection.UpdateOne(ctx, bson.M{"_id": order.ID}, bson.M{"$set": order})
	if err != nil {
		return nil, err
	}

	return orderData, nil

}

func (o *OrderRepository) DeleteOrder(id primitive.ObjectID, ctx context.Context) (*mongo.DeleteResult, error) {

	ctx, cancal := context.WithTimeout(ctx, 5*time.Second)
	defer cancal()
	result, err := o.Collection.DeleteOne(ctx, bson.M{"id": id})
	if err != nil {
		return nil, err
	}
	return result, nil

}
