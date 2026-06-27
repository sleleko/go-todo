package storage

import (
	"sort"
	"sync"
	"time"

	"tasks-api/internal/models"
)

type MemoryStorage struct {
	mu     sync.RWMutex
	nextID int
	tasks  map[int]models.Task
}

func NewMemory() Storage {
	return &MemoryStorage{
		nextID: 1,
		tasks:  make(map[int]models.Task),
	}
}

func (s *MemoryStorage) List() []models.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]models.Task, 0, len(s.tasks))

	for _, task := range s.tasks {
		result = append(result, task)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result
}

func (s *MemoryStorage) Create(task models.Task) (models.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task.ID = s.nextID
	s.nextID++

	if task.CreatedAt == "" {
		task.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}

	s.tasks[task.ID] = task

	return task, nil
}

func (s *MemoryStorage) Get(id int) (models.Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[id]

	return task, ok
}

func (s *MemoryStorage) Update(id int, task models.Task) (models.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	oldTask, ok := s.tasks[id]
	if !ok {
		return models.Task{}, ErrNotFound
	}

	task.ID = id

	if task.CreatedAt == "" {
		task.CreatedAt = oldTask.CreatedAt
	}

	s.tasks[id] = task

	return task, nil
}

func (s *MemoryStorage) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return ErrNotFound
	}

	delete(s.tasks, id)

	return nil
}
