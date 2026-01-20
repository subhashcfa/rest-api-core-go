package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/subhashcfa/config"
	"github.com/subhashcfa/internals/modals"
	"github.com/subhashcfa/internals/utils"
	responses "github.com/subhashcfa/internals/utils/response"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func CreateUser(w http.ResponseWriter, r *http.Request) {
	body := modals.User{}
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		responses.ErrorResponse(w, http.StatusBadRequest, responses.GeneralError(fmt.Errorf("empty body")))
		return
	}

	// DEBUG: Log the received data
	fmt.Println("DEBUG - Received email:", body.Email)
	fmt.Println("DEBUG - Received password (plain):", body.Password)
	fmt.Println("DEBUG - Password length:", len(body.Password))

	collection := config.Client.Database("testdb").Collection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// make hashed password
	fmt.Println("body.Password", body.Password)
	hash, err := utils.HashPassword(body.Password)
	fmt.Println("hash-----", hash)
	if err != nil {
		responses.ErrorResponse(w, http.StatusBadRequest, responses.GeneralError(fmt.Errorf("empty body")))
		return
	}

	body.Password = hash
	saveData, error := collection.InsertOne(ctx, body)
	if error != nil {
		// fmt.Println("DEBUG - DB insertion error:", error)
		responses.ErrorResponse(w, http.StatusBadRequest, responses.GeneralError(fmt.Errorf("empty body")))
		return
	}

	slog.Info("user created successfully", slog.String("userId", fmt.Sprint(saveData.InsertedID)))
	response := map[string]interface{}{
		"id":       saveData.InsertedID,
		"name":     body.Name,
		"email":    body.Email,
		"age":      body.Age,
		"password": hash, // Include hash for verification
	}
	responses.SendJSONResponse(w, http.StatusCreated, "User created successfully", response)
}

// func Login(w http.ResponseWriter, r *http.Request) {

// }

func GetUser(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value("user").(*utils.JwtPayload)

	fmt.Println("user", user)

	id := r.URL.Query().Get("id")
	collection := config.Client.Database("testdb").Collection("users") // it use in which collection we have to use to insert data
	// log.Println("Decoded Body:", collection)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if id != "" {
		objId, err := primitive.ObjectIDFromHex(id)
		if err != nil {
			// http.Error(w, "Invalid id", http.StatusBadRequest)
			responses.ErrorResponse(w, http.StatusBadRequest, responses.GeneralError(fmt.Errorf("empty body")))
			return
		}

		result := collection.FindOne(ctx, bson.M{"_id": objId})
		if result.Err() != nil {
			responses.ErrorResponse(w, http.StatusBadRequest, responses.GeneralError(fmt.Errorf("empty body")))
			// http.Error(w, "user not found", http.StatusNotFound)
			return
		}

		// log.Println("result", result)

		user := modals.User{}
		result.Decode(&user)

		response := map[string]interface{}{
			"data": user,
		}
		responses.SendJSONResponse(w, http.StatusOK, "Data fetched successfully", response)
		return
	}

	// cursor, error := collection.Find(ctx, bson.M{})
	// projection is used like select name,age,email same like mysql
	projection := bson.M{
		"name":  1,
		"email": 1,
		"age":   1,
	}

	// it is used for order by setup
	sort := bson.D{
		{Key: "name", Value: 1}, // ASC
		// {Key: "name", Value: -1} // DESC
	}
	opts := options.Find().
		SetProjection(projection).
		SetSort(sort)
	// log.Println("optsss--=-=--=-=-=-==", opts)
	cursor, error := collection.Find(ctx, bson.M{}, opts)
	if error != nil {
		// http.Error(w, error.Error(), http.StatusInternalServerError)
		responses.ErrorResponse(w, http.StatusBadRequest, responses.GeneralError(fmt.Errorf("empty body")))
		return
	}
	var users []modals.User
	cursor.All(ctx, &users)

	response := map[string]interface{}{
		"data": users,
	}
	responses.SendJSONResponse(w, http.StatusOK, "Data fetched successfully", response)
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		// http.Error(w, "id is required", http.StatusBadRequest)
		responses.ErrorResponse(w, http.StatusBadRequest, responses.GeneralError(fmt.Errorf("empty body")))
		return
	}

	objId, err := primitive.ObjectIDFromHex(id)

	if err != nil {
		// http.Error(w, "Invalid id", http.StatusBadRequest)
		responses.ErrorResponse(w, http.StatusBadRequest, responses.GeneralError(fmt.Errorf("empty body")))
		return
	}
	var updateData map[string]interface{}
	json.NewDecoder(r.Body).Decode(&updateData)

	collection := config.Client.Database("testdb").Collection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := map[string]interface{}{
		"$set": updateData,
	}

	result, err := collection.UpdateOne(ctx, bson.M{"_id": objId}, update)
	if err != nil {
		// http.Error(w, err.Error(), http.StatusInternalServerError)
		responses.ErrorResponse(w, http.StatusBadRequest, responses.GeneralError(fmt.Errorf("empty body")))
		return
	}

	// log.Println("result ", result)

	if result.MatchedCount == 0 {
		// http.Error(w, "user not found", http.StatusNotFound)
		responses.ErrorResponse(w, http.StatusBadRequest, responses.GeneralError(fmt.Errorf("empty body")))
		return
	}

	responses.SendJSONResponse(w, http.StatusOK, "Updated successfully", nil)

}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		responses.ErrorResponse(w, http.StatusBadRequest, responses.GeneralError(fmt.Errorf("empty body")))
		// http.Error(w, "id is required", http.StatusBadRequest)
		return
	}
	objId, err := primitive.ObjectIDFromHex(id)
	if err == nil {
		// http.Error(w, "Invalid id", http.StatusBadRequest)
		responses.ErrorResponse(w, http.StatusBadRequest, responses.GeneralError(fmt.Errorf("empty body")))
		return
	}

	collection := config.Client.Database("testdb").Collection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := collection.DeleteOne(ctx, bson.M{"_id": objId})
	if err != nil {
		// http.Error(w, err.Error(), http.StatusInternalServerError)
		responses.ErrorResponse(w, http.StatusBadRequest, responses.GeneralError(fmt.Errorf("empty body")))
		return
	}

	if result.DeletedCount == 0 {
		// http.Error(w, "user not found", http.StatusNotFound)
		responses.ErrorResponse(w, http.StatusBadRequest, responses.GeneralError(fmt.Errorf("empty body")))
		return
	}

	responses.SendJSONResponse(w, http.StatusOK, "deleted successfully", nil)

}
