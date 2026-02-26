package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"cloud.google.com/go/spanner"
	"github.com/example/catalog-proj/internal/services"
	productv1 "github.com/example/catalog-proj/gen/proto/product/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	ctx := context.Background()
	// Use emulator by default for local dev (see README for SPANNER_EMULATOR_HOST)
	db := "projects/test-project/instances/test-instance/databases/test-db"
	client, err := spanner.NewClient(ctx, db)
	if err != nil {
		log.Fatalf("spanner.NewClient: %v", err)
	}
	defer client.Close()

	opts := services.Options{SpannerClient: client}
	handler := services.NewProductHandler(opts)

	srv := grpc.NewServer()
	productv1.RegisterProductServiceServer(srv, handler)
	reflection.Register(srv)

	lis, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	fmt.Println("gRPC server listening on :8080")
	if err := srv.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
