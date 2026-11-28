package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"my-rpc-app/auth"
	"my-rpc-app/ent"
	"my-rpc-app/gen/account/v1/accountv1connect"
	"my-rpc-app/gen/user/v1/userv1connect"
	"my-rpc-app/services/accountservice"
	"my-rpc-app/services/userservice"
	"my-rpc-app/storage"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	err := godotenv.Load(".env");
	if err !=nil {
		return err;
	}
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return errors.New("DATABASE_URL must be set")
	}

	client, err := ent.Open("postgres", databaseURL)
	if err != nil {
		return fmt.Errorf("open PostgreSQL connection: %w", err)
	}
	defer client.Close()

	migrationCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := client.Schema.Create(migrationCtx); err != nil {
		return fmt.Errorf("create database schema: %w", err)
	}
	neonStorage, err := storage.NewNeonStorage(context.Background());
	if err !=nil {
		return fmt.Errorf("Error in creating instance of neon storage: %w", err);
	}
	handler := newHandler(client, neonStorage);
	authMiddleware := auth.NewAuthMiddleware()
	server := &http.Server{
		Addr:              ":8080",
		Handler:           authMiddleware.Wrap(handler),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("server listening on http://localhost%s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	return nil
}

func newHandler(client *ent.Client, storage *storage.NeonStorage) (http.Handler) {
	rpcServer := connect.NewServer()
	accountv1connect.RegisterAccountServiceHandler(
		rpcServer,
		accountservice.New(client),
	)
	userv1connect.RegisterUserServiceHandler(
		rpcServer, 
		userservice.New(client, storage),
	)
	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpcServer)
	return mux
}
