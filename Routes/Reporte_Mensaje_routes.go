package routes

import (
	"Proyecto_JOBSY/controllers"

	"github.com/gorilla/mux"
)

func RegisterReporteMensaje(r *mux.Router) {
	r.HandleFunc("/ReporteMensaje", controllers.GetAllReporteMensaje).Methods("GET")
	r.HandleFunc("/ReporteMensaje/{id}", controllers.GetReporteMensajeByID).Methods("GET")
	r.HandleFunc("/ReporteMensaje", controllers.CreateReporteMensaje).Methods("POST")
	r.HandleFunc("/ReporteMensaje/{id}", controllers.UpdateReporteMensaje).Methods("PUT")
	r.HandleFunc("/ReporteMensaje/{id}", controllers.DeleteReporteMensaje).Methods("DELETE")
}
