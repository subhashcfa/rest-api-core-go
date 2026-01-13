package responses

import (
	"encoding/json"
	"log"
	"net/http"
)

type Response struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

const (
	StatusOK    = "OK"
	StatusError = "Error"
)

func GeneralError(err error) Response {
	return Response{
		Status: StatusError,
		Error:  err.Error(),
	}
}

func ErrorResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	// Set the status code
	w.WriteHeader(statusCode)
	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		// If there's an error encoding the payload, send a 500 Internal Server Error response
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

}

func SendJSONResponse(w http.ResponseWriter, statusCode int, message string, payload interface{}) {

	log.Println("payload====", payload)
	// Set the content type to JSON
	w.Header().Set("Content-Type", "application/json")

	// Set the status code
	w.WriteHeader(statusCode)

	data := map[string]interface{}{
		"message": message,
		"status":  statusCode,
		"data":    payload,
	}

	// Encode the payload as JSON and write it to the response
	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		// If there's an error encoding the payload, send a 500 Internal Server Error response
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

}
