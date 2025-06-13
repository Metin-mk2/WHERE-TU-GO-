package routing

import (
	routingpb "api_handler/proto/routing/github.com/PP3S-SS25/api_handler/proto/routing"
	"context"
	"encoding/json"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
	"log"
	"net/http"
	"time"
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

type RoutingPoint struct {
	Lon   float64 `json:"lon"`
	Lat   float64 `json:"lat"`
	Short string  `json:"short"`
}

type RoutingRequest struct {
	Start     RoutingPoint          `json:"start"`
	End       RoutingPoint          `json:"end"`
	Timestamp timestamppb.Timestamp `json:"timestamp"`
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
	//var data BuidlingScheme
	var data RoutingRequest
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		log.Println("error decoding:", err)
		http.Error(w, "error parsing", http.StatusBadRequest)
		return
	}

	//log.Println("Builing received:", data[0].Short)
	log.Printf("Received routing request from %s to %s", data.Start.Short, data.End.Short)
	forwardRoutingToDB(&data)
	//TODO bool auswerten
}

func forwardRoutingToDB(data *RoutingRequest) bool {

	log.Println("preparing grpc connection...")

	//TODO env, for Login/Register too
	target := "db_lord-overlord:8080"

	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return false
	}
	defer func(conn *grpc.ClientConn) {
		err := conn.Close()
		if err != nil {
			log.Println("error closing the connection:", err)
		}
	}(conn)

	//grpc client stub
	client := routingpb.NewRoutingServiceClient(conn)

	req := &routingpb.RoutingRequest{
		Start:     parseStringToBuilding(data.Start.Short),
		End:       parseStringToBuilding(data.End.Short),
		Timestamp: &data.Timestamp,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := client.NFastestRoutesDijkstra(ctx, req)
	if err != nil {
		log.Println("Error from server", err)
		return false
	}

	log.Printf("n fastest routes request successful, server response: %v", res)
	return true
}

func parseStringToBuilding(str string) routingpb.Building {
	val := routingpb.Building_value[str]
	return routingpb.Building(val)

}
