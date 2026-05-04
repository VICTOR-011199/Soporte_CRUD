package controllers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"Proyecto_JOBSY/config"
	"Proyecto_JOBSY/models"

	"github.com/gorilla/mux"
)

// Helper respuesta JSON
func responseJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

// GetAllReporteMensaje obtiene todos los mensajes de reporte
func GetAllReporteMensaje(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(
		`SELECT id_reporte_mensajes, id_reportes, id_remitente, mensaje, archivo_url, activo, creado_en, actualizado_en
		 FROM reporte_mensajes`,
	)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.ReporteMensaje
	for rows.Next() {
		var c models.ReporteMensaje
		rows.Scan(
			&c.IDReporteMensaje, &c.IDReporte, &c.IDRemitente,
			&c.Mensaje, &c.ArchivoURL, &c.Activo, &c.CreadoEn, &c.ActualizadoEn,
		)
		list = append(list, c)
	}
	responseJSON(w, 200, list)
}

// GetReporteMensajeByID obtiene un mensaje de reporte por su ID
func GetReporteMensajeByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var c models.ReporteMensaje
	err := config.DB.QueryRow(
		`SELECT id_reporte_mensajes, id_reportes, id_remitente, mensaje, archivo_url, activo, creado_en, actualizado_en
		 FROM reporte_mensajes WHERE id_reporte_mensajes = $1`, id,
	).Scan(
		&c.IDReporteMensaje, &c.IDReporte, &c.IDRemitente,
		&c.Mensaje, &c.ArchivoURL, &c.Activo, &c.CreadoEn, &c.ActualizadoEn,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			responseJSON(w, 404, map[string]string{"error": "ReporteMensaje not found"})
			return
		}
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, 200, c)
}

// CreateReporteMensaje crea un nuevo mensaje de reporte
func CreateReporteMensaje(w http.ResponseWriter, r *http.Request) {
	var c models.ReporteMensaje
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	err := config.DB.QueryRow(
		`INSERT INTO reporte_mensajes (id_reportes, id_remitente, mensaje, archivo_url, activo)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id_reporte_mensajes`,
		c.IDReporte, c.IDRemitente, c.Mensaje, c.ArchivoURL, c.Activo,
	).Scan(&c.IDReporteMensaje)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, 201, c)
}

// UpdateReporteMensaje actualiza un mensaje de reporte existente
func UpdateReporteMensaje(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	var c models.ReporteMensaje
	if err = json.NewDecoder(r.Body).Decode(&c); err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	err = config.DB.QueryRow(
		`UPDATE reporte_mensajes
		 SET id_reportes=$1, id_remitente=$2, mensaje=$3, archivo_url=$4, activo=$5, actualizado_en=NOW()
		 WHERE id_reporte_mensajes=$6 RETURNING id_reporte_mensajes`,
		c.IDReporte, c.IDRemitente, c.Mensaje, c.ArchivoURL, c.Activo, id,
	).Scan(&c.IDReporteMensaje)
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

// DeleteReporteMensaje elimina un mensaje de reporte
func DeleteReporteMensaje(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	err = config.DB.QueryRow(
		"DELETE FROM reporte_mensajes WHERE id_reporte_mensajes = $1 RETURNING id_reporte_mensajes", id,
	).Scan(&id)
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
