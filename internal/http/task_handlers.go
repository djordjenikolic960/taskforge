package httpx

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/djordjenikolic960/taskforge/internal/domain"
	"github.com/djordjenikolic960/taskforge/internal/service"
)

type TasksService interface {
	CreateTask(ctx context.Context, userID, title string) error
	ListTasks(ctx context.Context, userID string) ([]domain.Task, error)
}

type TaskHandlers struct {
	tasks TasksService
}

func NewTaskHandlers(tasks TasksService) *TaskHandlers {
	return &TaskHandlers{tasks: tasks}
}

type createTaskReq struct {
	Title string `json:"title"`
}

func (h *TaskHandlers) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	var req createTaskReq
	if err := ReadJSON(r, &req); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.tasks.CreateTask(ctx, userID, req.Title); err != nil {
		if errors.Is(err, service.ErrInvalidPayload) {
			WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
			return
		}
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	WriteJSON(w, http.StatusCreated, map[string]string{"status": "created"})
}

func (h *TaskHandlers) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	tasks, err := h.tasks.ListTasks(ctx, userID)
	if err != nil {
		WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{"tasks": tasks})
}
