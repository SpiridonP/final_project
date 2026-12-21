package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"final_project/pkg/db"
	"final_project/pkg/nextdate"
)

// addTaskHandler — вся логика добавления задачи
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, map[string]string{"error": "ошибка десериализации JSON"})
		return
	}

	if task.Title == "" {
		writeJson(w, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}

	if err := checkDate(&task); err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	// Проверяем правило повторения, если оно указано
	if task.Repeat != "" {
		if _, err := nextdate.NextDate(time.Now(), task.Date, task.Repeat); err != nil {
			writeJson(w, map[string]string{"error": err.Error()})
			return
		}
	}

	// Добавляем в базу
	id, err := db.AddTask(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, map[string]string{"id": fmt.Sprintf("%d", id)})
}


// checkDate проверяет и при необходимости исправляет дату задачи
func checkDate(task *db.Task) error {
	now := time.Now()

	if len(task.Date) == 0 {
		task.Date = now.Format(DateFormat)
	}

	t, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return err
	}

	var next string
	if len(task.Repeat) > 0 {
		next, err = nextdate.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}

	if nextdate.AfterNow(now, t) {
		if len(task.Repeat) == 0 {
			task.Date = now.Format(DateFormat) // без повтора — сегодня
		} else {
			task.Date = next // с повтором — следующая дата выполнения
		}
	}

	return nil
}
