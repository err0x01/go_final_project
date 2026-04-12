package api

import (
	"net/http"

	"github.com/err0x01/go_final_project/pkg/db"
)

type TaskResponse struct {
	Tasks []db.Task `json:"tasks"`
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")

	tasks, err := db.GetTask(50, search)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, TaskResponse{
		Tasks: tasks,
	})
}
