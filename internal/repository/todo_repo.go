package repository

import (
	"context"
	"time"

	"github.com/AL-Hourani/todo/internal/modules"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type TodoRepo struct {
	Col *mongo.Collection
}


func NewCollection(col *mongo.Collection) *TodoRepo {
	return &TodoRepo{Col: col}
}


func (r *TodoRepo) CreateTodo(ctx context.Context , t *modules.Todo)(*modules.Todo , error) {
	t.ID = primitive.NewObjectID()
	t.CreateAt = time.Now().Unix()

	_ , err := r.Col.InsertOne(ctx , t)
	if err != nil {
		return nil , err
	}

	return t , nil
}


func (r *TodoRepo) GetAllTodo(ctx context.Context)([]modules.Todo , error) {
	cursor , err := r.Col.Find(ctx , bson.M{})
	if err != nil {
		return nil , err
	}

	defer cursor.Close(ctx)

	var res []modules.Todo
	if err := cursor.All(ctx , &res); err != nil {
		return nil ,err
	}

	return res , nil

}

func (r *TodoRepo) GetTodoByID(ctx context.Context , id string) (*modules.Todo , error) {
	oid , err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return  nil , err
	}

	var t modules.Todo

	if err := r.Col.FindOne(ctx , bson.M{"_id":oid}).Decode(&t); err != nil {
		return nil , err
	}

	return  &t , nil
}


func (r *TodoRepo)  UpdateTods(ctx context.Context , id string , update bson.M)(*modules.Todo , error){
	oid , err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return  nil , err
	}

	after := r.Col.FindOneAndUpdate(ctx , bson.M{"_id":oid} , update , optionsAfter())
   
	var t modules.Todo

	if err := after.Decode(&t); err != nil {
		return  nil ,err
	}

	return  &t , nil
}



func optionsAfter() *options.FindOneAndUpdateOptions {
	opt := options.FindOneAndUpdate()
	opt.SetReturnDocument(options.After)
	return  opt
}




func (r *TodoRepo) DeleteTodo(ctx context.Context , id string) error {
	oid , err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return  err
	}
    _ ,  err = r.Col.DeleteOne(ctx , bson.M{"_id":oid})
    
	return  err
}