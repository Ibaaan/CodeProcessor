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

// @Summary Create a code processing task
// @Description Creates a task for the authenticated user. The task starts with status in_progress and can be checked using its task ID.
// @Tags tasks
// @ID createTask
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body domain.CodeRequest true "Task input"
// @Success 201 {object} taskResponse "Task created"
// @Failure 400 {string} string "Invalid JSON or missing translator/code"
// @Failure 401 {string} string "Missing or invalid bearer token"
// @Failure 500 {string} string "Could not create task"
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

	userId, shouldReturn := extractUserId(r.Context(), w)
	if shouldReturn {
		return
	}

	id, err := h.taskService.CreateTask(r.Context(), cr, userId)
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
// @Description Returns the current status of a task owned by the authenticated user.
// @Tags tasks
// @ID getTaskStatus
// @Produce json
// @Security BearerAuth
// @Param task_id path string true "Task UUID" Format(uuid)
// @Success 200 {object} statusResponse "Current task status: in_progress or ready"
// @Failure 400 {string} string "Malformed task ID"
// @Failure 401 {string} string "Missing or invalid bearer token"
// @Failure 404 {string} string "Task not found"
// @Failure 500 {string} string "Could not retrieve task status"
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

	userId, shouldReturn := extractUserId(r.Context(), w)
	if shouldReturn {
		return
	}

	if userId != task.UserId {
		writeJSON(w, 404, "couldn't find task")
		return
	}

	writeJSON(w, 200, statusResponse{Status: string(task.Status)})
}

type resultResponse struct {
	Status string `json:"status"`
	Result string `json:"result"`
}

// @Summary Get task result
// @Description Returns the current status and result for a task owned by the authenticated user. The result is empty while processing.
// @Tags tasks
// @ID getTaskResult
// @Produce json
// @Security BearerAuth
// @Param task_id path string true "Task UUID" Format(uuid)
// @Success 200 {object} resultResponse "Current task status and result"
// @Failure 400 {string} string "Malformed task ID"
// @Failure 401 {string} string "Missing or invalid bearer token"
// @Failure 404 {string} string "Task not found"
// @Failure 500 {string} string "Could not retrieve task result"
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

	userId, shouldReturn := extractUserId(r.Context(), w)
	if shouldReturn {
		return
	}

	if userId != task.UserId {
		writeJSON(w, 404, "couldn't find task")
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

// @Summary Log in
// @Description Authenticates an existing user and creates a session token.
// @Tags authentication
// @ID login
// @Accept json
// @Produce json
// @Param credentials body domain.AuthRequest true "User credentials"
// @Success 200 {object} tokenResponse "Login successful"
// @Failure 400 {string} string "Invalid JSON or missing username/password"
// @Failure 401 {string} string "Invalid username or password"
// @Failure 500 {string} string "Could not log in or create session"
// @Router /login [post]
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
	sess.Set(domain.UserIdKey, user.Id)
	writeJSON(w, 200, tokenResponse{Token: sess.SessionID()})
}

// @Summary Register a user
// @Description Creates a user account and starts a session.
// @Tags authentication
// @ID register
// @Accept json
// @Produce json
// @Param credentials body domain.AuthRequest true "New user credentials"
// @Success 201 {object} tokenResponse "User registered"
// @Failure 400 {string} string "Invalid JSON or missing username/password"
// @Failure 409 {string} string "Username is already registered"
// @Failure 500 {string} string "Could not register user or create session"
// @Router /register [post]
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
	sess.Set(domain.UserIdKey, user.Id)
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
