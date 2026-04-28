package routes

import(
	"Proyecto_JOBSY/controllers"
	"github.com/gorilla/mux"

)

//Registro de rutas para la tabla usuario

func RegisterReporteMensaje_routes(r *mux.Router){
	r.HandleFunc("/users", controllers.GetReporteMensaje).Methods("GET")
	r.HandleFunc("/users/{id}", controllers.GetReporteMensajeByID).Methods("GET")
	r.HandleFunc("/users", controllers.CreateReporteMensaje).Methods("POST")
	r.HandleFunc("/users/{id}", controllers.UpdateReporteMensaje).Methods("PUT")
	r.HandleFunc("/users/{id}", controllers.DeleteReporteMensaje).Methods("DELETE")

}