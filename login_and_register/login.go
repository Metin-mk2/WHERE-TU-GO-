package login_and_register

import (
	userpb "api_handler/proto/user"
	"context"
	"encoding/json"
	"fmt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log"
	"net/http"
	"regexp"
	"time"
)

// LoginData Umail is either a username or email of type string
type LoginData struct {
	Umail    string `json:"umail"`
	Password string `json:"password"`
}

func UserLogin(w http.ResponseWriter, r *http.Request) {
	//Handle CORS preflight request
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	//Only allow POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Nur POST erlaubt", http.StatusMethodNotAllowed)
		return
	}

	//Decode JSON
	var data LoginData
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		log.Println("Fehler beim Dekodieren:", err)
		http.Error(w, "Fehler beim Parsen", http.StatusBadRequest)
		return
	}

	//Check Username Regex
	if !checkUser(data.Umail) {
		log.Println("Username/Email is invalid")
		w.Header().Set("Content-Type", "text/plain")
		http.Error(w, "Username/Email is invalid", http.StatusBadRequest)
		return
	}

	//Check password length
	if len(data.Password) < 6 {
		w.Header().Set("Content-Type", "text/plain")
		http.Error(w, "Minimum size of password is 6.", http.StatusBadRequest)
		return
	}

	log.Printf("Empfangen: Umail=%s, Passwort=%s\n", data.Umail, data.Password)

	if forwardLoginToDB(data) {
		w.WriteHeader(http.StatusCreated)
		res := fmt.Sprintf("Login successful, logged in as %s!", data.Umail)
		_, err := w.Write([]byte(res))
		if err != nil {
			return
		}
	} else {
		w.WriteHeader(http.StatusExpectationFailed)
		res := fmt.Sprintf("Login failed, incorrect umail or password. If you are not registered yet, register first!")
		_, err := w.Write([]byte(res))
		if err != nil {
			return
		}
	}
}

// return true if login was successful, else false
func forwardLoginToDB(loginData LoginData) bool {
	log.Println(fmt.Sprintf("Registering username/mail: %s , password: %s", loginData.Umail, loginData.Password))

	//connection to grpc server
	target := "db_lord-overlord:8080"
	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return false
	}
	defer func(conn *grpc.ClientConn) {
		err := conn.Close()
		if err != nil {
			log.Println("Fehler beim Schließen der Verbindung:", err)
		}
	}(conn)

	//grpc client stub
	client := userpb.NewUserServiceClient(conn)

	//check whether umail is a mail by regex-ing
	isEmail, err := regexp.MatchString("@", loginData.Umail)
	if err != nil {
		return false
	}

	//fill LogInRequest with correct oneof field (username or mail)
	var req *userpb.LogInRequest
	if isEmail {
		req = &userpb.LogInRequest{
			User:     &userpb.LogInRequest_Email{Email: loginData.Umail},
			Password: loginData.Password,
		}
	} else {
		req = &userpb.LogInRequest{
			User:     &userpb.LogInRequest_Username{Username: loginData.Umail},
			Password: loginData.Password,
		}
	}

	//rpc with context and timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := client.LogIn(ctx, req)
	if err != nil {
		return false
	}

	log.Printf("LogIn erfolgreich, Serverantwort: %v", res)
	return true
}
