package modals

import "go.mongodb.org/mongo-driver/bson/primitive"

type Test struct {
	ID    primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Name  string             `json:"name" bson:"name"`
	Email string             `json:"email" bson:"email"`
	Age   int                `json:"age" bson:"age"`
	Image string             `json:"image" bson:"image"`
}
