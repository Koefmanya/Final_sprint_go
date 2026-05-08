package api

import "net/http"

var authPassword string

// Init регистрирует HTTP-обработчики API на переданном mux.
func Init(mux *http.ServeMux, password string) {
	authPassword = password

	mux.HandleFunc("/api/nextdate", nextDateHandler)
	mux.HandleFunc("/api/signin", signInHandler)
	mux.HandleFunc("/api/task", auth(taskHandler))
	mux.HandleFunc("/api/task/done", auth(doneTaskHandler))
	mux.HandleFunc("/api/tasks", auth(tasksHandler))
}
