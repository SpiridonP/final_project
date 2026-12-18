package api

import (
	"net/http"
	"time"

	"final_project/pkg/nextdate"
)

// Формат даты — константа, чтобы не дублировать строку по всему коду
const DateFormat = "20060102"

// nextDayHandler обрабатывает GET /api/nextdate?now=<20060102>&date=<20060102>&repeat=<правило>
func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	// ФормValue работает и для GET-параметров из строки запроса
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	// Если now не передан — берём текущую дату
	var now time.Time
	var err error
	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			http.Error(w, "некорректный параметр now", http.StatusBadRequest)
			return
		}
	}

	res, err := nextdate.NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Write([]byte(res))
}
