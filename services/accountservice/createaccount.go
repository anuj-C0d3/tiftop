package accountservice

import (
	"context"
	"fmt"
	"strings"

	"connectrpc.com/connect/v2"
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
	if req == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, "request is required")
	}
	if req.GetOwnerUserId() <= 0 || req.GetOwnerUserId() > int64(^uint(0)>>1) {
		return nil, connect.NewError(connect.CodeInvalidArgument, "owner_user_id must be a positive integer")
	}
	if strings.TrimSpace(req.GetOwnerName()) == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, "owner_name is required")
	}
	if req.GetLocation() == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, "location is required")
	}
	if s == nil || s.client == nil {
		return nil, connect.NewError(connect.CodeInternal, "account service database client is not configured")
	}

	owner, err := s.client.User.Get(ctx, int(req.GetOwnerUserId()))
	if entdb.IsNotFound(err) {
		return nil, connect.NewError(connect.CodeNotFound, "owner user was not found")
	}
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, "failed to get account owner").WithCause(fmt.Errorf("get account owner: %w", err))
	}

	location := req.GetLocation()
	created, err := s.client.Account.Create().
		SetOwnerName(strings.TrimSpace(req.GetOwnerName())).
		SetFirstLine(location.GetFirstLine()).
		SetSecondLine(location.GetSecondLine()).
		SetCity(location.GetCity()).
		SetState(location.GetState()).
		SetCountry(location.GetCountry()).
		SetCompleteAddress(location.GetCompleteAddress()).
		SetLt(location.GetLt()).
		SetLg(location.GetLg()).
		SetOwner(owner).
		Save(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, "failed to create account").WithCause(fmt.Errorf("create account: %w", err))
	}

	return &accountv1.CreateAccountResponse{AccountId: int64(created.ID)}, nil
}
