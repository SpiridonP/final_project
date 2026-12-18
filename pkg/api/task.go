package api

import "net/http"

// taskHandler — точка входа для /api/task, раздаёт работу по методам
func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	// сюда на следующих шагах добавим GET, PUT, DELETE
	}
}
