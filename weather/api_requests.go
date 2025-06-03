package weather

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
)

type WeatherData struct {
	Hourly struct {
		Time          []string  `json:"time"`
		Temperature2m []float64 `json:"temperature_2m"`
		Rain          []float64 `json:"rain"`
	} `json:"hourly"`
}

// return True if weather is good
// TODO: format time argument based on time format sent from client
func isWeatherGood(time string) (bool, error) {
	u, err := url.Parse("https://api.open-meteo.com/v1/forecast")
	if err != nil {
		log.Fatalln(err)
	}
	q := u.Query()
	q.Set("latitude", "52.52")
	q.Set("longitude", "13.41")
	q.Set("hourly", "temperature_2m,rain")
	q.Set("timezone", "Europe/Berlin") // hier unescaped
	q.Set("forecast_days", "1")
	q.Set("pretty", "true")
	u.RawQuery = q.Encode() // URL-encoded
	query := u.String()

	resp, err := http.Get(query)
	if err != nil {
		log.Fatalln(err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalln(err)
	}

	var data WeatherData
	err = json.Unmarshal(body, &data)
	if err != nil {
		panic(err)
	}

	index := -1
	for i, t := range data.Hourly.Time {
		if t == time {
			index = i
			break
		}
	}

	if index == -1 {
		fmt.Println("Zeit nicht gefunden")
		return false, nil
	}

	//No rain?
	rain := data.Hourly.Rain[index] > 2

	//Cold?
	temperature := data.Hourly.Temperature2m[index] < 0

	if rain || temperature {
		return false, nil
	} else {
		return true, nil

	}
}
