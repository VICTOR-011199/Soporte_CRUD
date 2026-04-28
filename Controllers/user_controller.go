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

// GetUsers obtiene todos los usuarios de la base de datos
func GetUsers(w http.ResponseWriter, r *http.Request) {
	query := "SELECT id, name, email FROM go_schema.users WHERE 1=1"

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
	var users []models.Users

	for rows.Next() {
		var u models.Users

		rows.Scan(&u.ID, &u.Name, &u.Email)
		users = append(users, u)
	}
	json.NewEncoder(w).Encode(users)
}

// GetUser obtiene un usuario por su ID
func GetUserByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]
	fmt.Println("Este es el id", id)

	var u models.Users

	err := config.DB.QueryRow(
		"SELECT id, name, email, active FROM users WHERE id = $1", id).Scan(&u.ID, &u.Name, &u.Email, &u.Age, &u.Active)
		fmt.Println("variable u", u)
	if err == sql.ErrNoRows {
		http.Error(w, "Usuario no encontrado", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(u)
}

// CreateUser crea un nuevo usuario en la base de datos
func CreateUser(w http.ResponseWriter, r *http.Request) {
	var u models.Users
	err := json.NewDecoder(r.Body).Decode(&u)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	err = config.DB.QueryRow(
		"INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id",
		u.Name, u.Email).Scan(&u.ID)
	if err != nil {
		http.Error(w, "Error al crear usuario: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(u)
}

// updateUser actualiza un usuario existente en la base de datos

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]
	var u models.Users

	json.NewDecoder(r.Body).Decode(&u)

	_, err := config.DB.Exec(
		"UPDATE users SET name = $1, email = $2, age = $3, activo = $4 WHERE id = $5",
		u.Name, u.Email, u.Age, u.Active, id)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	fmt.Fprintf(w, "User updated successfully")

}

// DeleteUser elimina un usuario de la base de datos
func DeleteUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]

	_, err := config.DB.Exec("DELETE FROM api_go.users WHERE id = $1", id)

	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	fmt.Fprintf(w, "Usuario eliminado")
}



