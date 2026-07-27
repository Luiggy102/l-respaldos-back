package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Luiggy102/l-respaldos-back/controller"
	"github.com/gorilla/mux"
)

func main()  {
	puerto := ":8080"
	router := mux.NewRouter()

	router.HandleFunc("/api/test", controller.TestController).Methods("GET")

	fmt.Println("Server running on port", puerto)
	err := http.ListenAndServe(puerto, router)
	if err != nil {
		log.Fatal("Error al iniciar API")
	}

}
