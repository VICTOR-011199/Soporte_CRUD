package routes

import (
	"Proyecto_JOBSY/controllers"

	"github.com/gorilla/mux"
)

//Registro de rutas para la tabla usuario

func RegisterReportes(r *mux.Router) {
	r.HandleFunc("Reporte", controllers.GetReporte).Methods("GET")
	r.HandleFunc("/Reporte/{id}", controllers.GetReporteByID).Methods("GET")
	r.HandleFunc("/Reporte", controllers.CreateReporte).Methods("POST")
	r.HandleFunc("/Reporte/{id}", controllers.UpdateReporte).Methods("PUT")
	r.HandleFunc("/Reporte/{id}", controllers.DeleteReporte).Methods("DELETE")
}
