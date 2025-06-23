package main

import (
	"api_handler/login_and_register"
	"api_handler/routing"
	"fmt"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
	"log"
	"net/http"
	"os"
)

func main() {

	godotenv.Load()
	SERVER_PORT := os.Getenv("SERVER_PORT")
	log.Println("Starting at PORT:", SERVER_PORT)

	mux := http.NewServeMux()

	mux.HandleFunc("/login", login_and_register.UserLogin)
	mux.HandleFunc("/register", login_and_register.UserRegister)
	mux.HandleFunc("/buildings", routing.GetBuildings)
	mux.HandleFunc("/routing", routing.Routing)

	//Only allows messages to be received which fulfill certain conditions
	corsOptions := cors.Options{
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Accept"},
	}

	handler := cors.New(corsOptions).Handler(mux)
	fmt.Println("Server läuft auf http://localhost:8085")
	log.Println("Webseite: http://localhost:63342/api_handler/login.html")
	log.Fatal(http.ListenAndServe(":"+SERVER_PORT, handler))
}
