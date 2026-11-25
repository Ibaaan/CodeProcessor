package server

import (
	"codeproccessor/domain"
	"codeproccessor/service"
	"codeproccessor/session"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
)

type Handlers struct {
	taskService *service.Task
	sessions    *session.Manager
}

func NewHandlers(taskService *service.Task, sessions *session.Manager) *Handlers {
	return &Handlers{taskService: taskService, sessions: sessions}
}

func (h *Handlers) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /task", h.taskCreation)
	mux.HandleFunc("GET /status/{task_id}", h.taskStatus)
	mux.HandleFunc("GET /result/{task_id}", h.taskResult)
	mux.HandleFunc("POST /login", h.login)
	mux.HandleFunc("POST /register", h.register)
}

type taskResponse struct {
	TaskId string `json:"task_id"`
}

// @Summary Create a task
// @Description Requires non-empty code and translator. Returns a 36-character UUIDv7.
// @Tags tasks
// @ID createTask
// @Accept json
// @Produce json
// @Param task body domain.CodeRequest true "Code and translator (both required)"
// @Success 201 {object} taskResponse "Task ID (UUIDv7)"
// @Failure 400 {string} string "Invalid body or task creation failed"
// @Failure 500 {string} string "Internal error (empty JSON string)"
// @Router /task [post]
func (h *Handlers) taskCreation(w http.ResponseWriter, r *http.Request) {
	var cr domain.CodeRequest
	d := json.NewDecoder(r.Body)
	err := d.Decode(&cr)

	if err != nil || cr.Code == "" || cr.Trans == "" {
		slog.Error("invalid request", "err", err)
		writeJSON(w, 400, "body should contain `translator` and `code`")
		return
	}

	if err := d.Decode(new(any)); err != io.EOF {
		slog.Error("extra data after request object", "err", err)
		writeJSON(w, 400, "body must contain exactly one JSON object")
		return
	}

	id, err := h.taskService.CreateTask(r.Context(), cr)
	if err != nil {
		slog.Error("INTERNAL ERROR", "err", err)
		writeJSON(w, 500, "")
		return
	}
	writeJSON(w, 201, taskResponse{TaskId: id.String()})
}

type statusResponse struct {
	Status string `json:"status"`
}

// @Summary Get task status
// @Tags tasks
// @ID getTaskStatus
// @Produce json
// @Param task_id path string true "Task UUID" Format(uuid)
// @Success 200 {object} statusResponse "in_progress or ready"
// @Failure 400 {string} string "wrong id"
// @Failure 404 {string} string "couldn't find task"
// @Failure 500 {string} string "Internal error (empty JSON string)"
// @Router /status/{task_id} [get]
func (h *Handlers) taskStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("task_id"))
	if err != nil {
		writeJSON(w, 400, "wrong id")
		return
	}
	task, err := h.taskService.FindTask(r.Context(), id)
	if errors.Is(err, domain.ErrNotFound) {
		writeJSON(w, 404, "couldn't find task")
		return
	} else if err != nil {
		slog.Error("INTERNAL ERROR", "err", err)
		writeJSON(w, 500, "")
		return
	}
	writeJSON(w, 200, statusResponse{Status: string(task.Status)})
}

type resultResponse struct {
	Status string `json:"status"`
	Result string `json:"result"`
}

// @Summary Get task result
// @Description Returns 200 while processing; result is empty until ready.
// @Tags tasks
// @ID getTaskResult
// @Produce json
// @Param task_id path string true "Task UUID" Format(uuid)
// @Success 200 {object} resultResponse "Status and result"
// @Failure 400 {string} string "wrong id"
// @Failure 404 {string} string "couldn't find task"
// @Failure 500 {string} string "Internal error (empty JSON string)"
// @Router /result/{task_id} [get]
func (h *Handlers) taskResult(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("task_id"))
	if err != nil {
		writeJSON(w, 400, "wrong id")
		return
	}
	task, err := h.taskService.FindTask(r.Context(), id)
	if errors.Is(err, domain.ErrNotFound) {
		writeJSON(w, 404, "couldn't find task")
		return
	} else if err != nil {
		slog.Error("INTERNAL ERROR", "err", err)
		writeJSON(w, 500, "")
		return
	}
	writeJSON(w, 200, resultResponse{
		Status: string(task.Status),
		Result: task.Result.Data,
	})
}

func (h *Handlers) login(w http.ResponseWriter, r *http.Request) {
	var u domain.AuthRequest
	d := json.NewDecoder(r.Body)
	err := d.Decode(&u)

	if err != nil || u.Name == "" || u.Password == "" {
		slog.Error("invalid request", "err", err)
		writeJSON(w, 400, "body should contain `username` and `password`")
		return
	}

	if err := d.Decode(new(any)); err != io.EOF {
		slog.Error("extra data after request object", "err", err)
		writeJSON(w, 400, "body must contain exactly one JSON object")
		return
	}

	h.
}

func (h *Handlers) register(w http.ResponseWriter, r *http.Request) {
	panic("unimplemented")
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encoding response", "error", err)
	}
}
