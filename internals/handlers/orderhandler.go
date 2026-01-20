package handlers

import (
	"net/http"

	"github.com/subhashcfa/internals/repositories"
	"github.com/subhashcfa/internals/services"
	responses "github.com/subhashcfa/internals/utils/response"
)

func CreateOrder(w http.ResponseWriter, r *http.Request) {
	repo := repositories.NewOrderRepository()
	service := services.NewOrderService(repo)

	order, err := service.CreateOrderService(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	responses.SendJSONResponse(w, http.StatusCreated, "Data added successfully", order)
}

// get orders

func GetOrders(w http.ResponseWriter, r *http.Request) {
	repo := repositories.NewOrderRepository()
	service := services.NewOrderService(repo)

	orders, err := service.GetOrders(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	responses.SendJSONResponse(w, http.StatusOK, "Data fetched successfully", orders)
}

func UpdateOrder(w http.ResponseWriter, r *http.Request) {
	repo := repositories.NewOrderRepository()

	service := services.NewOrderService(repo)
	_, err := service.UpdateOrder(r)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	responses.SendJSONResponse(w, http.StatusOK, "Data updated successfully", nil)
}

// delete order api

func DeleteOrder(w http.ResponseWriter, r *http.Request) {
	repo := repositories.NewOrderRepository()
	service := services.NewOrderService(repo)
	_, err := service.DeleteOrder(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	responses.SendJSONResponse(w, http.StatusOK, "Data deleted successfully", nil)
}
