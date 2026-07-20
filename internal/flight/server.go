package flight

import (
	"context"
	"errors"

	"flightapi/internal/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Server implements pb.FlightServiceServer, delegating to the Repository.
type Server struct {
	pb.UnimplementedFlightServiceServer
	repo Repository
}

func NewServer(repo Repository) *Server {
	return &Server{repo: repo}
}

func (s *Server) GetAirport(ctx context.Context, req *pb.GetAirportRequest) (*pb.GetAirportResponse, error) {
	a, err := s.repo.GetAirport(ctx, req.GetCode())
	if errors.Is(err, ErrNotFound) {
		return nil, status.Error(codes.NotFound, "airport not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.GetAirportResponse{Airport: airportToProto(a)}, nil
}

func (s *Server) GetFlight(ctx context.Context, req *pb.GetFlightRequest) (*pb.GetFlightResponse, error) {
	f, err := s.repo.GetFlight(ctx, req.GetId())
	if errors.Is(err, ErrNotFound) {
		return nil, status.Error(codes.NotFound, "flight not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.GetFlightResponse{Flight: flightToProto(*f)}, nil
}

func (s *Server) ListFlights(ctx context.Context, req *pb.ListFlightsRequest) (*pb.ListFlightsResponse, error) {
	// Reject an empty filter rather than returning the whole table.
	if req.GetFrom() == "" && req.GetTo() == "" {
		return nil, status.Error(codes.InvalidArgument, "at least one of 'from' or 'to' is required")
	}

	list, err := s.repo.ListFlights(ctx, FlightFilter{From: req.GetFrom(), To: req.GetTo()})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.ListFlightsResponse{Flights: flightsToProto(list)}, nil
}

func (s *Server) ListDepartures(ctx context.Context, req *pb.ListDeparturesRequest) (*pb.ListDeparturesResponse, error) {
	list, err := s.repo.ListDepartures(ctx, req.GetCode())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.ListDeparturesResponse{Flights: flightsToProto(list)}, nil
}

func (s *Server) ListArrivals(ctx context.Context, req *pb.ListArrivalsRequest) (*pb.ListArrivalsResponse, error) {
	list, err := s.repo.ListArrivals(ctx, req.GetCode())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.ListArrivalsResponse{Flights: flightsToProto(list)}, nil
}

func airportToProto(a *Airport) *pb.Airport {
	if a == nil {
		return nil
	}
	return &pb.Airport{Code: a.Code, Name: a.Name, City: a.City, Country: a.Country}
}

func flightToProto(f Flight) *pb.Flight {
	return &pb.Flight{
		Id:        f.ID,
		FromCode:  f.FromCode,
		ToCode:    f.ToCode,
		Airline:   f.Airline,
		Departure: timestamppb.New(f.Departure),
		Arrival:   timestamppb.New(f.Arrival),
		Price:     f.Price,
	}
}

func flightsToProto(fs []Flight) []*pb.Flight {
	out := make([]*pb.Flight, len(fs))
	for i, f := range fs {
		out[i] = flightToProto(f)
	}
	return out
}
