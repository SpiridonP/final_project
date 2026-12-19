package api

import (
	"net/http"

	"final_project/pkg/db"
)

// TasksResp — ответ на GET /api/tasks
type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(50) // максимум 50 записей
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, TasksResp{Tasks: tasks})
}
