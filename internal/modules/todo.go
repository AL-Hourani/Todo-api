package modules

import "go.mongodb.org/mongo-driver/bson/primitive"

type Todo struct {
	ID 			primitive.ObjectID  `json:"id,omitempty" bson:"_id,omitempty"`
	Title       string 				`json:"title" bson:"title"`
	Completed   bool 				`json:"completed" bson:"completed"`
	CreateAt    int64               `json:"create_t" bson:"create_at"`
}