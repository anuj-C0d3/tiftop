package userservice

import (
	"context"
	"fmt"
	"my-rpc-app/auth"
	userv1 "my-rpc-app/gen/user/v1"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *UserService) DeleteUser(ctx context.Context, req *userv1.DeleteUserRequest) (*emptypb.Empty, error){
	err := auth.RequireAdmin(ctx);
	if err!=nil {
		return nil, err;
	}
	if req == nil {
		return nil, fmt.Errorf("Delete user request cannot be null");
	}
	id, err := uuid.Parse(req.Id);
	if err!= nil{
		return nil, fmt.Errorf("user id cannot be parsed: %w", err)
	}
	usr := s.store.User.DeleteOneID(id);
	if usr != nil {
		usr.ExecX(ctx);
		return &emptypb.Empty{}, nil;
	}
	return nil, fmt.Errorf("User not found!");
}