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

func GetAllCredentials(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query("SELECT id, id_user, password FROM credentials")
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	var list []models.Credential
	
	for rows.Next(){
		var c models.Credential
		rows.Scan(&c.ID, &c.ID_User, &c.Password)
		list = append(list, c)
	}
	responseJSON(w, 200, list)
}

//get by id

func GetCredentialByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	
	var c models.Credential
	err := config.DB.QueryRow("SELECT id, id_user, password FROM credentials WHERE id = $1", id).Scan(&c.ID, &c.ID_User, &c.Password)
	if err != nil {
		responseJSON(w, 404, map[string]string{"error": "Credential not found"})
		return
	}
	responseJSON(w, 200, c)
}

//create

func CreateCredential(w http.ResponseWriter, r *http.Request) {
	var c models.Credential
	json.NewDecoder(r.Body).Decode(&c)
	
	err := config.DB.QueryRow("INSERT INTO credentials (id_user, password) VALUES ($1, $2) RETURNING id", c.ID_User, c.Password).Scan(&c.ID)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, 201, c)
}

//update

func UpdateCredentials(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	var c models.Credential
	err = json.NewDecoder(r.Body).Decode(&c)
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	err = config.DB.QueryRow("UPDATE credentials SET id_user = $1, password = $2 WHERE id = $3 RETURNING id", c.ID_User, c.Password, id).Scan(&c.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			responseJSON(w, 404, map[string]string{"error": "Credential not found"})
			return
		}
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, http.StatusOK, c)
}

//delete

func DeleteCredentials(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	err = config.DB.QueryRow("DELETE FROM credentials WHERE id = $1 RETURNING id", id).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			responseJSON(w, 404, map[string]string{"error": "Credential not found"})
			return
		}
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, http.StatusOK, map[string]string{"message": "Credential deleted successfully"})
}


//update

func UpdateCredential(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var c models.Credential
	json.NewDecoder(r.Body).Decode(&c)

	_, err := config.DB.Exec("UPDATE credentials SET password = $1 WHERE id = $2 ", c.Password, id)
	
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, 200, map[string]string{"message": "Credential updated successfully"})
}

//delete

func DeleteCredential(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	
	_, err := config.DB.Exec("DELETE FROM credentials WHERE id = $1", id)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, 200, map[string]string{"message": "Credential deleted successfully"})
}

