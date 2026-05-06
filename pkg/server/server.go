package server

import (
	"net/http"
	"path/filepath"

	"go_final_project/pkg/api"
)

func handler(webDir string) http.Handler {
	mux := http.NewServeMux()

	// Регистрируем API-маршруты отдельно от статики, чтобы их было проще расширять дальше.
	api.Init(mux)

	// Все остальные пути обслуживает файловый сервер фронтенда.
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	return mux
}

func Run() error {
	// Приводим путь к каталогу фронтенда к нормальному виду перед запуском сервера.
	webDir := filepath.Clean("./web")
	return http.ListenAndServe(":"+port(), handler(webDir))
}
