package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Luiggy102/l-respaldos-back/controller"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main()  {
	var err error
	err = godotenv.Load("./.env")
	if err != nil {
		log.Fatal("Error al cargar variables de entorno")
		return 
	}

	puerto := os.Getenv("PUERTO")
	router := mux.NewRouter()

	// Rutas
	router.HandleFunc("/api/test", controller.TestController).Methods("GET")

	fmt.Println("Server running on port", puerto)
	err = http.ListenAndServe(fmt.Sprintf(":%s", puerto), router)
	if err != nil {
		log.Fatal("Error al iniciar API")
		return
	}

}
