package gateway

import (
	"net/http"
	"strconv"

	"flightapi/internal/pb"

	"golang.org/x/sync/errgroup"
)

// Handler translates REST requests into calls on the flight service.
type Handler struct {
	client pb.FlightServiceClient
}

func NewHandler(client pb.FlightServiceClient) *Handler {
	return &Handler{client: client}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("GET /airports/{code}", h.getAirport)
	mux.HandleFunc("GET /airports/{code}/summary", h.airportSummary)
	mux.HandleFunc("GET /flights", h.searchFlights)
	mux.HandleFunc("GET /flights/{id}", h.getFlight)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) getAirport(w http.ResponseWriter, r *http.Request) {
	resp, err := h.client.GetAirport(r.Context(), &pb.GetAirportRequest{Code: r.PathValue("code")})
	if err != nil {
		writeError(w, grpcToHTTP(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, airportFromProto(resp.GetAirport()))
}

func (h *Handler) getFlight(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be an integer")
		return
	}
	resp, err := h.client.GetFlight(r.Context(), &pb.GetFlightRequest{Id: id})
	if err != nil {
		writeError(w, grpcToHTTP(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, flightFromProto(resp.GetFlight()))
}

func (h *Handler) searchFlights(w http.ResponseWriter, r *http.Request) {
	// An empty from/to is left for the flight server to reject.
	req := &pb.ListFlightsRequest{
		From: r.URL.Query().Get("from"),
		To:   r.URL.Query().Get("to"),
	}
	resp, err := h.client.ListFlights(r.Context(), req)
	if err != nil {
		writeError(w, grpcToHTTP(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, flightsFromProto(resp.GetFlights()))
}

// airportSummary fans out the three independent backend calls concurrently and
// aggregates them. errgroup returns the first error and cancels the others.
func (h *Handler) airportSummary(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	g, ctx := errgroup.WithContext(r.Context())

	var airportResp *pb.GetAirportResponse
	var depResp *pb.ListDeparturesResponse
	var arrResp *pb.ListArrivalsResponse

	g.Go(func() error {
		var err error
		airportResp, err = h.client.GetAirport(ctx, &pb.GetAirportRequest{Code: code})
		return err
	})
	g.Go(func() error {
		var err error
		depResp, err = h.client.ListDepartures(ctx, &pb.ListDeparturesRequest{Code: code})
		return err
	})
	g.Go(func() error {
		var err error
		arrResp, err = h.client.ListArrivals(ctx, &pb.ListArrivalsRequest{Code: code})
		return err
	})

	if err := g.Wait(); err != nil {
		writeError(w, grpcToHTTP(err), err.Error())
		return
	}

	writeJSON(w, http.StatusOK, AirportSummaryJSON{
		Airport:    airportFromProto(airportResp.GetAirport()),
		Departures: flightsFromProto(depResp.GetFlights()),
		Arrivals:   flightsFromProto(arrResp.GetFlights()),
	})
}
