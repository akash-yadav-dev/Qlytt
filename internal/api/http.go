package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"

	"github.com/qlytt/qlytt/internal/auth"
	"github.com/qlytt/qlytt/internal/config"
	"github.com/qlytt/qlytt/internal/domain"
	"github.com/qlytt/qlytt/internal/metrics"
	"github.com/qlytt/qlytt/internal/queue"
	"github.com/qlytt/qlytt/internal/worker"
)

type Handler struct {
	queue      *queue.Service
	workers    *worker.Hub
	metrics    *metrics.Metrics
	maxPayload int64
	auth       auth.Middleware
	admin      *auth.AdminService
	config     config.Config
}

func New(q *queue.Service, workers *worker.Hub, m *metrics.Metrics, maxPayload int64, token string, admin *auth.AdminService, cfg config.Config) http.Handler {
	h := &Handler{queue: q, workers: workers, metrics: m, maxPayload: maxPayload, auth: auth.New(token, admin), admin: admin, config: cfg}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.health)
	mux.HandleFunc("GET /readyz", h.ready)
	mux.Handle("GET /metrics", m)
	if admin != nil {
		mux.HandleFunc("POST /v1/auth/setup", h.setupOwner)
		mux.HandleFunc("POST /v1/auth/login", h.login)
		mux.HandleFunc("GET /v1/auth/session", h.session)
		mux.HandleFunc("POST /v1/auth/logout", h.logout)
	}
	mux.Handle("POST /v1/jobs", h.auth.Wrap(http.HandlerFunc(h.createJob)))
	mux.Handle("GET /v1/jobs", h.auth.Wrap(http.HandlerFunc(h.listJobs)))
	mux.Handle("GET /v1/jobs/{id}", h.auth.Wrap(http.HandlerFunc(h.getJob)))
	mux.Handle("POST /v1/jobs/{id}/cancel", h.auth.Wrap(http.HandlerFunc(h.cancelJob)))
	mux.Handle("POST /v1/jobs/{id}/retry", h.auth.Wrap(http.HandlerFunc(h.retryJob)))
	mux.Handle("GET /v1/system/info", h.auth.Wrap(http.HandlerFunc(h.systemInfo)))
	mux.Handle("/v1/workers", h.auth.Wrap(http.HandlerFunc(h.workerEndpoint)))
	return requestLogHeaders(mux)
}

type setupOwnerRequest struct {
	SetupToken  string `json:"setupToken"`
	DisplayName string `json:"displayName"`
	Username    string `json:"username"`
	Password    string `json:"password"`
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *Handler) setupOwner(w http.ResponseWriter, r *http.Request) {
	var request setupOwnerRequest
	if err := decodeJSON(http.MaxBytesReader(w, r.Body, 16*1024), &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	tokens, err := h.admin.Setup(r.Context(), request.SetupToken, request.DisplayName, request.Username, request.Password)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, auth.ErrSetupUnavailable) {
			status = http.StatusConflict
		}
		writeError(w, status, "setup_failed", err.Error())
		return
	}
	h.admin.SetCookies(w, tokens)
	writeJSON(w, http.StatusCreated, auth.SessionResponse(tokens))
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var request loginRequest
	if err := decodeJSON(http.MaxBytesReader(w, r.Body, 8*1024), &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	tokens, err := h.admin.Login(r.Context(), auth.ParseForwardedRemoteAddr(r), request.Username, request.Password)
	if err != nil {
		status := http.StatusInternalServerError
		message := "login failed"
		if errors.Is(err, auth.ErrRateLimited) {
			status, message = http.StatusTooManyRequests, err.Error()
		}
		if errors.Is(err, auth.ErrInvalidCredentials) {
			status, message = http.StatusUnauthorized, err.Error()
		}
		writeError(w, status, "login_failed", message)
		return
	}
	h.admin.SetCookies(w, tokens)
	writeJSON(w, http.StatusOK, auth.SessionResponse(tokens))
}

func (h *Handler) session(w http.ResponseWriter, r *http.Request) {
	session, err := h.admin.Authenticate(r.Context(), r)
	if err != nil {
		writeJSON(w, http.StatusOK, auth.UnauthenticatedResponse(h.admin.SetupRequired(r.Context())))
		return
	}
	writeJSON(w, http.StatusOK, auth.ExistingSessionResponse(session))
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	session, err := h.admin.Authenticate(r.Context(), r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
		return
	}
	if !h.admin.ValidateCSRF(r, session) {
		writeError(w, http.StatusForbidden, "invalid_csrf", "invalid csrf token")
		return
	}
	h.admin.Logout(r.Context(), r)
	h.admin.ClearCookies(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listWorkers(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.workers.Snapshots())
}

func (h *Handler) workerEndpoint(w http.ResponseWriter, r *http.Request) {
	if websocket.IsWebSocketUpgrade(r) {
		h.workers.ServeHTTP(w, r)
		return
	}
	if r.Method == http.MethodGet {
		h.listWorkers(w, r)
		return
	}
	w.Header().Set("Allow", http.MethodGet)
	writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "worker endpoint requires a WebSocket upgrade or GET")
}

func (h *Handler) systemInfo(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"database": "SQLite", "uiEnabled": h.config.UIEnabled, "publicUrl": h.config.PublicURL, "leaseDuration": h.config.LeaseDuration.String()})
}

type createJobRequest struct {
	Queue          string          `json:"queue"`
	Name           string          `json:"name"`
	Payload        json.RawMessage `json:"payload"`
	Priority       *int            `json:"priority"`
	Retries        *int            `json:"retries"`
	Delay          string          `json:"delay"`
	RunAt          *time.Time      `json:"runAt"`
	Timeout        string          `json:"timeout"`
	IdempotencyKey string          `json:"idempotencyKey"`
}

type jobResponse struct {
	domain.Job
	DisplayState string `json:"displayState"`
}

func (h *Handler) createJob(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxPayload+64*1024)
	var request createJobRequest
	if err := decodeJSON(r.Body, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if request.Name == "" || len(request.Payload) == 0 || !json.Valid(request.Payload) {
		writeError(w, http.StatusBadRequest, "invalid_request", "name and a valid JSON payload are required")
		return
	}
	if int64(len(request.Payload)) > h.maxPayload {
		writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "payload exceeds configured limit")
		return
	}
	priority := 50
	if request.Priority != nil {
		priority = *request.Priority
	}
	retries := 3
	if request.Retries != nil {
		retries = *request.Retries
	}
	if priority < 0 || priority > 100 || retries < 0 {
		writeError(w, http.StatusBadRequest, "invalid_request", "priority must be 0-100 and retries cannot be negative")
		return
	}
	runAt := time.Now().UTC()
	if request.RunAt != nil {
		runAt = request.RunAt.UTC()
	}
	if request.Delay != "" {
		delay, err := time.ParseDuration(request.Delay)
		if err != nil || delay < 0 {
			writeError(w, http.StatusBadRequest, "invalid_delay", "delay must be a positive Go duration such as 1h or 30s")
			return
		}
		runAt = time.Now().UTC().Add(delay)
	}
	timeout := 15 * time.Minute
	if request.Timeout != "" {
		parsed, err := time.ParseDuration(request.Timeout)
		if err != nil || parsed <= 0 {
			writeError(w, http.StatusBadRequest, "invalid_timeout", "timeout must be a positive Go duration")
			return
		}
		timeout = parsed
	}
	job, duplicate, err := h.queue.Create(r.Context(), domain.CreateJob{
		Queue: request.Queue, Name: request.Name, Payload: request.Payload,
		Priority: priority, MaxRetries: retries, RunAt: runAt, Timeout: timeout,
		IdempotencyKey: request.IdempotencyKey,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "create_failed", err.Error())
		return
	}
	if !duplicate {
		h.metrics.JobCreated()
	}
	h.workers.Notify()
	status := http.StatusCreated
	if duplicate {
		status = http.StatusOK
	}
	writeJSON(w, status, jobView(job))
}

func (h *Handler) listJobs(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	jobs, err := h.queue.List(r.Context(), domain.ListJobsFilter{
		Queue: r.URL.Query().Get("queue"), State: domain.JobState(r.URL.Query().Get("state")),
		Limit: limit, Offset: offset,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list_failed", err.Error())
		return
	}
	response := make([]jobResponse, 0, len(jobs))
	for _, job := range jobs {
		response = append(response, jobView(job))
	}
	writeJSON(w, http.StatusOK, map[string]any{"jobs": response})
}

func (h *Handler) getJob(w http.ResponseWriter, r *http.Request) {
	job, err := h.queue.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		handleDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, jobView(job))
}

func (h *Handler) cancelJob(w http.ResponseWriter, r *http.Request) {
	job, err := h.queue.Cancel(r.Context(), r.PathValue("id"))
	if err != nil {
		handleDomainError(w, err)
		return
	}
	if job.State == domain.StateRunning && job.CancellationRequested {
		h.workers.Cancel(job)
	}
	writeJSON(w, http.StatusOK, jobView(job))
}

func (h *Handler) retryJob(w http.ResponseWriter, r *http.Request) {
	job, err := h.queue.Retry(r.Context(), r.PathValue("id"))
	if err != nil {
		handleDomainError(w, err)
		return
	}
	h.workers.Notify()
	writeJSON(w, http.StatusOK, jobView(job))
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r, 2*time.Second)
	defer cancel()
	if err := h.queue.Ping(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "not_ready", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func jobView(job domain.Job) jobResponse {
	job.LeaseToken = ""
	return jobResponse{Job: job, DisplayState: job.DerivedState()}
}

func handleDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "job not found")
	case errors.Is(err, domain.ErrConflict):
		writeError(w, http.StatusConflict, "state_conflict", "operation is not valid for the current job state")
	default:
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
	}
}

func decodeJSON(reader io.Reader, target any) error {
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if decoder.Decode(&struct{}{}) != io.EOF {
		return errors.New("request must contain one JSON object")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func requestLogHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		if strings.HasPrefix(r.URL.Path, "/v1/") {
			w.Header().Set("Vary", "Authorization")
		}
		next.ServeHTTP(w, r)
	})
}

func contextWithTimeout(r *http.Request, timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), timeout)
}
