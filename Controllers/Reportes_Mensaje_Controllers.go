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

func GetAllReporteMensaje(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query("SELECT id_reporte_mensajes, id_reportes, id_remitente, mensaje, archivo_url, activo, creado_en, actualizado_en FROM reporte_mensajes")
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	var list []models.ReporteMensaje

	for rows.Next() {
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

	err := config.DB.QueryRow("INSERT INTO reporte_mensajes (id_reportes, id_remitente, mensaje, archivo_url, activo, creado_en, actualizado_en) VALUES ($1, $2) RETURNING id_reporte_mensaje", c.IDReporte, &c.IDRemitente, &c.Mensaje, &c.ArchivoURL, &c.Activo, &c.CreadoEn, &c.ActualizadoEn).Scan(&c.IDReporteMensaje)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, 201, c)
}

//update

func UpdateReporteMensaje(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	_, err := strconv.Atoi(vars["id"])
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	var c models.ReporteMensaje
	err = json.NewDecoder(r.Body).Decode(&c)
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	err = config.DB.QueryRow("UPDATE reporte_mensajes SET id_reportes = $1, id_remitente = $2, mensaje = $3, archivo_url =$4, activo =$5, creado_en =$6, actualizado_en =$7 WHERE id_reporte_mensaje = $8 RETURNING id ", c.IDReporte, &c.IDRemitente, &c.Mensaje, &c.ArchivoURL, &c.Activo, &c.CreadoEn, &c.ActualizadoEn).Scan(&c.IDReporteMensaje)
	if err != nil {
		if err == sql.ErrNoRows {
			responseJSON(w, 404, map[string]string{"error": "ReporteMensaje not found"})
			return
		}
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, http.StatusOK, c)
}

//delete

func DeleteReporteMensaje(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	err = config.DB.QueryRow("DELETE FROM reporte_mensajes WHERE id_reporte_mensaje = $1 RETURNING id_reporte_mensaje", id).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			responseJSON(w, 404, map[string]string{"error": "ReporteMensaje not found"})
			return
		}
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, http.StatusOK, map[string]string{"message": "ReporteMensaje deleted successfully"})
}
