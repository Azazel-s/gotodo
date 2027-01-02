package task

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

type Task struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Priority string `json:"priority"`
	Due      string `json:"due,omitempty"`
	Done     bool   `json:"done"`
}

func StorePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("determine home dir: %w", err)
	}
	return filepath.Join(home, ".gotodo", "task.json"), nil
}

func Load() ([]Task, error) {
	path, err := StorePath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Task{}, nil
		}
		return nil, fmt.Errorf("read task file: %w", err)
	}

	if len(data) == 0 {
		return []Task{}, nil
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("parse tasks file %s: %w", path, err)
	}
	return tasks, nil
}

func Save(tasks []Task) error {
	path, err := StorePath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create store dir: %w", err)
	}

	data, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return fmt.Errorf("marshal tasks: %w", err)
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("rename temp file: %w", err)
	}
	return nil
}

func NextID(tasks []Task) int {
	maxID := 0
	for _, t := range tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}
	return maxID + 1
}

func ValidPriority(p string) bool {
	switch p {
	case "low", "med", "high":
		return true
	}
	return false
}

func ValidDue(due string) bool {
	if due == "" {
		return true
	}
	_, err := time.Parse("2006-01-02", due)
	return err == nil
}

func Filter(tasks []Task, filter string) ([]Task, error) {
	switch filter {
	case "", "all":
		return tasks, nil
	case "done":
		return filterFunc(tasks, func(t Task) bool { return t.Done }), nil
	case "todo":
		return filterFunc(tasks, func(t Task) bool { return !t.Done }), nil
	case "high":
		return filterFunc(tasks, func(t Task) bool { return t.Priority == "high" }), nil
	case "med":
		return filterFunc(tasks, func(t Task) bool { return t.Priority == "med" }), nil
	case "low":
		return filterFunc(tasks, func(t Task) bool { return t.Priority == "low" }), nil
	case "overdue":
		return filterFunc(tasks, IsOverdue), nil
	default:
		return nil, fmt.Errorf("unknow filter %q: use all|done|todo|high|med|low|overdue", filter)
	}

}

func filterFunc(tasks []Task, keep func(Task) bool) []Task {
	out := make([]Task, 0, len(tasks))
	for _, t := range tasks {
		if keep(t) {
			out = append(out, t)
		}
	}
	return out
}

func SortByDue(tasks []Task) []Task {
	out := make([]Task, len(tasks))
	copy(out, tasks)
	slices.SortStableFunc(out, func(a, b Task) int {
		if a.Done != b.Done {
			if a.Done {
				return 1
			}
			return -1
		}
		if a.Due == b.Due {
			return 0
		}
		if a.Due == "" {
			return 1
		}
		if b.Due == "" {
			return -1
		}
		if a.Due < b.Due {
			return -1
		}
		return 1
	})
	return out
}

func IsOverdue(t Task) bool {
	if t.Done || t.Due == "" {
		return false
	}
	return t.Due < time.Now().Format("2006-01-02")
}
