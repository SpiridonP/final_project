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

	// 1. Десериализуем JSON из тела запроса
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, map[string]string{"error": "ошибка десериализации JSON"})
		return
	}

	// 2. Заголовок обязателен
	if task.Title == "" {
		writeJson(w, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}

	// 3. Проверяем дату и правило повторения
	if err := checkDate(&task); err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	// 4. Добавляем в базу
	id, err := db.AddTask(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	// 5. Возвращаем id строкой: {"id":"186"}
	writeJson(w, map[string]string{"id": fmt.Sprintf("%d", id)})
}

// checkDate проверяет и при необходимости исправляет дату задачи
func checkDate(task *db.Task) error {
	now := time.Now()

	// Пустая дата — берём сегодняшнее число
	if len(task.Date) == 0 {
		task.Date = now.Format(DateFormat)
	}

	// Проверяем, что дата корректная
	t, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return err
	}

	// Правило указано — проверяем его и сразу вычисляем следующую дату
	var next string
	if len(task.Repeat) > 0 {
		next, err = nextdate.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}

	// Дата задачи в прошлом
	if nextdate.AfterNow(now, t) {
		if len(task.Repeat) == 0 {
			task.Date = now.Format(DateFormat) // без повтора — сегодня
		} else {
			task.Date = next // с повтором — следующая дата выполнения
		}
	}

	return nil
}
