package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/AL-Hourani/todo/internal/modules"
	"github.com/AL-Hourani/todo/internal/repository"
	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/bson"
)

type TodoHandler struct {
	Repo *repository.TodoRepo
}

func NewTodoHandler(r *repository.TodoRepo) *TodoHandler {
	return &TodoHandler{Repo: r}
}


func (h *TodoHandler)  CreateTodo(w http.ResponseWriter , r *http.Request) {
	var input modules.Todo

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w , "invalid payload",http.StatusBadRequest)
		return
	}

	ctx , cancel := context.WithTimeout(context.Background() , 5 * time.Second)
	defer cancel()

	created , err := h.Repo.CreateTodo(ctx , &input)
	if err != nil {
		http.Error(w , "created error", http.StatusInternalServerError)
		return
	}

	writeJSON(w , http.StatusCreated , created)
}


func (h *TodoHandler)  ListTodo(w http.ResponseWriter , r *http.Request) {
	ctx , cancel := context.WithTimeout(context.Background() , 5 * time.Second)
	defer cancel()

	list_of_todos  , err := h.Repo.GetAllTodo(ctx)
	if err != nil {
		http.Error(w , "fetch error" , http.StatusInternalServerError)
		return
	}

	writeJSON(w , http.StatusOK , list_of_todos)
}


func (h *TodoHandler) GetTodo(w http.ResponseWriter , r *http.Request) {
	id := chi.URLParam(r, "id")
	ctx , cancel := context.WithTimeout(context.Background() , 5 * time.Second)
	defer cancel()

	todo ,err := h.Repo.GetTodoByID(ctx , id)
	if err != nil {
		http.Error(w , "not found" , http.StatusNotFound)
		return
	}

	writeJSON(w , http.StatusOK,todo)

}


func (h *TodoHandler) UpdateTodo(w http.ResponseWriter , r *http.Request) {
	id := chi.URLParam(r , "id")
	var input map[string]interface{}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}

	delete(input, "id")
	delete(input, "_id")
	delete(input, "created_at")

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	updated, err := h.Repo.UpdateTods(ctx, id, bson.M(input))
	if err != nil {
		http.Error(w, "update error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, updated)

}


func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := h.Repo.DeleteTodo(ctx, id); err != nil {
		http.Error(w, "delete error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}














func writeJSON(w http.ResponseWriter , status int , ReturnValue interface{}) {
	w.Header().Set("content-Type","application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ReturnValue)
}