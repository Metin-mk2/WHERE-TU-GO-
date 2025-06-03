package main

import (
	"api_handler/login_and_register"
	"fmt"
	"github.com/rs/cors"
	"log"
	"net/http"
)

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("/login", login_and_register.UserLogin)
	mux.HandleFunc("/register", login_and_register.UserRegister)

	//Only allows messages to be received which fulfill certain conditions
	corsOptions := cors.Options{
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Accept"},
	}

	handler := cors.New(corsOptions).Handler(mux)
	fmt.Println("Server läuft auf http://localhost:8080")
	log.Println("Webseite: http://localhost:63342/api_handler/login.html")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
