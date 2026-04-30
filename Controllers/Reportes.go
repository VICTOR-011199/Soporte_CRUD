package controllers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	"Proyecto_JOBSY/config"
	"Proyecto_JOBSY/models"

	"github.com/gorilla/mux" // Libreria para crear rutas y manejar solicitudes HTTP
)

// GetReporte obtiene todos los usuarios de la base de datos
func GetReporte(w http.ResponseWriter, r *http.Request) {
	query := "SELECT id_reporte_mensajes, id_reportes, id_remitente, mensaje, archivo_url, activo, creado_en, actualizado_en FROM reportes WHERE 1=1"

	// Aquery params dinamicos
	name := r.URL.Query().Get("name")
	email := r.URL.Query().Get("email")

	if name != "" {
		query += " AND name ILIKE '%" + name + "%'"
	}

	if email != "" {
		query += " AND email ILIKE '%" + email + "%'"
	}

	rows, err := config.DB.Query(query)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	var users []models.Reporte

	for rows.Next() {
		var c models.Reporte

		rows.Scan(&c.ID_Reporte, &c.ID_Usuario, &c.ID_TipoReporte, &c.Descripcion, &c.ArchivoURL, &c.IDEstadoReporte, &c.Activo, &c.CreadoEn, &c.ActualizadoEn)
		users = append(users, c)
	}
	json.NewEncoder(w).Encode(users)
}

// GetReporte obtiene un usuario por su ID
func GetReporteByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]
	fmt.Println("Este es el id", id)

	var c models.Reporte

	err := config.DB.QueryRow(
		"SELECT id, name, email, active FROM users WHERE id = $1", id).Scan(&c.ID_Reporte, &c.ID_Usuario, &c.ID_TipoReporte, &c.Descripcion, &c.ArchivoURL, &c.IDEstadoReporte, &c.Activo, &c.CreadoEn, &c.ActualizadoEn)
	fmt.Println("variable c", c)
	if err == sql.ErrNoRows {
		http.Error(w, "Usuario no encontrado", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(c)
}

// CreateReporte crea un nuevo usuario en la base de datos
func CreateReporte(w http.ResponseWriter, r *http.Request) {
	var c models.Reporte
	err := json.NewDecoder(r.Body).Decode(&c)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	err = config.DB.QueryRow(
		"INSERT INTO Reporte (id_reportes, id_remitente, mensaje, archivo_url, activo, creado_en, actualizado_en) VALUES ($1, $2) RETURNING id_reporte",
		c.ID_Reporte, &c.ID_Reporte, &c.Descripcion, &c.ArchivoURL, &c.Activo, &c.CreadoEn, &c.ActualizadoEn).Scan(&c.ID_Reporte)
	if err != nil {
		http.Error(w, "Error al crear usuario: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

// updateReporte actualiza un usuario existente en la base de datos

func UpdateReporte(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]
	var c models.Reporte

	json.NewDecoder(r.Body).Decode(&c)

	_, err := config.DB.Exec("UPDATE Reporte SET id_reportes = $1, id_remitente = $2, mensaje = $3, archivo_url =$4, activo =$5, creado_en =$6, actualizado_en =$7 WHERE id_reporte = $8",
		c.ID_Reporte, &c.ID_Reporte, &c.Descripcion, &c.ArchivoURL, &c.Activo, &c.CreadoEn, &c.ActualizadoEn, id)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	fmt.Fprintf(w, "Reporte updated successfully")

}

// DeleteReporte elimina un usuario de la base de datos
func DeleteReporte(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]

	_, err := config.DB.Exec("DELETE FROM reporte WHERE id = $1", id)

	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	fmt.Fprintf(w, "reporte eliminado")
}
