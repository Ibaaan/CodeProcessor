package server

import (
	"codeproccessor/domain"
	"codeproccessor/service"
	"codeproccessor/session"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type Handlers struct {
	taskService *service.TaskService
	userService *service.UserService
	sessions    *session.Manager
}

func NewHandlers(
	taskService *service.TaskService,
	userService *service.UserService,
	sessions *session.Manager,
) *Handlers {
	return &Handlers{
		taskService: taskService,
		userService: userService,
		sessions:    sessions}
}

func (h *Handlers) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /task", h.requireToken(h.taskCreation))
	mux.HandleFunc("GET /status/{task_id}", h.requireToken(h.taskStatus))
	mux.HandleFunc("GET /result/{task_id}", h.requireToken(h.taskResult))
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

	sess, ok := r.Context().Value(domain.SessionKey).(*domain.Session)
	if !ok || sess == nil {
		writeInternalError(w, "could not retrieve session", err)
		return
	}

	user, ok := sess.Get(domain.UserKey).(*domain.User)
	if !ok || user == nil {
		writeInternalError(w, "could not retrieve authenticated user", err)
		return
	}

	id, err := h.taskService.CreateTask(r.Context(), cr, user)
	if err != nil {
		writeInternalError(w, "could not create task", err)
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
		writeInternalError(w, "could not retrieve task status", err)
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
		writeInternalError(w, "could not retrieve task result", err)
		return
	}
	writeJSON(w, 200, resultResponse{
		Status: string(task.Status),
		Result: task.Result.Data,
	})
}

type tokenResponse struct {
	Token string `json:"token"`
}

func (h *Handlers) login(w http.ResponseWriter, r *http.Request) {
	var authR domain.AuthRequest
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&authR)

	if err != nil || authR.Name == "" || authR.Password == "" {
		slog.Error("invalid request", "err", err)
		writeJSON(w, 400, "body should contain `username` and `password`")
		return
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		slog.Error("extra data after request object", "err", err)
		writeJSON(w, 400, "body must contain exactly one JSON object")
		return
	}

	user, err := h.userService.Login(authR)
	if errors.Is(err, domain.ErrNotFound) ||
		errors.Is(err, domain.ErrInvalidPassword) {
		slog.Error("invalid username or password", "username", authR.Name)
		writeJSON(w, 401, "invalid username or password")
		return
	} else if err != nil {
		writeInternalError(w, "could not log in", err)
		return
	}

	sess, err := h.sessions.SessionCreate()
	if err != nil {
		writeInternalError(w, "could not create session", err)
		return
	}
	sess.Set(domain.UserKey, user)
	writeJSON(w, 200, tokenResponse{Token: sess.SessionID()})
}

func (h *Handlers) register(w http.ResponseWriter, r *http.Request) {
	var authR domain.AuthRequest
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&authR)

	if err != nil || authR.Name == "" || authR.Password == "" {
		slog.Error("invalid request", "err", err)
		writeJSON(w, 400, "body should contain `username` and `password`")
		return
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		slog.Error("extra data after request object", "err", err)
		writeJSON(w, 400, "body must contain exactly one JSON object")
		return
	}

	user, err := h.userService.Register(authR)
	if errors.Is(err, domain.ErrAlreadyRegistered) {
		slog.Info("This username alredy taken", "name", authR.Name)
		writeJSON(w, 409, "that username is already taken")
		return
	} else if err != nil {
		writeInternalError(w, "could not register user", err)
		return
	}

	sess, err := h.sessions.SessionCreate()
	if err != nil {
		writeInternalError(w, "could not create session", err)
		return
	}
	sess.Set(domain.UserKey, user)
	writeJSON(w, 201, tokenResponse{Token: sess.SessionID()})
}

func (h *Handlers) requireToken(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeJSON(w, 401, "header should contain `Authorization: Bearer {token}`")
			return
		}

		sess, err := h.sessions.SessionGet(parts[1])
		if errors.Is(err, domain.ErrNotFound) {
			writeJSON(w, 401, "not valid session")
			return
		} else if err != nil {
			writeInternalError(w, "could not get session", err)
			return
		}

		ctx := context.WithValue(r.Context(), domain.SessionKey, sess)
		next(w, r.WithContext(ctx))
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encoding response", "error", err)
	}
}

func writeInternalError(w http.ResponseWriter, message string, err error) {
	slog.Error("INTERNAL ERROR", "msg", message, "err", err)
	writeJSON(w, 500, message)
}
