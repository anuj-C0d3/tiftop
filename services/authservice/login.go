package authservice

import (
	"context"
	"fmt"
	"my-rpc-app/ent/user"
	authv1 "my-rpc-app/gen/auth/v1"

	"connectrpc.com/connect/v2"
	"golang.org/x/crypto/bcrypt"
)

func (s *AuthService) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.AuthResponse, error){
	u, err := s.store.User.Query().
				Where(user.EmailEQ(req.Email)).Only(ctx);
	if err!=nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("Invalid email or password").Error())
	}
	// for google authentication
	if u.PasswordHash == nil {
		return nil, connect.NewError(connect.CodeFailedPrecondition, fmt.Errorf("please sign in with Google").Error())
	}
	if err := bcrypt.CompareHashAndPassword([]byte(*u.PasswordHash), []byte(req.Password)); err!=nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("invalid email or password").Error());
	}
	return s.issueToken(ctx, u)
}