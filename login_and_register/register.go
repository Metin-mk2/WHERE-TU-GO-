package login_and_register

import (
	userpb "api_handler/proto/user"
	"encoding/json"
	"fmt"
	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log"
	"net/http"
	"time"
)

type RegisterData struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func UserRegister(w http.ResponseWriter, r *http.Request) {

	//Handle CORS preflight request
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	//Only allow POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	//Decode JSON
	var data RegisterData
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		log.Println("error decoding:", err)
		http.Error(w, "error parsing", http.StatusBadRequest)
		return
	}

	//Check Username Regex
	if !validRegex(data.Username) {
		log.Println("Username is invalid")
		w.Header().Set("Content-Type", "text/plain")
		http.Error(w, "Username is invalid", http.StatusBadRequest)
		return
	}

	//Check valid Email
	if !validEmail(data.Email) {
		log.Println("Email is invalid")
		w.Header().Set("Content-Type", "text/plain")
		http.Error(w, "Email is invalid", http.StatusBadRequest)
		return
	}

	//Check password length
	if len(data.Password) < 6 {
		w.Header().Set("Content-Type", "text/plain")
		http.Error(w, "Please take a password with at least 6 Characters", http.StatusBadRequest)
		return
	}

	log.Printf("got: Username=%s\n", data.Username)

	if forwardRegistrationToDB(data) {
		w.WriteHeader(http.StatusCreated)
		err := json.NewEncoder(w).Encode("Registration successful")
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
		}
	} else {
		w.WriteHeader(http.StatusExpectationFailed)
		err := json.NewEncoder(w).Encode("user already exists")
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
		}
	}

}

// return true if login was successful, else false
func forwardRegistrationToDB(registerData RegisterData) bool {
	log.Println(fmt.Sprintf("Registering username: %s , email: %s", registerData.Username, registerData.Email))

	//connection to grpc server
	target := "db_lord-overlord:8080"
	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Println("error closing the connection")
		return false
	}
	defer func(conn *grpc.ClientConn) {
		err := conn.Close()
		if err != nil {
			log.Println("error closing the connection:", err)
		}
	}(conn)

	client := userpb.NewUserServiceClient(conn)
	log.Println("Built up client connection")

	req := &userpb.RegisterRequest{
		Username: registerData.Username,
		Email:    registerData.Email,
		Password: registerData.Password,
	}
	log.Println(fmt.Sprintf("Registering username: %s , email: %s", req.Username, req.Email))

	//rpc with context and timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := client.Register(ctx, req)
	if err != nil {
		log.Println("Error from server", err)
		return false
	}
	log.Printf("registration successful, server response: %v", res)

	return true
}
