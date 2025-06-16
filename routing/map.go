package routing

import (
	api "api_handler/bvg"
	routingpb "api_handler/proto/routing/github.com/PP3S-SS25/api_handler/proto/routing"
	"api_handler/weather"
	"context"
	"encoding/json"
	"fmt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
	"log"
	"net/http"
	"strconv"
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

type Path struct {
	Id        string
	Start     Coordinate
	End       Coordinate
	Length    float64
	IsOutside bool
}

type RoutingResponse struct {
	Paths       []Path  `json:"paths"`
	TotalLength float64 `json:"totalLength"`
	Duration    float64 `json:"duration"`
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

}

func forwardRoutingToDB(data *RoutingRequest) *routingpb.NFastestRoutingResponse {

	log.Println("preparing grpc connection...")

	//TODO env, for Login/Register too
	target := "db_lord-overlord:8080"

	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return &routingpb.NFastestRoutingResponse{}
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
		Start:       parseStringToBuilding(data.Start.Short),
		End:         parseStringToBuilding(data.End.Short),
		Timestamp:   &data.Timestamp,
		BvgJourneys: parseBvgJourneyToString(data),
		GoodWeather: preprocessWeather(&data.Timestamp),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := client.NFastestRoutesDijkstra(ctx, req)
	if err != nil {
		log.Println("Error from server", err)
		return &routingpb.NFastestRoutingResponse{}
	}
	log.Printf("n fastest routes request successful, server response: %v", res)
	return res
}

func parseStringToBuilding(str string) routingpb.Building {
	val := routingpb.Building_value[str]
	return routingpb.Building(val)
}

func parseBvgJourneyToString(data *RoutingRequest) string {
	//finds nearby station from start and gets the station´s id necessary for journey call
	start := api.Location{Latitude: data.Start.Lat, Longitude: data.Start.Lon}
	startStation := api.GetLocationNearby(start)
	startStationId := api.GetStationIdByName(string(startStation))
	startStationIdInt, _ := strconv.Atoi(startStationId)
	log.Printf("start station: %s %d", string(startStation), startStationId)

	//finds nearby station from end and gets the station´s id necessary for journey call
	end := api.Location{Latitude: data.End.Lat, Longitude: data.End.Lon}
	endStation := api.GetLocationNearby(end)
	endStationId := api.GetStationIdByName(string(endStation))
	endStationIdInt, _ := strconv.Atoi(endStationId)
	log.Printf("end station: %s %d", string(endStation), endStationId)

	request := api.ClientRequest{From: startStationIdInt, To: endStationIdInt, Time: data.Timestamp.String()}
	bvgApiCall := api.BvgApiCall(request)

	processedJsonToResponseStruct := api.ProcessJsonToResponseStruct(bvgApiCall)
	log.Println(processedJsonToResponseStruct)

	if len(processedJsonToResponseStruct) < 2 {
		log.Println("not enough values in clientResponse array")
		return ""
	}
	departure1 := processedJsonToResponseStruct[0].Departure
	arrival1 := processedJsonToResponseStruct[0].Arrival
	departure2 := processedJsonToResponseStruct[1].Departure
	arrival2 := processedJsonToResponseStruct[1].Arrival

	return fmt.Sprintln(departure1, arrival1, departure2, arrival2)
}

func preprocessWeather(timestamp *timestamppb.Timestamp) bool {
	flag, _ := weather.IsWeatherGood(timestamp.String())
	return flag
}
