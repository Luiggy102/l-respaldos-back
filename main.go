package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Luiggy102/l-respaldos-back/controller"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	var err error
	err = godotenv.Load("./.env")
	if err != nil {
		log.Fatal("Error al cargar variables de entorno")
		return
	}

	puerto := os.Getenv("PUERTO")
	router := mux.NewRouter()

	// Postgres
	conn, err := pgxpool.New(context.Background(), os.Getenv("DB_URL"))
	if err != nil {
		log.Fatal("Error en conxión con base de datos")
		return
	}
	defer conn.Close()

	// Ping
	err = conn.Ping(context.Background())
	fmt.Println("Base de datos conectada")
	if err != nil {
		log.Fatal("Error en ping con base de datos")
		return
	}

	// Rutas
	router.HandleFunc("/api/test", controller.TestController(conn)).Methods("GET")

	// Crud de destinos
	router.HandleFunc("/api/destinos", controller.GetDestinos(conn)).Methods("GET")
	router.HandleFunc("/api/destinos/{id}", controller.GetDestinoById(conn)).Methods("GET")
	router.HandleFunc("/api/destinos", controller.CreateDestino(conn)).Methods("POST")
	router.HandleFunc("/api/destinos/{id}", controller.UpdateDestino(conn)).Methods("PUT")
	router.HandleFunc("/api/destinos/{id}", controller.DeleteDestino(conn)).Methods("DELETE")

	// Crud de rutas a respaldar
	router.HandleFunc("/api/rutas", controller.GetRutas(conn)).Methods("GET")
	router.HandleFunc("/api/rutas/{id}", controller.GetRutaById(conn)).Methods("GET")
	router.HandleFunc("/api/rutas", controller.CreateRuta(conn)).Methods("POST")
	router.HandleFunc("/api/rutas/{id}", controller.UpdateRuta(conn)).Methods("PUT")
	router.HandleFunc("/api/rutas/{id}", controller.DeleteRuta(conn)).Methods("DELETE")

	// Crud de carpetas excluidas
	router.HandleFunc("/api/exclusiones", controller.GetExclusiones(conn)).Methods("GET")
	router.HandleFunc("/api/exclusiones/{id}", controller.GetExclusionById(conn)).Methods("GET")
	router.HandleFunc("/api/exclusiones", controller.CreateExclusion(conn)).Methods("POST")
	router.HandleFunc("/api/exclusiones/{id}", controller.UpdateExclusion(conn)).Methods("PUT")
	router.HandleFunc("/api/exclusiones/{id}", controller.DeleteExclusion(conn)).Methods("DELETE")

	// Vincular ruta con exclusión
	router.HandleFunc("/api/rutas/{id}/exclusiones", controller.GetExclusionesDeRuta(conn)).Methods("GET")
	router.HandleFunc("/api/rutas/{id}/exclusiones", controller.VincularExclusionARuta(conn)).Methods("POST")
	router.HandleFunc("/api/rutas/{id}/exclusiones/{exclusionId}", controller.DesvincularExclusionDeRuta(conn)).Methods("DELETE")

	// Vincular destino con rutas
	router.HandleFunc("/api/destinos/{id}/rutas", controller.GetRutasDeDestino(conn)).Methods("GET")
	router.HandleFunc("/api/destinos/{id}/rutas", controller.VincularRutaADestino(conn)).Methods("POST")
	router.HandleFunc("/api/destinos/{id}/rutas/{rutaId}", controller.DesvincularRutaDeDestino(conn)).Methods("DELETE")

	// Ejecuciones de respaldo
	router.HandleFunc("/api/ejecuciones", controller.GetEjecuciones(conn)).Methods("GET")
	router.HandleFunc("/api/ejecuciones/{id}", controller.GetEjecucionById(conn)).Methods("GET")
	router.HandleFunc("/api/ejecuciones", controller.CreateEjecucion(conn)).Methods("POST")

	fmt.Println("Servidor corriendo en puerto", puerto)
	err = http.ListenAndServe(fmt.Sprintf(":%s", puerto), router)
	if err != nil {
		log.Fatal("Error al iniciar API")
		return
	}

}
