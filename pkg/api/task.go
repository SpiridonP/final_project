package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"final_project/pkg/db"
	"final_project/pkg/nextdate"
)

// taskHandler — точка входа для /api/task, раздаёт работу по методам
func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		writeJson(w, http.StatusMethodNotAllowed, map[string]string{"error": "метод не поддерживается"})
	}
}

// getTaskHandler — GET /api/task?id=<идентификатор>
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJson(w, http.StatusNotFound, map[string]string{"error": "задача не найдена"})
		} else {
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return
	}

	writeJson(w, http.StatusOK, task)
}

// updateTaskHandler — PUT /api/task
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "не удалось прочитать тело запроса"})
		return
	}
	if err := json.Unmarshal(body, &task); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "некорректный JSON: " + err.Error()})
		return
	}

	if task.ID == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор"})
		return
	}
	if task.Title == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}
	if _, err := time.Parse("20060102", task.Date); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "дата представлена в неверном формате"})
		return
	}

	// Проверяем правило повторения, если оно указано
	if task.Repeat != "" {
		if _, err := nextdate.NextDate(time.Now(), task.Date, task.Repeat); err != nil {
			writeJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
	}

	if err := db.UpdateTask(&task); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJson(w, http.StatusNotFound, map[string]string{"error": "задача не найдена"})
		} else {
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return
	}

	writeJson(w, http.StatusOK, map[string]string{})
}

// deleteTaskHandler — DELETE /api/task?id=<идентификатор>
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	if err := db.DeleteTask(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJson(w, http.StatusNotFound, map[string]string{"error": "задача не найдена"})
		} else {
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return
	}

	writeJson(w, http.StatusOK, map[string]string{})
}

// doneHandler — POST /api/task/done?id=<идентификатор>
func doneHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJson(w, http.StatusNotFound, map[string]string{"error": "задача не найдена"})
		} else {
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return
	}

	if task.Repeat == "" {
		// одноразовая задача — удаляем
		if err := db.DeleteTask(id); err != nil {
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	} else {
		// периодическая — считаем следующую дату и обновляем
		now := time.Now().Format("20060102")
		next := task.Date
		for {
			next, err = nextdate.NextDate(time.Now(), next, task.Repeat)
			if err != nil {
				writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			if next > now {
				break
			}
		}
		if err := db.UpdateDate(next, id); err != nil {
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	}

	writeJson(w, http.StatusOK, map[string]string{})
}
