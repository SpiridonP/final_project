package server

import (
	"final_project/pkg/api"
	"fmt"
	"net/http"
)

// Хендлер-функция — для неё HandleFunc


func Start() {
	api.Init() // регистрируем API-обработчики ДО запуска сервера

	// Файловый сервер — это объект, поэтому Handle
	http.Handle("/", http.FileServer(http.Dir("./web")))
	fmt.Println("Запрос пошел")

	err := http.ListenAndServe(":7540", nil)
	if err != nil {
		panic(err)
	}
}
