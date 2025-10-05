package router

import (
	"net/http"

	"github.com/AL-Hourani/todo/internal/config"
	"github.com/AL-Hourani/todo/internal/handlers"
	"github.com/AL-Hourani/todo/internal/repository"
	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/mongo"
)

func NewRouter(client *mongo.Client , cfg config.Config) http.Handler {
	r := chi.NewRouter()

	col := client.Database(cfg.DBName).Collection("todos")
	todoRepo := repository.NewCollection(col)
	todoHandler := handlers.NewTodoHandler(todoRepo)

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("todo api is up"))
	})

	r.Route("/api/v1/todos", func(rr chi.Router) {
		rr.Post("/", todoHandler.CreateTodo)
		rr.Get("/", todoHandler.ListTodo)
		rr.Get("/{id}", todoHandler.GetTodo)
		rr.Put("/{id}", todoHandler.UpdateTodo)
		rr.Delete("/{id}", todoHandler.DeleteTodo)
	})

	return r

}