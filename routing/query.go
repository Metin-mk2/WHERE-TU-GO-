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

type RoutingResponse struct {
	pedestrianRoute      []Route
	publicTransportRoute Route
}

type Route struct {
	path_segments []Path
	total_length  float64
	duration      float64
}

type Path struct {
	Coordinate Coordinate
}

/*
type Path struct {
	Id        string
	Start     Coordinate
	End       Coordinate
	Length    float64
	IsOutside bool
}
type NFastestRoutingResponse struct {
	Paths       []Path  `json:"coordinates"`
	TotalLength float64 `json:"totalLength"`
	Duration    float64 `json:"duration"`
}
*/

type RoutingRequest struct {
	Start     RoutingPointBuilding  `json:"start"`
	End       RoutingPointBuilding  `json:"end"`
	Timestamp timestamppb.Timestamp `json:"timestamp"`
	//string with following scheme: departure,arrival,departure,arrival
	BvgJourneys    string `json:"bvgJourneys"`
	WeatherPenalty int32  `json:"weatherPenalty"`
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

var BvgStart string
var BvgEnd string

func Routing(w http.ResponseWriter, r *http.Request) {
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
	var data RoutingRequest
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		log.Println("error decoding:", err)
		http.Error(w, "error parsing", http.StatusBadRequest)
		return
	}

	log.Printf("Received routing request from %s to %s", data.Start.Short, data.End.Short)

	// Call gRPC service
	res := &routingpb.RoutingResponse{
		PedestrianRoute: []*routingpb.Route{
			{
				PathSegments: &routingpb.Path{
					Coordinates: []*routingpb.Coordinate{
						{Lon: "13.32636", Lat: "52.51481"},
						{Lon: "13.32637", Lat: "52.51476"},
						{Lon: "13.32640", Lat: "52.51470"},
					},
				},
				TotalLength: 150.5,
				Duration:    120.3,
			},
		},
		PublicTransportRoute: &routingpb.Route{
			PathSegments: &routingpb.Path{
				Coordinates: []*routingpb.Coordinate{
					{Lon: "13.32636", Lat: "52.51481"},
					{Lon: "13.33000", Lat: "52.51500"},
				},
			},
			TotalLength: 300.0,
			Duration:    180.0,
		},
	}

	if len(res.PedestrianRoute) == 0 || len(res.PedestrianRoute[0].PathSegments.Coordinates) == 0 {
		http.Error(w, "No route found", http.StatusInternalServerError)
		return
	}

	var coordinates []Coordinate

	// Nur über die Coordinates loopen (nur über PathSegments[0])
	for i, coord := range res.PedestrianRoute[0].PathSegments.Coordinates {
		lon, err := strconv.ParseFloat(coord.Lon, 64)
		if err != nil {
			log.Printf("Error parsing lon at index %d: %v", i, err)
			continue
		}
		lat, err := strconv.ParseFloat(coord.Lat, 64)
		if err != nil {
			log.Printf("Error parsing lat at index %d: %v", i, err)
			continue
		}
		coordinates = append(coordinates, Coordinate{
			Lon: lon,
			Lat: lat,
		})
	}

	// Antwort als JSON senden
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(coordinates)
	if err != nil {
		log.Println("error encoding response:", err)
		http.Error(w, "error encoding response", http.StatusInternalServerError)
		return
	}
}

func forwardRoutingToDB(data *RoutingRequest) *routingpb.RoutingResponse {

	log.Println("preparing grpc connection...")

	//TODO env, for Login/Register too
	target := "db_lord-overlord:8080"

	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return &routingpb.RoutingResponse{}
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
		Start:          parseStringToBuilding(data.Start.Short),
		End:            parseStringToBuilding(data.End.Short),
		Timestamp:      &data.Timestamp,
		BvgStart:       BvgStart,
		BvgEnd:         BvgEnd,
		BvgJourneys:    parseBvgJourneyToString(data),
		WeatherPenalty: preprocessWeather(&data.Timestamp),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := client.FastestRouteDijkstra(ctx, req)
	if err != nil {
		log.Println("Error from server", err)
		return &routingpb.RoutingResponse{}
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
	BvgStart = api.GetLocationNearby(start)
	startStationId := api.GetStationIdByName(BvgStart)
	startStationIdInt, _ := strconv.Atoi(startStationId)
	log.Printf("start station: %s %s", BvgStart, startStationId)

	//finds nearby station from end and gets the station´s id necessary for journey call
	end := api.Location{Latitude: data.End.Lat, Longitude: data.End.Lon}
	BvgEnd = api.GetLocationNearby(end)
	endStationId := api.GetStationIdByName(BvgEnd)
	endStationIdInt, _ := strconv.Atoi(endStationId)
	log.Printf("end station: %s %s", BvgEnd, endStationId)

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

func preprocessWeather(timestamp *timestamppb.Timestamp) int32 {
	value, _ := weather.IsWeatherGood(timestamp.String())
	return value
}
