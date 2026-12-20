package server

import (
	"final_project/pkg/api"
	"net/http"
)



func Start() {
	api.Init()

	http.Handle("/", http.FileServer(http.Dir("./web")))

	err := http.ListenAndServe(":7540", nil)
	if err != nil {
		panic(err)
	}
}
