package main

import (
	"log"
	"net/http"

	"Proyecto_JOBSY/config"
	"Proyecto_JOBSY/routes"

	"github.com/gorilla/mux"
)

func EnableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	config.ConnectDB() // conectar a la base de datos

	r := mux.NewRouter() // Crear un nuevo router

	r.Use(EnableCORS) // Habilitar CORS

	routes.RegisterReporteMensaje(r) // registro de rutas

	routes.RegisterReportes(r)

	log.Println("Server started on port 8082")
	http.ListenAndServe(":8082", r)
}
