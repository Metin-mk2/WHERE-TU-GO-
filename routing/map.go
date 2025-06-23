package routing

import (
	routingpb "api_handler/proto/routing/github.com/PP3S-SS25/api_handler/proto/routing"
	"encoding/json"
	"fmt"
	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
	"log"
	"net/http"
	"time"
)

type BuidlingScheme []struct {
	Building
}

type Building struct {
	ID          string `json:"id"`
	Adress      `json:"adress"`
	Coordinates `json:"coordinates"`
	Short       string `json:"short"`
}

type Adress struct {
	Street   string `json:"street"`
	Number   int    `json:"number"`
	Postcode int    `json:"postcode"`
}

type Coordinates struct {
	Lon float64 `json:"lon"`
	Lat float64 `json:"lat"`
}

func GetBuildings(w http.ResponseWriter, r *http.Request) {
	//Only allow POST requests
	if r.Method != http.MethodGet {
		http.Error(w, "only GET allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Println("GET erkannt")

	//Request buildings from DB service
	//buildings := forwardGetBuildingsToDB().Buildings

	buildings := DummyData()

	//Format struct to JSON
	output, _ := json.MarshalIndent(buildings, "", "  ")
	w.Write(output)

	fmt.Println("JSON Response GetBuildings: ", string(output))
}

func DummyData() BuidlingScheme {
	var buildings BuidlingScheme = []struct {
		Building
	}{
		{
			Building{
				ID: "TU",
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
		},
		{
			Building{
				ID: "EN_ID",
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
				Short: "Elektrotechnik Neubau",
			},
		},
	}
	return buildings
}

func forwardGetBuildingsToDB() *routingpb.AllBuildingsResponse {
	log.Println("preparing grpc connection...")

	//TODO env, for Login/Register too
	target := "db_lord-overlord:8080"

	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return &routingpb.AllBuildingsResponse{}
	}
	defer func(conn *grpc.ClientConn) {
		err := conn.Close()
		if err != nil {
			log.Println("error closing the connection:", err)
		}
	}(conn)

	client := routingpb.NewRoutingServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := client.GetAllBuildings(ctx, &emptypb.Empty{})
	if err != nil {
		log.Println("Error from server", err)
		return &routingpb.AllBuildingsResponse{}
	}
	log.Printf("n fastest routes request successful, server response: %v", res)
	return res
}
