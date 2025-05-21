package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func getRoot(writer http.ResponseWriter, request *http.Request) {
	fmt.Fprintf(writer, "got / request\n")
	io.WriteString(writer, "This is the root handler\n")
	body, err := io.ReadAll(request.Body)
	if err != nil {
		panic(nil)
	} else {
		fmt.Printf("got / request, body %s \n", body)
	}
}

func getStopMarchbruecke(writer http.ResponseWriter, request *http.Request) {

	stop := "marchbruecke"
	query := fmt.Sprintf("https://v6.bvg.transport.rest/locations?poi=false&addresses=false&query=%s", stop)
	resp, err := http.Get(query)
	if err != nil {
		log.Fatalln(err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalln(err)
	}

	sb := string(body)
	io.WriteString(writer, sb)
}

func getMarchbrueckeDepartures(writer http.ResponseWriter, request *http.Request) {
	marchbrueckeId := 900021102
	query := fmt.Sprintf("https://v6.bvg.transport.rest/stops/%d/departures?results=2", marchbrueckeId)
	resp, err := http.Get(query)
	if err != nil {
		log.Fatalln(err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalln(err)
	}
	sb := string(body)
	io.WriteString(writer, sb)

}

func getBvgMarchbrueckeToErnstReuterPlatz(writer http.ResponseWriter, request *http.Request) {
	marchbrueckeId := 900021102
	ernstReuterPlatzId := 900023101

	query := fmt.Sprintf("https://v6.bvg.transport.rest/journeys?from=%d&to=%d&results=2", marchbrueckeId, ernstReuterPlatzId)
	resp, err := http.Get(query)
	if err != nil {
		log.Fatalln(err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalln(err)
	}
	sb := string(body)
	io.WriteString(writer, sb)

}

type ClientRequest struct {
	From int    `json:"from"`
	To   int    `json:"to"`
	Time string `json:"time"`
}

type ClientResponse struct {
	Departure string `json:"departure"`
	Arrival   string `json:"arrival"`
}

func receiveClientRequest(writer http.ResponseWriter, request *http.Request) {

	var clientReq ClientRequest

	err := json.NewDecoder(request.Body).Decode(&clientReq)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
	}

	jsonData := bvgApiCall(clientReq, writer, request)

	clientResponseStructArray := processJsonToResponseStruct(jsonData)

	err2 := json.NewEncoder(writer).Encode(clientResponseStructArray)
	if err2 != nil {
		http.Error(writer, err.Error(), http.StatusNotFound)
	}

}

func processJsonToResponseStruct(jsonData []byte) []ClientResponse {
	type Leg struct {
		PlannedDeparture string `json:"plannedDeparture"`
		PlannedArrival   string `json:"plannedArrival"`
	}

	type Journey struct {
		Legs []Leg `json:"legs"`
	}

	type ApiResponse struct {
		Journeys []Journey `json:"journeys"`
	}

	var parsed ApiResponse
	err := json.Unmarshal(jsonData, &parsed)
	if err != nil {
		return []ClientResponse{{"", ""}}
	}

	//TODO unmarshall richtig machen sodass auch die richtigen elemente im ClientResponse landen
	var clientResponses []ClientResponse
	for _, journey := range parsed.Journeys {
		if len(journey.Legs) > 0 {
			leg := journey.Legs[0]
			clientResponses = append(clientResponses, ClientResponse{
				Departure: leg.PlannedDeparture,
				Arrival:   leg.PlannedArrival,
			})
		}
	}

	return clientResponses
}

/* used to parse json
func jsonDecoder(input any, writer http.ResponseWriter, request *http.Request) any {
	var result any

	err := json.NewDecoder(request.Body).Decode(&result)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
	}
	return result
}

*/

func bvgApiCall(clientRequest ClientRequest, writer http.ResponseWriter, request *http.Request) json.RawMessage {

	/* from and to need to be parsed to their ids
	from := jsonDecoder(clientRequest.From, writer, request)
	to := jsonDecoder(clientRequest.To, writer, request)
	time := jsonDecoder(clientRequest.Time, writer, request)
	*/
	from := clientRequest.From
	to := clientRequest.To
	time := clientRequest.Time
	query := fmt.Sprintf("https://v6.bvg.transport.rest/journeys?from=%d&to=%d&departure=%s&results=2", from, to, time)

	resp, err := http.Get(query)
	if err != nil {
		log.Fatalln(err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalln(err)
	}
	//sb := string(body)
	//return sb
	return body
}

func main() {
	//request multiplexer, controls traffic, redirects routes to correct handler function
	mux := http.NewServeMux()
	//define pattern -> / -> which handler function is called
	mux.HandleFunc("/", getRoot)
	mux.HandleFunc("/bvg/stop/mar", getStopMarchbruecke)
	mux.HandleFunc("/bvg/departure/mar", getMarchbrueckeDepartures)
	mux.HandleFunc("/bvg/mar/erp", getBvgMarchbrueckeToErnstReuterPlatz)
	mux.HandleFunc("/bvg/fromToTime", receiveClientRequest)

	/*
		current handler functions contain lots of repetitive code, so lets configure more dynamic functions

		important query parameters:
		journeys?from=%d&to=%d

		journeys:
		Bus: Marchbruecke, Marchstraße, ErnstReuterPlatz, Steinplatz, Zoo/jebensstr., Zoo, hertzallee
		U2: Zoo, ErnstReuterPlatz



		independent query params:
		departure: default = now
		results: default = 3


	*/
	fmt.Println("Server listenes to :3333 ")
	err := http.ListenAndServe(":3333", mux)

	if errors.Is(err, http.ErrServerClosed) {
		fmt.Println("server closed! \n")
	} else if err != nil {
		fmt.Printf("error starting server: %s \n", err)
		os.Exit(1)
	}
}
