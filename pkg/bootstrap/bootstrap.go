package bootstrap

import (
	"fmt"
	"log"
	"os"

	"github.com/OmarLP/gocourse_domain/domain"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func DBConnection() (*gorm.DB, error) {
	// datasource name, con la configuración para conectar a la base de datos
	// // llamar a variables de entorno para configurar la conexión a la base de datos
	// TimeZone = UTC si queremos que todas las fechas se muestren unificadas sin importar donde se encuentre el servidor
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=America/Lima",
		os.Getenv("DATABASE_HOST"),
		os.Getenv("DATABASE_USER"),
		os.Getenv("DATABASE_PASSWORD"),
		os.Getenv("DATABASE_NAME"),
		os.Getenv("DATABASE_PORT"))

	// abrir la conexión a la base de datos con gorm, usando el driver de postgres y la configuración del dsn
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// habilitar el modo debug para ver las consultas SQL que se ejecutan en la consola
	if os.Getenv("DATABASE_DEBUG") == "true" {
		db = db.Debug()
	}

	// migrar el modelo de ..... a la base de datos, creando la tabla si no existe
	if os.Getenv("DATABASE_MIGRATE") == "true" {
		if err := db.AutoMigrate(&domain.User{}); err != nil {
			return nil, err
		}

	}

	return db, nil
}

func InitLogger() *log.Logger {
	return log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile)
}
