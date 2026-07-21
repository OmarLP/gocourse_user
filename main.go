package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/OmarLP/gocourse_user/internal/user"
	"github.com/OmarLP/gocourse_user/pkg/bootstrap"

	"github.com/joho/godotenv"
)

func main() {
	// // datasource name, con la configuración para conectar a la base de datos
	// dsn := "host=localhost user=postgres password=postgres dbname=go_course_course port=5433 sslmode=disable TimeZone=America/Lima"

	_ = godotenv.Load() // cargar las variables de entorno desde el archivo .env

	// crear un logger para registrar mensajes en la consola
	l := bootstrap.InitLogger()

	db, err := bootstrap.DBConnection()
	if err != nil {
		l.Fatal(err)
	}

	pagLimitDef := os.Getenv("PAGINATION_LIMIT_DEFAULT")
	if pagLimitDef == "" {
		l.Fatal("paginator limit default is required")
	}

	// imprimir el dsn en la consola para verificar que se está usando la configuración correcta
	//fmt.Println(dsn)

	// instanciar lo referente a user
	userRepo := user.NewRepository(l, db)
	userService := user.NewService(l, userRepo)
	userEndpoints := user.MakeEndpoints(userService, user.Config{LimPageDef: pagLimitDef})

	// definir endpoints para user
	http.HandleFunc("POST /users", userEndpoints.Create)
	http.HandleFunc("GET /users/{id}", userEndpoints.Get)
	http.HandleFunc("GET /users", userEndpoints.GetAll)
	http.HandleFunc("PATCH /users/{id}", userEndpoints.Update)
	http.HandleFunc("DELETE /users/{id}", userEndpoints.Delete)

	port := ":8081"

	address := "" + port
	fmt.Printf("Server is running on http://localhost%s\n", address)

	log.Fatal(http.ListenAndServe(address, nil))

}
