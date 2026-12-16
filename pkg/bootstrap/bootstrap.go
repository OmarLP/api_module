package bootstrap

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func DBConnection() (*gorm.DB, error) {
	// cadena de conexion
	// dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
	// 	os.Getenv("DATABASE_HOST"),
	// 	os.Getenv("DATABASE_USER"),
	// 	os.Getenv("DATABASE_PASSWORD"),
	// 	os.Getenv("DATABASE_NAME"),
	// 	os.Getenv("DATABASE_PORT"))

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, fmt.Errorf("la variable de entorno DATABASE_URL no está definida")
	}

	// abrimos la conexion a ala base de datos
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("no se pudo conectar")
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("no se pudo obtener la instancia de la base de datos: %w", err)
	}

	// límites de conexión
	sqlDB.SetMaxOpenConns(5)
	sqlDB.SetMaxIdleConns(2)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("no se pudo hacer ping a la base de datos: %w", err)
	}

	// habilitamos el modo debug para ver las consultas SQL en la consola
	if os.Getenv("DATABASE_DEBUG") == "true" {
		db = db.Debug()
	}

	return db, nil
}

func InitLogger() *log.Logger {
	return log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile)
}
