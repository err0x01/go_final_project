package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/err0x01/go_final_project/internal/task"
	"github.com/err0x01/go_final_project/pkg/db"
)

func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
	var t db.Task

	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "incorrect json"})
		return
	}

	if t.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "empty title"})
		return
	}

	now := time.Now().Truncate(24 * time.Hour)

	if t.Date == "" {
		t.Date = now.Format(DateFormat)
	}

	taskDate, err := time.Parse(DateFormat, t.Date)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "incorrect date format"})
		return
	}

	if taskDate.Before(now) {
		if t.Repeat == "" {
			t.Date = now.Format(DateFormat)
		} else {
			next, err := task.NextDate(now, t.Date, t.Repeat)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			t.Date = next
		}
	}

	id, err := db.AddTask(t)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"id": id})
}

func TaskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPost:
		AddTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method is not supported"})
	}
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "not specified id"})
		return
	}

	t, err := db.GetTsk(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "task not found"})
		return
	}

	writeJSON(w, http.StatusOK, t)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var t db.Task

	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "incorect json"})
		return
	}

	if t.ID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "not specified id"})
		return
	}

	if t.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "empty title"})
		return
	}

	now := time.Now().Truncate(24 * time.Hour)
	if t.Date == "" {
		t.Date = now.Format(DateFormat)
	}

	taskDate, err := time.Parse(DateFormat, t.Date)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "incorrect date format"})
		return
	}

	if taskDate.Before(now) {
		if t.Repeat == "" {
			t.Date = now.Format(DateFormat)
		} else {
			next, err := task.NextDate(now, t.Date, t.Repeat)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			t.Date = next
		}
	}

	err = db.UpdateTask(t)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "not specified id"})
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{})
}
