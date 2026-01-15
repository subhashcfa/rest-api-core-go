package routes

import (
	"net/http"

	"github.com/subhashcfa/internals/handlers"
)

func SetupRoutes() {
	// log.Println("hey come here")
	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		// log.Println("Request received", r.Method)
		switch r.Method {
		case http.MethodGet:
			handlers.GetUser(w, r)

		case http.MethodPost:
			handlers.CreateUser(w, r)

		case http.MethodPatch:
			handlers.UpdateUser(w, r)

		case http.MethodDelete:
			handlers.DeleteUser(w, r)

		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})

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
		}
	})
	http.HandleFunc("/orders/update", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handlers.UpdateOrder(w, r)
		}
	})

}
