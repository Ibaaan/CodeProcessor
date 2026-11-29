package ram

import (
	"codeproccessor/domain"
	"context"
	"sync"

	"github.com/google/uuid"
)

type TaskRepo struct {
	rwm sync.RWMutex
	m   map[uuid.UUID]domain.Task
}

func NewTaskRepository() *TaskRepo {
	ma := make(map[uuid.UUID]domain.Task)
	return &TaskRepo{m: ma, rwm: sync.RWMutex{}}
}

func (r *TaskRepo) CreateTask(
	ctx context.Context,
	cr domain.CodeRequest,
	user *domain.User,
) (uuid.UUID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, err
	}

	r.rwm.Lock()
	defer r.rwm.Unlock()

	r.m[id] = domain.Task{
		Id:          id,
		User:        user,
		Status:      domain.InProgress,
		CodeRequest: cr,
	}

	return id, nil
}

func (r *TaskRepo) FindTask(ctx context.Context, id uuid.UUID) (domain.Task, error) {
	r.rwm.RLock()
	defer r.rwm.RUnlock()

	task, ok := r.m[id]
	if !ok {
		return task, domain.ErrNotFound
	}
	return task, nil
}

func (r *TaskRepo) UpdateTask(ctx context.Context, id uuid.UUID,
	status domain.TaskStatus, result domain.Result) (bool, error) {
	r.rwm.Lock()
	defer r.rwm.Unlock()

	task, ok := r.m[id]
	if !ok {
		return false, domain.ErrNotFound
	}

	task.Status = status
	task.Result = result
	r.m[id] = task

	return true, nil
}
