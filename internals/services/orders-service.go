package services

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/subhashcfa/internals/modals"
	"github.com/subhashcfa/internals/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OrderService struct {
	Repo *repositories.OrderRepository
}

func NewOrderService(repo *repositories.OrderRepository) *OrderService {
	log.Printf("Repository: %+v\n", repo)
	return &OrderService{Repo: repo}
}

func (s *OrderService) CreateOrderService(r *http.Request) (*modals.Orders, error) {
	orderData := modals.Orders{}
	json.NewDecoder(r.Body).Decode(&orderData)
	createdOrder, err := s.Repo.CreateOrder(orderData, r.Context())
	log.Printf("Created Order: %+v\n", createdOrder)
	if err != nil {
		return nil, err
	}

	order := modals.Orders{
		ID:           createdOrder.(primitive.ObjectID),
		User_Id:      orderData.User_Id,
		Order_Name:   orderData.Order_Name,
		Company_Name: orderData.Company_Name,
		Quantity:     orderData.Quantity,
	}

	return &order, nil

}

func (s *OrderService) GetOrders(r *http.Request) (*[]modals.Orders, error) {

	order, err := s.Repo.GetOrders(r.Context())

	if err != nil {
		log.Println("err", err)
		return nil, err
	}

	return &order, nil

}

func (s *OrderService) UpdateOrder(r *http.Request) (*modals.Orders, error) {
	updateData := modals.Orders{}
	err := json.NewDecoder(r.Body).Decode(&updateData)
	if err != nil {
		log.Println("err", err)
		return nil, err
	}

	_, err = s.Repo.UpdateOrder(updateData, r.Context())
	if err != nil {
		log.Println("err", err)
		return nil, err
	}

	return &updateData, nil
}
