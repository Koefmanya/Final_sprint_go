package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

const maxDayInterval = 400

const maxMonthSearchDays = 366 * 400

type monthDayRule struct {
	days       [32]bool
	lastDay    bool
	beforeLast bool
}

// NextDate вычисляет следующую дату выполнения задачи по правилу повторения.
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	repeat = strings.TrimSpace(repeat)
	if repeat == "" {
		return "", errors.New("не указано правило повторения")
	}

	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", err
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("неверный формат правила")
	}

	switch parts[0] {
	case "d":
		return nextByDays(now, date, parts)
	case "y":
		return nextByYears(now, date, parts)
	case "w":
		return nextByWeekdays(now, date, parts)
	case "m":
		return nextByMonthDays(now, date, parts)
	default:
		return "", errors.New("неподдерживаемый формат правила")
	}
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeText(w, http.StatusMethodNotAllowed, "method not supported")
		return
	}

	now := time.Now()
	nowValue := r.FormValue("now")
	if nowValue != "" {
		parsedNow, err := time.Parse(dateFormat, nowValue)
		if err != nil {
			writeText(w, http.StatusBadRequest, err.Error())
			return
		}
		now = parsedNow
	}

	next, err := NextDate(now, r.FormValue("date"), r.FormValue("repeat"))
	if err != nil {
		writeText(w, http.StatusBadRequest, err.Error())
		return
	}

	writeText(w, http.StatusOK, next)
}

// writeText возвращает простой текстовый ответ, которого достаточно для тестов API.
func writeText(w http.ResponseWriter, status int, text string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(text))
}

func nextByDays(now time.Time, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", errors.New("неверный формат правила")
	}

	interval, err := strconv.Atoi(parts[1])
	if err != nil || interval < 1 || interval > maxDayInterval {
		return "", errors.New("неверный интервал дней")
	}

	for {
		date = date.AddDate(0, 0, interval)
		if afterNow(date, now) {
			return formatDate(date), nil
		}
	}
}

func nextByYears(now time.Time, date time.Time, parts []string) (string, error) {
	if len(parts) != 1 {
		return "", errors.New("неверный формат правила")
	}

	for {
		date = date.AddDate(1, 0, 0)
		if afterNow(date, now) {
			return formatDate(date), nil
		}
	}
}

func nextByWeekdays(now time.Time, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", errors.New("неверный формат правила")
	}

	weekdays, err := parseWeekdays(parts[1])
	if err != nil {
		return "", err
	}

	for i := 0; i < 7; i++ {
		date = date.AddDate(0, 0, 1)
		if afterNow(date, now) && weekdays[weekdayNumber(date)] {
			return formatDate(date), nil
		}
	}

	for {
		date = date.AddDate(0, 0, 1)
		if afterNow(date, now) && weekdays[weekdayNumber(date)] {
			return formatDate(date), nil
		}
	}
}

func nextByMonthDays(now time.Time, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 && len(parts) != 3 {
		return "", errors.New("неверный формат правила")
	}

	dayRule, err := parseMonthDays(parts[1])
	if err != nil {
		return "", err
	}

	months := [13]bool{}
	limitMonths := false
	if len(parts) == 3 {
		months, err = parseMonths(parts[2])
		if err != nil {
			return "", err
		}
		limitMonths = true
	}

	for i := 0; i < maxMonthSearchDays; i++ {
		date = date.AddDate(0, 0, 1)
		if !afterNow(date, now) {
			continue
		}
		if limitMonths && !months[int(date.Month())] {
			continue
		}
		if dayRule.matches(date) {
			return formatDate(date), nil
		}
	}

	return "", errors.New("не удалось вычислить следующую дату")
}

func parseWeekdays(value string) ([8]bool, error) {
	var weekdays [8]bool

	for _, item := range strings.Split(value, ",") {
		day, err := strconv.Atoi(item)
		if err != nil || day < 1 || day > 7 {
			return weekdays, errors.New("неверный день недели")
		}
		weekdays[day] = true
	}

	return weekdays, nil
}

func parseMonthDays(value string) (monthDayRule, error) {
	var rule monthDayRule

	for _, item := range strings.Split(value, ",") {
		day, err := strconv.Atoi(item)
		if err != nil {
			return rule, errors.New("неверный день месяца")
		}

		switch {
		case day >= 1 && day <= 31:
			rule.days[day] = true
		case day == -1:
			rule.lastDay = true
		case day == -2:
			rule.beforeLast = true
		default:
			return rule, errors.New("неверный день месяца")
		}
	}

	return rule, nil
}

func parseMonths(value string) ([13]bool, error) {
	var months [13]bool

	for _, item := range strings.Split(value, ",") {
		month, err := strconv.Atoi(item)
		if err != nil || month < 1 || month > 12 {
			return months, errors.New("неверный месяц")
		}
		months[month] = true
	}

	return months, nil
}

func (r monthDayRule) matches(date time.Time) bool {
	day := date.Day()
	if r.days[day] {
		return true
	}

	lastDay := daysInMonth(date.Year(), date.Month())
	if r.lastDay && day == lastDay {
		return true
	}
	if r.beforeLast && day == lastDay-1 {
		return true
	}

	return false
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func weekdayNumber(date time.Time) int {
	weekday := int(date.Weekday())
	if weekday == 0 {
		return 7
	}
	return weekday
}

func afterNow(date time.Time, now time.Time) bool {
	return normalizeDate(date).After(normalizeDate(now))
}

func normalizeDate(date time.Time) time.Time {
	year, month, day := date.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func formatDate(date time.Time) string {
	return date.Format(dateFormat)
}
