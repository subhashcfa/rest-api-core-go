package modals

import "go.mongodb.org/mongo-driver/bson/primitive"

type Orders struct {
	ID           primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	User_Id      primitive.ObjectID `json:"user_id,omitempty" bson:"user_id,omitempty"`
	Order_Name   string             `json:"order_name" bson:"order_name"`
	Company_Name string             `json:"company_name" bson:"company_name"`
	Quantity     int                `json:"quantity" bson:"quantity"`
}
