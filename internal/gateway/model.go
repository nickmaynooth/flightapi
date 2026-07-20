package gateway

import (
	"time"

	"flightapi/internal/pb"
)

// JSON response types, kept separate from the protobuf types so the REST API's
// JSON shape is ours to control.

type AirportJSON struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	City    string `json:"city"`
	Country string `json:"country"`
}

type FlightJSON struct {
	ID        int64     `json:"id"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	Airline   string    `json:"airline"`
	Departure time.Time `json:"departure"`
	Arrival   time.Time `json:"arrival"`
	Price     float64   `json:"price"`
}

type AirportSummaryJSON struct {
	Airport    AirportJSON  `json:"airport"`
	Departures []FlightJSON `json:"departures"`
	Arrivals   []FlightJSON `json:"arrivals"`
}

func airportFromProto(a *pb.Airport) AirportJSON {
	if a == nil {
		return AirportJSON{}
	}
	return AirportJSON{Code: a.GetCode(), Name: a.GetName(), City: a.GetCity(), Country: a.GetCountry()}
}

func flightFromProto(f *pb.Flight) FlightJSON {
	return FlightJSON{
		ID:        f.GetId(),
		From:      f.GetFromCode(),
		To:        f.GetToCode(),
		Airline:   f.GetAirline(),
		Departure: f.GetDeparture().AsTime(),
		Arrival:   f.GetArrival().AsTime(),
		Price:     f.GetPrice(),
	}
}

func flightsFromProto(fs []*pb.Flight) []FlightJSON {
	out := make([]FlightJSON, len(fs))
	for i, f := range fs {
		out[i] = flightFromProto(f)
	}
	return out
}
