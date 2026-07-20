package main

import (
	"context"
	"crypto/tls"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"flightapi/internal/gateway"
	"flightapi/internal/pb"

	"google.golang.org/api/idtoken"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/credentials/oauth"
)

func main() {
	conn, err := dialBackend()
	if err != nil {
		log.Fatalf("dial flightservice: %v", err)
	}
	defer conn.Close()

	client := pb.NewFlightServiceClient(conn)
	h := gateway.NewHandler(client)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      h.Routes(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("gateway (HTTP) listening on :%s", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server: %v", err)
	}
}

// dialBackend builds the gRPC connection to the flight service.
func dialBackend() (*grpc.ClientConn, error) {
	if audience := os.Getenv("FLIGHT_SERVICE_AUDIENCE"); audience != "" {
		u, err := url.Parse(audience)
		if err != nil {
			return nil, err
		}
		// Authenticate to the private backend with a Google ID token.
		ts, err := idtoken.NewTokenSource(context.Background(), audience)
		if err != nil {
			return nil, err
		}
		log.Printf("gateway -> private backend %s (authenticated)", u.Host)
		return grpc.NewClient(u.Host+":443",
			grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{})),
			grpc.WithPerRPCCredentials(oauth.TokenSource{TokenSource: ts}),
		)
	}

	addr := os.Getenv("FLIGHT_SERVICE_ADDR")
	if addr == "" {
		addr = "localhost:50051"
	}
	log.Printf("gateway -> local backend %s (insecure)", addr)
	return grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
}
