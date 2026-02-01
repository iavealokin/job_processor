package tasks

import (
	"sync"

	"github.com/iavealokin/job_processor/internal/models"
)

type Registry struct {
	mu       sync.RWMutex
	TaskList map[int64]models.Task `json:"task_list"`
}

func NewRegistry() *Registry {
	tasksList := make(map[int64]models.Task)
	return &Registry{
		mu:       sync.RWMutex{},
		TaskList: tasksList,
	}
}

func (r *Registry) Register(task models.Task) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.TaskList[task.ID] = task
}

func (r *Registry) FindAll() map[int64]models.Task {
	r.mu.RLock()
	defer r.mu.RUnlock()
	copyOfTask := make(map[int64]models.Task, len(r.TaskList))
	for id, task := range r.TaskList {
		copyOfTask[id] = task
	}
	return copyOfTask
}

func (r *Registry) FindById(id int64) (models.Task, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	task, ok := r.TaskList[id]
	return task, ok
}

func (r *Registry) Update(task models.Task) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.TaskList[task.ID] = task
}

func (r *Registry) Delete(id int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.TaskList, id)
}
