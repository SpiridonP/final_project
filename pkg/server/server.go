package server

import (
	"final_project/pkg/api"
	"fmt"
	"net/http"
)



func Start() {
	api.Init()

	http.Handle("/", http.FileServer(http.Dir("./web")))
	fmt.Println("Запрос пошел")

	err := http.ListenAndServe(":7540", nil)
	if err != nil {
		panic(err)
	}
}
