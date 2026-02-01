package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/iavealokin/job_processor/internal/api"
	"github.com/iavealokin/job_processor/internal/db"
	"github.com/iavealokin/job_processor/internal/logger"
	"github.com/iavealokin/job_processor/internal/models"
	"github.com/iavealokin/job_processor/internal/tasks"
	"github.com/iavealokin/job_processor/internal/worker"
)

var lastTaskID int64

type Server struct {
	dictionary   *db.DB
	taskRegistry *tasks.Registry
	logger       logger.Logger
	mu           sync.RWMutex
	pool         *worker.Pool
	port         string
}

type Params struct {
	Db            *db.DB
	Logger        logger.Logger
	WorkerPool    *worker.Pool
	Port          string
	TasksRegistry *tasks.Registry
}

func New(pp Params) (*Server, error) {
	if pp.Db == nil {
		return nil, errors.New("database must not be nil")
	}

	return &Server{
		dictionary:   pp.Db,
		logger:       pp.Logger,
		pool:         pp.WorkerPool,
		port:         pp.Port,
		taskRegistry: pp.TasksRegistry,
	}, nil
}

func (s *Server) CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Payload string `json:"payload"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
		return
	}

	task := models.Task{
		ID:        nextTaskID(),
		Payload:   req.Payload,
		Status:    models.Pending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	s.pool.Jobs <- models.Job{Action: models.Create, Task: task}

	api.WriteResponseJSON(w, http.StatusOK, task)
}

func (s *Server) GetTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}
	task, exists := s.taskRegistry.FindById(id)
	if !exists {
		http.Error(w, `{"error":"task not found"}`, http.StatusNotFound)
	}
	result := map[string]interface{}{
		"id":     task.ID,
		"status": task.Status,
	}
	api.WriteResponseJSON(w, http.StatusOK, result)
}

func (s *Server) GetTasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks := s.taskRegistry.FindAll()
	result := map[string]interface{}{}
	for _, task := range tasks {
		result["id"] = task.ID
		result["status"] = task.Status
	}
	api.WriteResponseJSON(w, http.StatusOK, result)
}

func (s *Server) DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	s.pool.Jobs <- models.Job{Action: models.Delete, Task: models.Task{ID: id}}
	result := map[string]interface{}{
		"taskID": id,
		"status": "deleted",
	}
	api.WriteResponseJSON(w, http.StatusOK, result)
}

func (s *Server) UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}

	var req models.Task
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
		return
	}

	req.ID = id
	req.UpdatedAt = time.Now()

	s.pool.Jobs <- models.Job{
		Task:   req,
		Action: models.Update,
	}

	api.WriteResponseJSON(w, http.StatusOK, req)
}

func nextTaskID() int64 {
	return atomic.AddInt64(&lastTaskID, 1)
}
