package routes

import (
	"net/http"

	"github.com/subhashcfa/internals/handlers"
	"github.com/subhashcfa/internals/middleware"
)

func SetupRoutes() {
	// log.Println("hey come here")
	// http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
	// 	// log.Println("Request received", r.Method)
	// 	switch r.Method {
	// 	case http.MethodGet:
	// 		handlers.GetUser(w, r)

	// 	case http.MethodPost:
	// 		handlers.CreateUser(w, r)

	// 	case http.MethodPatch:
	// 		handlers.UpdateUser(w, r)

	// 	case http.MethodDelete:
	// 		handlers.DeleteUser(w, r)

	// 	default:
	// 		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	// 	}
	// })

	http.HandleFunc("/users/login", handlers.Login)

	http.Handle("/users", middleware.Chain(
		http.HandlerFunc(handlers.GetUser),
		middleware.Logger,
		middleware.JwtAuth,
	))
	http.Handle("/users/create-user", middleware.Chain(
		http.HandlerFunc(handlers.CreateUser),
		middleware.Logger,
	))

	http.HandleFunc("/test-route", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handlers.TestRoute(w, r)
		}
	})

	// orders routes
	http.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handlers.CreateOrder(w, r)
		case http.MethodGet:
			handlers.GetOrders(w, r)
		case http.MethodDelete:
			handlers.DeleteOrder(w, r)
		}
	})
	http.HandleFunc("/orders/update", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handlers.UpdateOrder(w, r)
		}
	})

}
