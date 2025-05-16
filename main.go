package main

import (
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

func main() {
	//request multiplexer, controls traffic, redirects routes to correct handler function
	mux := http.NewServeMux()
	//define pattern -> / -> which handler function is called
	mux.HandleFunc("/", getRoot)
	mux.HandleFunc("/bvg/stop/mar", getStopMarchbruecke)
	mux.HandleFunc("/bvg/departure/mar", getMarchbrueckeDepartures)
	mux.HandleFunc("/bvg/mar/erp", getBvgMarchbrueckeToErnstReuterPlatz)

	/*
		current handler functions contain lots of repetitive code, so lets configure more dynamic functions

		important query parameters:
		journeys?from=%d&to=%d

		journeys:
		Marchbruecke to Marchstraße
		Marchbruecke to ErnstReuterPlatz

		Marchstraße to ErnstReuterPlatz
		Marchstraße to Marchbruecke

		ErnstReuterPlatz to Marchstraße
		ErnstReuterPlatz to Marchbruecke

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
