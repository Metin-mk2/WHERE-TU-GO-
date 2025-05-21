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

	jsonData := bvgApiCall(clientReq)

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

func bvgApiCall(clientRequest ClientRequest) json.RawMessage {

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

	return body
}

func main() {
	//request multiplexer, controls traffic, redirects routes to correct handler function
	mux := http.NewServeMux()
	//define pattern -> / -> which handler function is called
	//currently returns response to client
	mux.HandleFunc("/bvg/fromToTime", receiveClientRequest)

	fmt.Println("Server listenes to :3333 ")
	err := http.ListenAndServe(":3333", mux)

	if errors.Is(err, http.ErrServerClosed) {
		fmt.Println("server closed! \n")
	} else if err != nil {
		fmt.Printf("error starting server: %s \n", err)
		os.Exit(1)
	}
}
