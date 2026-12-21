package nextdate

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Формат даты, как в задании: 20060102
const DateFormat = "20060102"

// AfterNow возвращает true, если date больше now (без учёта времени)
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
	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("некорректная дата %q: %w", dstart, err)
	}

	repeat = strings.TrimSpace(repeat)
	if repeat == "" {
		return "", errors.New("правило повторения не указано")
	}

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
		for {
			date = date.AddDate(0, 0, interval)
			if AfterNow(date, now) {
				break
			}
		}
		return date.Format(DateFormat), nil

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
		return date.Format(DateFormat), nil

	case "w":
		if len(parts) != 2 {
			return "", errors.New("формат правила w <дни недели>")
		}
		weekdays, err := parseList(parts[1], 1, 7)
		if err != nil {
			return "", err
		}
		for {
			date = date.AddDate(0, 0, 1)
			wd := int(date.Weekday())
			if wd == 0 {
				wd = 7 // в Go воскресенье = 0, а в правиле w = 7
			}
			if !contains(weekdays, wd) {
				continue
			}
			if AfterNow(date, now) {
				return date.Format(DateFormat), nil
			}
		}

	case "m":
		if len(parts) < 2 || len(parts) > 3 {
			return "", errors.New("формат правила m <дни> [месяцы]")
		}
		days, err := parseDaysOfMonth(parts[1])
		if err != nil {
			return "", err
		}
		var months []int
		if len(parts) == 3 {
			months, err = parseList(parts[2], 1, 12)
			if err != nil {
				return "", err
			}
		}
		return nextByMonth(date, now, days, months)

	default:
		return "", errors.New("неподдерживаемый формат правила: " + parts[0])
	}
}

// nextByMonth ищет ближайшую дату по правилу m: перебираем месяцы,
// в каждом собираем подходящие дни и берём самый ранний из будущих.
func nextByMonth(start, now time.Time, days []int, months []int) (string, error) {
	y, m := start.Year(), int(start.Month())

	for i := 0; i < 100; i++ { // запас в 100 месяцев — теоретически хватает с огромным избытком
		if len(months) > 0 && !contains(months, m) {
			y, m = nextMonth(y, m)
			continue
		}

		last := lastDayOfMonth(y, m)

		var candidates []time.Time
		for _, d := range days {
			var day int
			if d < 0 {
				// -1 — последний день месяца, -2 — предпоследний
				day = last + d + 1
			} else {
				if d > last {
					continue // например, 31 февраля — пропускаем
				}
				day = d
			}
			cand := time.Date(y, time.Month(m), day, 0, 0, 0, 0, time.UTC)
			if cand.After(start) {
				candidates = append(candidates, cand)
			}
		}

		sort.Slice(candidates, func(i, j int) bool {
			return candidates[i].Before(candidates[j])
		})
		for _, cand := range candidates {
			if AfterNow(cand, now) {
				return cand.Format(DateFormat), nil
			}
		}

		y, m = nextMonth(y, m)
	}
	return "", errors.New("не удалось рассчитать дату по правилу m")
}

func parseList(s string, min, max int) ([]int, error) {
	fields := strings.Split(s, ",")
	nums := make([]int, 0, len(fields))
	for _, f := range fields {
		n, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil || n < min || n > max {
			return nil, fmt.Errorf("некорректное значение %q: ожидаются числа от %d до %d", f, min, max)
		}
		nums = append(nums, n)
	}
	return nums, nil
}

func parseDaysOfMonth(s string) ([]int, error) {
	fields := strings.Split(s, ",")
	days := make([]int, 0, len(fields))
	for _, f := range fields {
		n, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil || (n < 1 || n > 31) && n != -1 && n != -2 {
			return nil, errors.New("некорректный список дней месяца в правиле m")
		}
		days = append(days, n)
	}
	return days, nil
}

func contains(list []int, v int) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// lastDayOfMonth возвращает число дней в месяце (учитывая високосный год)
func lastDayOfMonth(y, m int) int {
	return time.Date(y, time.Month(m+1), 0, 0, 0, 0, 0, time.UTC).Day()
}

func nextMonth(y, m int) (int, int) {
	if m == 12 {
		return y + 1, 1
	}
	return y, m + 1
}
