package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go_final_project/pkg/db"
)

// addTaskHandler принимает JSON-задачу, проверяет её и сохраняет в базе данных.
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	if strings.TrimSpace(task.Title) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "не указан заголовок задачи",
		})
		return
	}

	if err := checkDate(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"id": strconvFormatInt(id),
	})
}

// checkDate приводит дату задачи к корректному виду и проверяет правило повторения.
func checkDate(task *db.Task) error {
	now := normalizeDate(time.Now())
	task.Date = strings.TrimSpace(task.Date)
	task.Repeat = strings.TrimSpace(task.Repeat)

	if task.Date == "" {
		task.Date = formatDate(now)
	}

	taskTime, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return err
	}

	var next string
	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}

	if normalizeDate(taskTime).Before(now) {
		if task.Repeat == "" {
			task.Date = formatDate(now)
		} else {
			task.Date = next
		}
	}

	return nil
}

func strconvFormatInt(id int64) string {
	return strconv.FormatInt(id, 10)
}
