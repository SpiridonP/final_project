package nextdate

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Формат даты, как в задании: 20060102
const DateFormat = "20060102"

// afterNow возвращает true, если date больше now (без учёта времени)
func AfterNow(date, now time.Time) bool {
	y1, m1, d1 := date.Date()
	y2, m2, d2 := now.Date()
	if y1 != y2 {
		return y1 > y2
	}
	if m1 != m2 {
		return m1 > m2
	}
	return d1 > d2
}

// NextDate вычисляет следующую дату задачи по правилу repeat
func NextDate(now time.Time, dstart, repeat string) (string, error) {
	// 1. Парсим исходную дату
	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("некорректная дата %q: %w", dstart, err)
	}

	// 2. Пустое правило — ошибка (такую задачу потом просто удаляют)
	if strings.TrimSpace(repeat) == "" {
		return "", errors.New("правило повторения не указано")
	}

	// 3. Разбираем правило на части: например "d 7" -> ["d", "7"]
	parts := strings.Split(repeat, " ")

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("формат правила d <дни>")
		}
		interval, err := strconv.Atoi(parts[1])
		if err != nil || interval < 1 || interval > 400 {
			return "", errors.New("интервал в днях должен быть числом от 1 до 400")
		}
		// Крутим цикл, пока дата не станет больше now
		for {
			date = date.AddDate(0, 0, interval)
			if AfterNow(date, now) {
				break
			}
		}

	case "y":
		if len(parts) != 1 {
			return "", errors.New("формат правила y")
		}
		for {
			date = date.AddDate(1, 0, 0)
			if AfterNow(date, now) {
				break
			}
		}

	default:
		return "", errors.New("неподдерживаемый формат правила: " + parts[0])
	}

	// 4. Преобразуем дату обратно в строку 20060102
	return date.Format(DateFormat), nil
}
