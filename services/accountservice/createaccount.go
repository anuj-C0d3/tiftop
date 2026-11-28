package accountservice

import (
	"context"
	"encoding/binary"
	"fmt"
	"strings"

	entdb "my-rpc-app/ent"
	accountv1 "my-rpc-app/gen/account/v1"

	"connectrpc.com/connect/v2"
	"github.com/google/uuid"
)

type Service struct {
	client *entdb.Client
}

func entOwnerUUID(ownerUserID int64) (uuid.UUID, error) {
	if ownerUserID < 0 {
		return uuid.Nil, fmt.Errorf("owner user id must be a positive value")
	}

	var id uuid.UUID
	binary.BigEndian.PutUint64(id[8:], uint64(ownerUserID))
	return id, nil
}

// New returns an account service backed by client.
func New(client *entdb.Client) *Service {
	return &Service{client: client}
}

// CreateAccount creates an account for an existing user and saves its address.
func (s *Service) CreateAccount(ctx context.Context, req *accountv1.CreateAccountRequest) (*accountv1.CreateAccountResponse, error) {
	if req == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, "create account request is required")
	}
	if req.OwnerUserId <= 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, "owner user id is required")
	}
	if strings.TrimSpace(req.OwnerName) == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, "owner name is required")
	}
	if req.Location == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, "account location is required")
	}
	if s == nil || s.client == nil {
		return nil, connect.NewError(connect.CodeInternal, "database client is required")
	}

	ownerID, err := entOwnerUUID(req.OwnerUserId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error())
	}

	owner, err := s.client.User.Get(ctx, ownerID)
	if err != nil {
		if entdb.IsNotFound(err) {
			return nil, connect.NewError(connect.CodeNotFound, "owner user not found")
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Sprintf("failed to find owner user: %v", err))
	}

	location := req.Location
	account, err := s.client.Account.Create().
		SetOwner(owner).
		SetOwnerName(strings.TrimSpace(req.OwnerName)).
		SetFirstLine(location.FirstLine).
		SetSecondLine(location.SecondLine).
		SetCity(location.City).
		SetState(location.State).
		SetCountry(location.Country).
		SetCompleteAddress(location.CompleteAddress).
		SetLt(location.Lt).
		SetLg(location.Lg).
		Save(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Sprintf("failed to create account: %v", err))
	}

	return &accountv1.CreateAccountResponse{AccountId: int64(account.ID)}, nil
}
