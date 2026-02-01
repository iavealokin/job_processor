package worker

import (
	_ "context"
	"fmt"

	"github.com/iavealokin/job_processor/internal/models"
	"github.com/iavealokin/job_processor/internal/tasks"
)

type Pool struct {
	workers      int
	taskRegistry *tasks.Registry
	Jobs         chan models.Job
}

type PoolParams struct {
	Workers      int
	TaskRegistry *tasks.Registry
}

func NewPool(pp PoolParams) *Pool {
	return &Pool{
		workers:      pp.Workers,
		taskRegistry: pp.TaskRegistry,
		Jobs:         make(chan models.Job, 100),
	}
}

func (p *Pool) Start() {
	for i := 0; i < p.workers; i++ {
		go p.worker(i)
	}
}

func (p *Pool) worker(id int) {
	for job := range p.Jobs {
		task := job.Task
		fmt.Printf("Worker %d processing task %d\n", id, task.ID)
		p.processTask(task, job.Action)
	}
}

func (p *Pool) processTask(task models.Task, action models.ActionType) {
	var res string
	switch action {
	case models.Create:
		p.taskRegistry.Register(task)
		res = "created"
	case models.Update:
		p.taskRegistry.Update(task)
		res = "updated"
	case models.Delete:
		p.taskRegistry.Delete(task.ID)
		res = "deleted"
	default:
		res = "unknown"
	}
	fmt.Printf("Task %d %s!\n", task.ID, res)
}
