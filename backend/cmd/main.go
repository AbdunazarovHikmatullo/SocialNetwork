package main

import (
	"fmt"
	"log"
	"net/http"

	"socialnetwork/internal/account"
	"socialnetwork/internal/database"
)



func main(){
	db ,err := database.Connect()
	if err != nil {
		log.Fatalf("Не удалось подключиться к базе данных: %v", err)
	}
	defer db.Close()

	fmt.Println("База данных подключена!")

	handler := account.NewApplication(db)
	fmt.Println("Сервер запущен на :8080", handler);
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}