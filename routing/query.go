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

type Coordinate struct {
	Lon float64 `json:"lon"`
	Lat float64 `json:"lat"`
}

type Path struct {
	Coordinate []Coordinate
}

type Route struct {
	Path_segments []Path
	Total_length  float64
	Duration      float64
}

type RoutingRequestFromFrontend struct {
	Start     Building              `json:"Start"`
	End       Building              `json:"End"`
	Timestamp timestamppb.Timestamp `json:"timestamp"`
}

type RoutingRequest struct {
	RoutingRequestFromFrontend RoutingRequestFromFrontend `json:""`
	//string with following scheme: departure,arrival,departure,arrival
	BvgStart     string `json:"bvg_start"`
	BvgEnd       string `json:"bvg_end"`
	BvgJourneys  string `json:"bvgJourneys"`
	WeatherIndex int32  `json:"weatherIndex"`
}

type RoutingResponse struct {
	pedestrianRoute      []Route
	publicTransportRoute Route
}

type NFastestRoutingResponse struct {
	Routes []Route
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

type RoutingPointBuilding struct {
	Lon   float64 `json:"lon"`
	Lat   float64 `json:"lat"`
	Short string  `json:"short"`
}

*/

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

	log.Println("Routing POST detected")
	//Decode JSON
	var data RoutingRequestFromFrontend
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		log.Println("error decoding:", err)
		http.Error(w, "error parsing", http.StatusBadRequest)
		return
	}

	log.Printf("Received routing request from %s to %s", data.Start.Short, data.End.Short)

	// Dummy Data
	//res := dummyData()

	//Backend request
	req := RoutingRequest{
		RoutingRequestFromFrontend: data,
		WeatherIndex:               1,
	}

	res := forwardRoutingToDB(&req)
	//Log request data
	logReq, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	log.Println("Received routing request from client: \n" + string(logReq))

	//No route -> Error
	if len(res.PedestrianRoute) == 0 || len(res.PedestrianRoute[0].PathSegments.Coordinates) == 0 {
		http.Error(w, "No route found", http.StatusInternalServerError)
		log.Println("No route found")
		return
	}

	var coordinates []Coordinate

	//Parse db response to struct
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

	//Send JSON response
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(coordinates)
	if err != nil {
		log.Println("error encoding response:", err)
		http.Error(w, "error encoding response", http.StatusInternalServerError)
		return
	}

	//Log JSON Response
	logRes, err := json.MarshalIndent(coordinates, "", "  ")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	log.Println("Sent Route to Client: \n" + string(logRes))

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
		Start:          parseStringToBuilding(data.RoutingRequestFromFrontend.Start.Short),
		End:            parseStringToBuilding(data.RoutingRequestFromFrontend.End.Short),
		Timestamp:      &data.RoutingRequestFromFrontend.Timestamp,
		BvgStart:       BvgStart,
		BvgEnd:         BvgEnd,
		BvgJourneys:    parseBvgJourneyToString(data),
		WeatherPenalty: preprocessWeather(&data.RoutingRequestFromFrontend.Timestamp),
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
	start := api.Location{Latitude: data.RoutingRequestFromFrontend.Start.Lat, Longitude: data.RoutingRequestFromFrontend.Start.Lon}
	BvgStart = api.GetLocationNearby(start)
	startStationId := api.GetStationIdByName(BvgStart)
	startStationIdInt, _ := strconv.Atoi(startStationId)
	log.Printf("start station: %s %s", BvgStart, startStationId)

	//finds nearby station from end and gets the station´s id necessary for journey call
	end := api.Location{Latitude: data.RoutingRequestFromFrontend.End.Lat, Longitude: data.RoutingRequestFromFrontend.End.Lon}
	BvgEnd = api.GetLocationNearby(end)
	endStationId := api.GetStationIdByName(BvgEnd)
	endStationIdInt, _ := strconv.Atoi(endStationId)
	log.Printf("end station: %s %s", BvgEnd, endStationId)

	request := api.ClientRequest{From: startStationIdInt, To: endStationIdInt, Time: data.RoutingRequestFromFrontend.Timestamp.String()}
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

func dummyData() routingpb.RoutingResponse {
	data := routingpb.RoutingResponse{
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
	return data
}

/*Mock example
curl -X POST http://localhost:8085/routing \
-H "Content-Type: application/json" \
-d '{
  "Start": {
    "id": "Hauptgebäude",
    "adress": {
      "street": "Straße des 17. Juni",
      "number": 135,
      "postcode": 10623
    },
    "coordinates": {
      "lon": 13.3262,
      "lat": 52.5125
    },
    "short": "H"
  },
  "End": {
    "id": "Elektrotechnik Neubau",
    "adress": {
      "street": "Straße des 17. Juni",
      "number": 135,
      "postcode": 10623
    },
    "coordinates": {
      "lon": 13.3262,
      "lat": 52.5125
    },
    "short": "E-N"
  },
  "timestamp": {
    "seconds": 1095379199,
    "nanos": 750000000
  }
}'


im oberen kann folgendes weggelassen werden:
  "bvgJourneys": "departure1,arrival1,departure2,arrival2",
  "goodWeather": true
*/
