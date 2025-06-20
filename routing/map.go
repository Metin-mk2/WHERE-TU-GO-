package routing

import (
	"encoding/json"
	"fmt"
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

func GetBuildings(w http.ResponseWriter, r *http.Request) {
	//Only allow POST requests
	if r.Method != http.MethodGet {
		http.Error(w, "only GET allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Println("GET erkannt")
	//Decode JSON
	var buildings BuidlingScheme = []struct {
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
	}{
		{
			ID: "TUB-MAIN",
			Adress: struct {
				Street   string `json:"street"`
				Number   int    `json:"number"`
				Postcode int    `json:"postcode"`
			}{
				Street:   "Straße des 17. Juni",
				Number:   135,
				Postcode: 10623,
			},
			Coordinates: struct {
				Lon float64 `json:"lon"`
				Lat float64 `json:"lat"`
			}{
				Lon: 13.3262,
				Lat: 52.5125,
			},
			Short: "Hauptgebäude",
		},
	}

	output, _ := json.MarshalIndent(buildings, "", "  ")
	w.Write(output)
	fmt.Println(string(output))
}
