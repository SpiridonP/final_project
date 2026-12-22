package api

import (
	"net/http"
	"strings"
	"time"

	"final_project/pkg/db"
)

// TasksResp — ответ на GET /api/tasks
type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks := make([]*db.Task, 0)
	limit := 50 // максимум 50 записей

	search := strings.TrimSpace(r.FormValue("search"))

	var err error

	if search != "" {
		// если search похож на дату 02.01.2006 — ищем по точной дате
		if t, perr := time.Parse("02.01.2006", search); perr == nil {
			tasks, err = db.TasksByDate(t.Format("20060102"), limit)
		} else {
			tasks, err = db.TasksBySearch(search, limit)
		}
	} else {
		tasks, err = db.Tasks(limit)
	}

	if err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, http.StatusOK, TasksResp{Tasks: tasks})
}
