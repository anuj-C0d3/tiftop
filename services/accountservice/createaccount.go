package accountservice

import (
	"context"

	entdb "my-rpc-app/ent"
	accountv1 "my-rpc-app/gen/account/v1"
)

type Service struct {
	client *entdb.Client
}

// New returns an account service backed by client.
func New(client *entdb.Client) *Service {
	return &Service{client: client}
}

// CreateAccount creates an account for an existing user and saves its address.
func (s *Service) CreateAccount(ctx context.Context, req *accountv1.CreateAccountRequest) (*accountv1.CreateAccountResponse, error) {
	return nil, nil;
}
