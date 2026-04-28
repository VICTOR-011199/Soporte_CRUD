package controllers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"Proyecto_JOBSY/config"
	"Proyecto_JOBSY/models"

	"github.com/gorilla/mux" // Libreria para crear rutas y manejar solicitudes HTTP
)

//Helper respuesta JSON

func responseJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}
// get all

func GetAllReporteMensaje (w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query("SELECT id_reporte_mensajes, id_reportes, id_remitente, mensaje, archivo_url, activo, creado_en, actualizado_en FROM ReporteMensaje")
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	var list []models.ReporteMensaje
	
	for rows.Next(){
		var c models.ReporteMensaje
		rows.Scan(&c.IDReporteMensaje, &c.IDReporte, &c.IDRemitente, &c.Mensaje, &c.ArchivoURL, &c.Activo, &c.CreadoEn, &c.ActualizadoEn)
		list = append(list, c)
	}
	responseJSON(w, 200, list)
}

//get by id

func GetReporteMensajeByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	
	var c models.ReporteMensaje
	err := config.DB.QueryRow("SELECT id_reportes, id_remitente, mensaje, archivo_url, activo, creado_en, actualizado_en WHERE id_reporte_mensajes = $1", id).Scan(&c.IDReporte, &c.IDRemitente, &c.Mensaje, &c.ArchivoURL, &c.Activo, &c.CreadoEn, &c.ActualizadoEn)
	if err != nil {
		responseJSON(w, 404, map[string]string{"error": "ReporteMensaje not found"})
		return
	}
	responseJSON(w, 200, c)
}

//create

func CreateReporteMensaje(w http.ResponseWriter, r *http.Request) {
	var c models.ReporteMensaje
	json.NewDecoder(r.Body).Decode(&c)
	
	err := config.DB.QueryRow("INSERT INTO ReporteMensaje (id_reportes, id_remitente, mensaje, archivo_url, activo, creado_en, actualizado_en) VALUES ($1, $2) RETURNING id_reporte_mensaje", c.IDReporte, &c.IDRemitente, &c.Mensaje, &c.ArchivoURL, &c.Activo, &c.CreadoEn, &c.ActualizadoEn).Scan(&c.IDReporteMensaje)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, 201, c)
}




