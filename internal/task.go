package internal

import (
	"encoding/json"
	"errors"
	"os"
	"time"
)

type Task struct {
	ID     int
	Name   string
	Status bool
	Date   time.Time
}

const filename = "task.json"

func LoadTasks() ([]Task, error) {
	data, err := os.ReadFile(filename)
	if errors.Is(err, os.ErrNotExist) {
		task := []Task{}
		jsonFile, _ := json.MarshalIndent(task, "", " ")
		err := os.WriteFile("task.json", jsonFile, 0644)
		if err != nil {
			return nil, err
		}
		return task, nil
	}
	if err != nil {
		return nil, err
	}

	tasks := []Task{}
	err = json.Unmarshal(
		data,
		&tasks,
	)
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func SaveTasks(tasks []Task) error {
	data, _ := json.MarshalIndent(tasks, "", " ")
	err := os.WriteFile(filename, data, 0644)
	if err != nil {
		return err
	}
	return nil
}
