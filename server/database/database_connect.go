package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {

	// Путь для .env считается от ЗАПУСКА В ТЕРМИНАЛЕ, а не от файла с кодом
	if err := godotenv.Load("../.env"); err != nil {
		log.Fatal("Ошибка при загрузке .env: ", err)
	}

	pg_host := os.Getenv("PG_HOST")
	pg_port := os.Getenv("PG_PORT")
	pg_database := os.Getenv("PG_DATABASE")
	pg_user := os.Getenv("PG_USER")
	pg_password := os.Getenv("PG_PASSWORD")

	databaseSourseName := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		pg_host, pg_port, pg_user, pg_password, pg_database)

	fmt.Print(os.Getenv("PG_HOST"))

	db, err := gorm.Open(postgres.Open(databaseSourseName), &gorm.Config{})
	if err != nil {
		log.Fatal("Ошибка подключения к бд: ", err)
	}

	standartModuleDbStruct, err := db.DB()
	if err != nil {
		log.Fatal("Ошибка получения *sql.DB:", err)
	}

	standartModuleDbStruct.SetMaxOpenConns(25)
	standartModuleDbStruct.SetMaxIdleConns(10)
	standartModuleDbStruct.SetConnMaxLifetime(5 * time.Minute)

	DB = db
}
