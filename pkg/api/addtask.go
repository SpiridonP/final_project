package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"final_project/pkg/db"
	"final_project/pkg/nextdate"
)

// addTaskHandler — вся логика добавления задачи
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "ошибка десериализации JSON: " + err.Error()})
		return
	}

	if task.Title == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}

	if err := checkDate(&task); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	// Добавляем в базу
	id, err := db.AddTask(&task)
	if err != nil {
		log.Println("ошибка добавления задачи:", err)
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Внутренняя ошибка"})
		return
	}

	writeJson(w, http.StatusOK, map[string]string{"id": fmt.Sprintf("%d", id)})
}

// checkDate проверяет и при необходимости исправляет дату задачи
func checkDate(task *db.Task) error {
	now := time.Now()

	if len(task.Date) == 0 {
		task.Date = now.Format(nextdate.DateFormat)
	}

	t, err := time.Parse(nextdate.DateFormat, task.Date)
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
			task.Date = now.Format(nextdate.DateFormat) // без повтора — сегодня
		} else {
			task.Date = next // с повтором — следующая дата выполнения
		}
	}

	return nil
}
