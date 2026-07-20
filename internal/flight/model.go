package flight

import "time"

// Airport is a single airport record (domain type, independent of protobuf).
type Airport struct {
	Code    string
	Name    string
	City    string
	Country string
}

// Flight is a single scheduled flight between two airports.
type Flight struct {
	ID        int64
	FromCode  string
	ToCode    string
	Airline   string
	Departure time.Time
	Arrival   time.Time
	Price     float64
}

// FlightFilter carries the criteria for searching flights.
type FlightFilter struct {
	From string
	To   string
}
