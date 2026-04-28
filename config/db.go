package config

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

// connectDB 

func ConnectDB() {
	host := "localhost"
	port := "5432"
	user := "postgres"
	password := "postgres"
	dbname := "Jobsy_DB"
	schema:= "soporte"
	
	psqlinfo := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s search_path=%s sslmode=disable", 
		host, port, user, password, dbname, schema,
	)

	db, err := sql.Open("postgres", psqlinfo)
	if err != nil {
		log.Fatal("Error al conectar a la base de datos: ", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Error al conectar a la base de datos: ", err)
	}

	fmt.Println("Conexion a base de datos exitosa")
	fmt.Println("conectalo a DB:", dbname, "y esquema:", schema)

	DB = db  // <- agrega esta línea

	fmt.Println("Conectado a la base de datos")
}
