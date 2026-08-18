package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)


func Connect() (*sql.DB, error) {
	dsn := "postgres://hikmatullo:P@ssw0rd@2027@localhost:5432/socialnetworkdb?sslmode=disable"
	
	db, err := sql.Open("pgx", dsn)
	if err != nil{
		return nil, fmt.Errorf("Ошибка открытия : %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("Ошибка подключение к DB: %w", err)
	}

	fmt.Println("Подключение к PostgreSQL успешно детка !")
	return db, nil
}