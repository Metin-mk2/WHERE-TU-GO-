package routing

import (
	routingpb "api_handler/proto/routing/github.com/PP3S-SS25/api_handler/proto/routing"
	"encoding/json"
	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
	"log"
	"net/http"
	"time"
)

type BuidlingScheme []struct {
	ID      string `json:"id"`
	Address struct {
		Street   string `json:"street"`
		Number   int    `json:"number"`
		Postcode string `json:"postcode"`
	} `json:"address"`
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
	forwardMappingToDB()
}

func forwardMappingToDB() *routingpb.AllBuildingsResponse {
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
