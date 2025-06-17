package routing

import (
	"encoding/json"
	"google.golang.org/protobuf/types/known/timestamppb"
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

type RoutingPointBuilding struct {
	Lon   float64 `json:"lon"`
	Lat   float64 `json:"lat"`
	Short string  `json:"short"`
}

type Coordinate struct {
	Lon float64 `json:"lon"`
	Lat float64 `json:"lat"`
}
type RoutingRequest struct {
	Start     RoutingPointBuilding  `json:"start"`
	End       RoutingPointBuilding  `json:"end"`
	Timestamp timestamppb.Timestamp `json:"timestamp"`
	//string with following scheme: departure,arrival,departure,arrival
	BvgJourneys string `json:"bvgJourneys"`
	GoodWeather bool   `json:"goodWeather"`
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

	//log.Println("Builing received:", data[0].Short)
	//log.Printf("Received routing request from %s to %s", data.Start.Short, data.End.Short)

	//TODO forward
	//forwardMappingToDB(&data)

}
