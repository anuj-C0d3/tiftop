package authservice

import (
	"context"
	"fmt"
	"my-rpc-app/auth"
	"my-rpc-app/ent/refreshtoken"
	"my-rpc-app/ent/user"
	authv1 "my-rpc-app/gen/auth/v1"
	"time"

	"connectrpc.com/connect/v2"
	"github.com/google/uuid"
)

func (s *AuthService) RefreshToken(ctx context.Context, req *authv1.RefreshTokenRequest) (*authv1.AuthResponse, error){
	hash := auth.HashToken(req.RefreshToken)
	rt, err := s.store.RefreshToken.Query().
	               Where(
					refreshtoken.TokenHashEQ(hash),
					refreshtoken.Revoked(true),
					refreshtoken.ExpiresAtGT(time.Now()),
				   ).Only(ctx);
   if err!=nil {
	return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Invalid or expired refresh token").Error());
   }
   _,_ = rt.Update().SetRevoked(true).Save(ctx);
   userid, err :=uuid.Parse(rt.UserID);
   if err!=nil {
	return nil,err;
   }
   u, err := s.store.User.Query().
		Where(user.ID(userid)). // Adjust if your User ID is int vs string
		Only(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("user not found").Error())
	}

	return s.issueToken(ctx, u);
}