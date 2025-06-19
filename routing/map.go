package routing

import (
	"encoding/json"
	"log"
	"net/http"
)

type BuidlingScheme []struct {
	ID     string `json:"id"`
	Adress struct {
		Street   string `json:"street"`
		Number   int    `json:"number"`
		Postcode int    `json:"postcode"`
	} `json:"adress"`
	Coordinates struct {
		Lon float64 `json:"lon"`
		Lat float64 `json:"lat"`
	} `json:"coordinates"`
	Short string `json:"short"`
}

func Mapping(w http.ResponseWriter, r *http.Request) {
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

	log.Println("POST erkannt")
	//Decode JSON
	var data BuidlingScheme
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		log.Println("error decoding:", err)
		http.Error(w, "error parsing", http.StatusBadRequest)
		return
	}

	log.Println("Builing received:", data[0].Short)
}
