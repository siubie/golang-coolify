// Package http implements the generated ServerInterface with thin handlers.
package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/putraprima/golang-coolify/internal/domain"
	"github.com/putraprima/golang-coolify/internal/service"
	"github.com/putraprima/golang-coolify/internal/transport/http/gen"
)

// Server implements gen.ServerInterface with thin handlers that delegate to
// the service layer and translate domain results into HTTP responses.
type Server struct {
	tasks *service.TaskService
}

// NewServer builds an HTTP Server backed by the given task service.
func NewServer(tasks *service.TaskService) *Server {
	return &Server{tasks: tasks}
}

// compile-time assertion that Server satisfies the generated interface.
var _ gen.ServerInterface = (*Server)(nil)

const msgInternalError = "internal error"

// GetHealth implements gen.ServerInterface.
func (s *Server) GetHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ListTasks implements gen.ServerInterface.
func (s *Server) ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := s.tasks.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, msgInternalError)
		return
	}

	out := make([]gen.Task, 0, len(tasks))
	for _, t := range tasks {
		out = append(out, toAPI(t))
	}
	writeJSON(w, http.StatusOK, out)
}

// CreateTask implements gen.ServerInterface.
func (s *Server) CreateTask(w http.ResponseWriter, r *http.Request) {
	var body gen.NewTask
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	task, err := s.tasks.Create(r.Context(), body.Title)
	switch {
	case errors.Is(err, service.ErrEmptyTitle):
		writeError(w, http.StatusBadRequest, err.Error())
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, msgInternalError)
		return
	}
	writeJSON(w, http.StatusCreated, toAPI(task))
}

// GetTask implements gen.ServerInterface.
func (s *Server) GetTask(w http.ResponseWriter, r *http.Request, id openapi_types.UUID) {
	task, err := s.tasks.Get(r.Context(), id)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "task not found")
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, msgInternalError)
		return
	}
	writeJSON(w, http.StatusOK, toAPI(task))
}

func toAPI(t domain.Task) gen.Task {
	return gen.Task{
		Id:    t.ID,
		Title: t.Title,
		Done:  t.Done,
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("encode response", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
