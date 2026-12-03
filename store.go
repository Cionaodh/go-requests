package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

type Request struct {
	ID          int    `json:"id"`
	Author      string `json:"author"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Priority    string `json:"priority"`
}

type storeData struct {
	NextID   int       `json:"next_id"`
	Requests []Request `json:"requests"`
}

type store struct {
	mu   sync.Mutex
	path string
	data storeData
}

var errNotFound = errors.New("заявка не найдена")

func openStore(path string) (*store, error) {
	s := &store{path: path, data: storeData{NextID: 1, Requests: []Request{}}}
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("чтение файла заявок: %w", err)
	}

	var data storeData
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("разбор файла заявок: %w", err)
	}
	usedIDs := make(map[int]bool)
	for _, request := range data.Requests {
		if request.ID < 1 || request.ID >= data.NextID || usedIDs[request.ID] {
			return nil, errors.New("некорректные идентификаторы в файле заявок")
		}
		usedIDs[request.ID] = true
	}
	if data.NextID < 1 {
		return nil, errors.New("некорректный счётчик в файле заявок")
	}
	s.data = data
	return s, nil
}

func (s *store) list() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.data.Requests)
}

func (s *store) get(id int) (Request, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, request := range s.data.Requests {
		if request.ID == id {
			return request, true
		}
	}
	return Request{}, false
}

func (s *store) create(request Request) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	next := s.data
	request.ID = next.NextID
	next.NextID++
	next.Requests = append(slices.Clone(next.Requests), request)
	if err := s.save(next); err != nil {
		return 0, err
	}
	return request.ID, nil
}

func (s *store) update(request Request) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, current := range s.data.Requests {
		if current.ID == request.ID {
			next := s.data
			next.Requests = slices.Clone(next.Requests)
			next.Requests[i] = request
			return s.save(next)
		}
	}
	return errNotFound
}

func (s *store) remove(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, request := range s.data.Requests {
		if request.ID == id {
			next := s.data
			next.Requests = slices.Delete(slices.Clone(next.Requests), i, i+1)
			return s.save(next)
		}
	}
	return errNotFound
}

// save вызывается под блокировкой. Состояние в памяти меняется после записи.
func (s *store) save(next storeData) error {
	raw, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "requests-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(raw); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), s.path); err != nil {
		return err
	}
	s.data = next
	return nil
}
