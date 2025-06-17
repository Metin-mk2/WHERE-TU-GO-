package bvg

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

// ClientRequest From and To are IDs of a BVG station
// Time format:YYYY-MM-DDTHH:MM+2:00 (e.g. 2020-04-29T19:40:00+02:00)
type ClientRequest struct {
	From int    `json:"from"`
	To   int    `json:"to"`
	Time string `json:"time"`
}
type ClientResponse struct {
	Departure string `json:"departure"`
	Arrival   string `json:"arrival"`
}

// Location Defines Location based on latitude & longitude
type Location struct {
	Latitude  float64
	Longitude float64
}

type Station struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

func ReceiveClientRequest(writer http.ResponseWriter, request *http.Request) {

	var clientReq ClientRequest

	err := json.NewDecoder(request.Body).Decode(&clientReq)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
	}

	jsonData := BvgApiCall(clientReq)

	clientResponseStructArray := ProcessJsonToResponseStruct(jsonData)

	err2 := json.NewEncoder(writer).Encode(clientResponseStructArray)
	if err2 != nil {
		http.Error(writer, err.Error(), http.StatusNotFound)
	}

}

func ProcessJsonToResponseStruct(jsonData []byte) []ClientResponse {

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

func BvgApiCall(clientRequest ClientRequest) json.RawMessage {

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

// Gets Location and returns JSON Object with nearest BVG Station and their distance
func GetLocationNearby(location Location) string {

	type ApiResponse struct {
		Name string `json:"name"`
	}

	latitude := location.Latitude
	longitude := location.Longitude
	query := fmt.Sprintf("https://v6.bvg.transport.rest/locations/nearby?latitude=%f&longitude=%f", latitude, longitude)
	resp, err := http.Get(query)

	if err != nil {
		log.Fatalln(err)
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalln(err)
	}

	var parsed ApiResponse
	err2 := json.Unmarshal(body, &parsed)
	if err2 != nil {
		return ""
	}

	return parsed.Name
}

// TODO: Maybe filter by Location to return only one ID?
// getStationIdByName JSON Object with all BVG Stations with similar names
func GetStationIdByName(station string) string {

	query := fmt.Sprintf("https://v6.vbb.transport.rest/locations?query=%v", station)

	resp, err := http.Get(query)
	if err != nil {
		log.Fatalln("error with http request:", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalln("error with reading the response:", err)
	}

	println(string(body))

	return string(body)
}
