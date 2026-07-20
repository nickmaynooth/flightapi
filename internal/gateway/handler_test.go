package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"flightapi/internal/pb"

	"google.golang.org/grpc"
)

// fakeClient implements pb.FlightServiceClient with canned responses.
type fakeClient struct {
	airport    *pb.Airport
	departures []*pb.Flight
	arrivals   []*pb.Flight
}

func (c *fakeClient) GetAirport(_ context.Context, _ *pb.GetAirportRequest, _ ...grpc.CallOption) (*pb.GetAirportResponse, error) {
	return &pb.GetAirportResponse{Airport: c.airport}, nil
}
func (c *fakeClient) GetFlight(_ context.Context, _ *pb.GetFlightRequest, _ ...grpc.CallOption) (*pb.GetFlightResponse, error) {
	return &pb.GetFlightResponse{}, nil
}
func (c *fakeClient) ListFlights(_ context.Context, _ *pb.ListFlightsRequest, _ ...grpc.CallOption) (*pb.ListFlightsResponse, error) {
	return &pb.ListFlightsResponse{}, nil
}
func (c *fakeClient) ListDepartures(_ context.Context, _ *pb.ListDeparturesRequest, _ ...grpc.CallOption) (*pb.ListDeparturesResponse, error) {
	return &pb.ListDeparturesResponse{Flights: c.departures}, nil
}
func (c *fakeClient) ListArrivals(_ context.Context, _ *pb.ListArrivalsRequest, _ ...grpc.CallOption) (*pb.ListArrivalsResponse, error) {
	return &pb.ListArrivalsResponse{Flights: c.arrivals}, nil
}

// TestAirportSummary checks the summary aggregates all three backend calls.
func TestAirportSummary(t *testing.T) {
	client := &fakeClient{
		airport:    &pb.Airport{Code: "DUB", Name: "Dublin Airport", City: "Dublin", Country: "Ireland"},
		departures: []*pb.Flight{{Id: 1, FromCode: "DUB", ToCode: "JFK", Airline: "Aer Lingus"}},
		arrivals:   []*pb.Flight{{Id: 5, FromCode: "LHR", ToCode: "DUB", Airline: "British Air"}},
	}
	h := NewHandler(client)

	// Route through the mux so r.PathValue("code") is populated.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/airports/DUB/summary", nil)
	h.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	var got AirportSummaryJSON
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if got.Airport.Code != "DUB" {
		t.Errorf("airport code = %q, want DUB", got.Airport.Code)
	}
	if len(got.Departures) != 1 || got.Departures[0].To != "JFK" {
		t.Errorf("departures = %+v, want 1 flight to JFK", got.Departures)
	}
	if len(got.Arrivals) != 1 || got.Arrivals[0].From != "LHR" {
		t.Errorf("arrivals = %+v, want 1 flight from LHR", got.Arrivals)
	}
}

func TestHealth(t *testing.T) {
	h := NewHandler(nil)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	h.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Body.String(); !strings.Contains(got, `"status":"ok"`) {
		t.Errorf("body = %q, want it to contain status ok", got)
	}
}
