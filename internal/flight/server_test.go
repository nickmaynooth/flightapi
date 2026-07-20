package flight

import (
	"context"
	"testing"

	"flightapi/internal/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// fakeRepo is an in-memory Repository for tests
type fakeRepo struct {
	airports map[string]Airport
}

func (f *fakeRepo) GetAirport(_ context.Context, code string) (*Airport, error) {
	a, ok := f.airports[code]
	if !ok {
		return nil, ErrNotFound
	}
	return &a, nil
}
func (f *fakeRepo) GetFlight(_ context.Context, _ int64) (*Flight, error) { return nil, ErrNotFound }
func (f *fakeRepo) ListFlights(_ context.Context, _ FlightFilter) ([]Flight, error) {
	return nil, nil
}
func (f *fakeRepo) ListDepartures(_ context.Context, _ string) ([]Flight, error) { return nil, nil }
func (f *fakeRepo) ListArrivals(_ context.Context, _ string) ([]Flight, error)   { return nil, nil }

func newTestServer() *Server {
	return NewServer(&fakeRepo{
		airports: map[string]Airport{
			"DUB": {Code: "DUB", Name: "Dublin Airport", City: "Dublin", Country: "Ireland"},
		},
	})
}

func TestGetAirport_Found(t *testing.T) {
	resp, err := newTestServer().GetAirport(context.Background(), &pb.GetAirportRequest{Code: "DUB"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := resp.GetAirport().GetCode(); got != "DUB" {
		t.Errorf("code = %q, want DUB", got)
	}
}

func TestGetAirport_NotFound(t *testing.T) {
	_, err := newTestServer().GetAirport(context.Background(), &pb.GetAirportRequest{Code: "XXX"})
	if status.Code(err) != codes.NotFound {
		t.Errorf("status = %v, want NotFound", status.Code(err))
	}
}

func TestListFlights_RequiresFilter(t *testing.T) {
	_, err := newTestServer().ListFlights(context.Background(), &pb.ListFlightsRequest{})
	if status.Code(err) != codes.InvalidArgument {
		t.Errorf("status = %v, want InvalidArgument", status.Code(err))
	}
}
