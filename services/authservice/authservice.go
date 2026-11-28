package authservice

import (
	"context"
	"fmt"
	"my-rpc-app/auth"
	"my-rpc-app/ent"
	authv1 "my-rpc-app/gen/auth/v1"
	userv1 "my-rpc-app/gen/user/v1"
	"my-rpc-app/pkg/helpers"
	"time"

	"connectrpc.com/connect/v2"
)

type AuthService struct {
	store *ent.Client
}

func (s *AuthService) issueToken(ctx context.Context, u *ent.User) (*authv1.AuthResponse, error){
	userId := fmt.Sprint(u.ID);
	userRole := helpers.EntRoleToProtoRole(u.Role);
	accessToken, err := auth.GenerateAccessToken(userId, userRole);
	if err!=nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error());
	}
	rawRefresh, hashRefresh, err := auth.GenerateRefreshToken();
	_, err = s.store.RefreshToken.Create().
		SetTokenHash(hashRefresh).
		SetUserID(userId).
		SetExpiresAt(time.Now().Add(auth.RefreshTokenTTL)).
		Save(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err.Error())
	}

	return &authv1.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		User:         toProtoUser(u),
	}, nil
} 

func toProtoUser(u *ent.User) *userv1.User {
	if u == nil {
		return nil
	}

	return &userv1.User{
		Id:        u.ID.String(), // Convert UUID to string
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Phone:     u.Phone,
		Email:     u.Email,
		Role:      helpers.EntRoleToProtoRole(u.Role),
	}
}
