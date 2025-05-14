package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
)

func getRoot(writer http.ResponseWriter, request *http.Request) {
	fmt.Print("got / request\n")
	io.WriteString(writer, "This is the api handler\n")
	body, err := io.ReadAll(request.Body)
	if err != nil {
		panic(nil)
	} else {
		fmt.Printf("got / request, body %s \n", body)
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", getRoot)

	err := http.ListenAndServe(":3333", mux)

	if errors.Is(err, http.ErrServerClosed) {
		fmt.Println("server closed! \n")
	} else if err != nil {
		fmt.Printf("error starting server: %s \n", err)
		os.Exit(1)
	}
}
