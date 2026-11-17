package main

import (
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	entdb "my-rpc-app/ent"
	accountv1 "my-rpc-app/gen/account/v1"
	"my-rpc-app/gen/account/v1/accountv1connect"
)

func TestCreateAccountServerRequestValidatesOwnerID(t *testing.T) {
	server := httptest.NewServer(newHandler(nil))
	t.Cleanup(server.Close)

	client := newAccountClient(server)
	_, err := client.CreateAccount(context.Background(), &accountv1.CreateAccountRequest{
		OwnerName: "Test Owner",
		Location:  &accountv1.Address{},
	})
	if got := connect.CodeOf(err); got != connect.CodeInvalidArgument {
		t.Fatalf("CreateAccount() error code = %v, want %v (error: %v)", got, connect.CodeInvalidArgument, err)
	}
}

func TestCreateAccountServerRequestPersistsAccount(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL to an isolated PostgreSQL test database to run the integration test")
	}

	client, err := entdb.Open("postgres", databaseURL)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	migrationCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	err = client.Schema.Create(migrationCtx)
	cancel()
	if err != nil {
		t.Fatalf("create test schema: %v", err)
	}

	email := fmt.Sprintf("create-account-%d@example.test", time.Now().UnixNano())
	owner, err := client.User.Create().
		SetName("Test Owner").
		SetEmail(email).
		SetPhone("555-0100").
		Save(context.Background())
	if err != nil {
		t.Fatalf("create test owner: %v", err)
	}
	t.Cleanup(func() {
		if err := client.User.DeleteOneID(owner.ID).Exec(context.Background()); err != nil {
			t.Errorf("delete test owner: %v", err)
		}
	})

	server := httptest.NewServer(newHandler(client))
	t.Cleanup(server.Close)

	response, err := newAccountClient(server).CreateAccount(context.Background(), &accountv1.CreateAccountRequest{
		OwnerUserId: int64(owner.ID),
		OwnerName:   "  Test Owner  ",
		Location: &accountv1.Address{
			FirstLine:       "1 Test Street",
			City:            "Test City",
			Country:         "Test Country",
			CompleteAddress: "1 Test Street, Test City",
		},
	})
	if err != nil {
		t.Fatalf("CreateAccount() error = %v", err)
	}
	if response.GetAccountId() <= 0 {
		t.Fatalf("CreateAccount() account_id = %d, want positive ID", response.GetAccountId())
	}

	accountID := int(response.GetAccountId())
	t.Cleanup(func() {
		if err := client.Account.DeleteOneID(accountID).Exec(context.Background()); err != nil {
			t.Errorf("delete test account: %v", err)
		}
	})

	saved, err := client.Account.Get(context.Background(), accountID)
	if err != nil {
		t.Fatalf("load created account: %v", err)
	}

	if saved.OwnerName != "Test Owner" || saved.FirstLine != "1 Test Street" || saved.City != "Test City" {
		t.Errorf("saved account fields = %+v, want owner/address fields from request", saved)
	}
	savedOwner, err := saved.QueryOwner().Only(context.Background())
	if err != nil {
		t.Fatalf("load account owner: %v", err)
	}
	if savedOwner.ID != owner.ID {
		t.Errorf("saved owner ID = %d, want %d", savedOwner.ID, owner.ID)
	}
}

func newAccountClient(server *httptest.Server) accountv1connect.AccountServiceClient {
	transport := connecthttp.NewTransport(server.Client(), server.URL)
	return accountv1connect.NewAccountServiceClient(connect.NewClient(transport))
}
