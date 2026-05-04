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

// GetReporte obtiene todos los reportes de la base de datos
func GetReporte(w http.ResponseWriter, r *http.Request) {
	// FIX: tabla correcta "reportes", columnas correctas según soporte.reportes
	query := "SELECT id_reportes, id_usuarios, id_tipo, descripcion, archivo_url, id_estado, activo, creado_en, actualizado_en FROM reportes WHERE 1=1"

	// Filtros opcionales por descripcion o estado
	descripcion := r.URL.Query().Get("descripcion")
	idEstado := r.URL.Query().Get("id_estado")

	if descripcion != "" {
		query += " AND descripcion ILIKE '%" + descripcion + "%'"
	}
	if idEstado != "" {
		query += " AND id_estado = " + idEstado
	}

	rows, err := config.DB.Query(query)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.Reporte
	for rows.Next() {
		var c models.Reporte
		rows.Scan(
			&c.IDReporte, &c.IDUsuario, &c.IDTipo,
			&c.Descripcion, &c.ArchivoURL, &c.IDEstado,
			&c.Activo, &c.CreadoEn, &c.ActualizadoEn,
		)
		list = append(list, c)
	}
	responseJSON(w, 200, list)
}

// GetReporteByID obtiene un reporte por su ID
func GetReporteByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var c models.Reporte
	// FIX: SELECT con todas las columnas correctas + FROM reportes + WHERE correcto
	err := config.DB.QueryRow(
		`SELECT id_reportes, id_usuarios, id_tipo, descripcion, archivo_url,
		        id_estado, activo, creado_en, actualizado_en
		 FROM reportes WHERE id_reportes = $1`, id,
	).Scan(
		&c.IDReporte, &c.IDUsuario, &c.IDTipo,
		&c.Descripcion, &c.ArchivoURL, &c.IDEstado,
		&c.Activo, &c.CreadoEn, &c.ActualizadoEn,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			responseJSON(w, 404, map[string]string{"error": "Reporte not found"})
			return
		}
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, 200, c)
}

// CreateReporte crea un nuevo reporte en la base de datos
func CreateReporte(w http.ResponseWriter, r *http.Request) {
	var c models.Reporte
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	// FIX: tabla "reportes", columnas y placeholders correctos ($1..$6),
	//      sin & en los parámetros, RETURNING id_reportes
	err := config.DB.QueryRow(
		`INSERT INTO reportes (id_usuarios, id_tipo, descripcion, archivo_url, id_estado, activo)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id_reportes`,
		c.IDUsuario, c.IDTipo, c.Descripcion, c.ArchivoURL, c.IDEstado, c.Activo,
	).Scan(&c.IDReporte)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, 201, c)
}

// UpdateReporte actualiza un reporte existente
func UpdateReporte(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	var c models.Reporte
	if err = json.NewDecoder(r.Body).Decode(&c); err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	// FIX: tabla "reportes", columnas correctas, RETURNING id_reportes, sin & en parámetros
	err = config.DB.QueryRow(
		`UPDATE reportes
		 SET id_usuarios=$1, id_tipo=$2, descripcion=$3, archivo_url=$4, id_estado=$5, activo=$6, actualizado_en=NOW()
		 WHERE id_reportes=$7 RETURNING id_reportes`,
		c.IDUsuario, c.IDTipo, c.Descripcion, c.ArchivoURL, c.IDEstado, c.Activo, id,
	).Scan(&c.IDReporte)
	if err != nil {
		if err == sql.ErrNoRows {
			responseJSON(w, 404, map[string]string{"error": "Reporte not found"})
			return
		}
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, http.StatusOK, c)
}

// DeleteReporte elimina un reporte de la base de datos
func DeleteReporte(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	// FIX: tabla "reportes", columna correcta id_reportes
	err = config.DB.QueryRow(
		"DELETE FROM reportes WHERE id_reportes = $1 RETURNING id_reportes", id,
	).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			responseJSON(w, 404, map[string]string{"error": "Reporte not found"})
			return
		}
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, http.StatusOK, map[string]string{"message": "Reporte deleted successfully"})
}
