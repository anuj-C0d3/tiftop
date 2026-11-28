package userservice

import (
	"fmt"
	"my-rpc-app/ent"
	user "my-rpc-app/gen/user/v1"
	"my-rpc-app/pkg/helpers"
	"my-rpc-app/storage"

	"connectrpc.com/connect/v2"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	store  *ent.Client
	bucket *storage.NeonStorage
}

func New(store *ent.Client, storage *storage.NeonStorage) *UserService {
	return &UserService{
		store:  store,
		bucket: storage,
	}
}

// Convert ent.User to protobuf User
func toProtoUser(u *ent.User) *user.User {
	if u == nil {
		return nil
	}

	return &user.User{
		Id:        u.ID.String(), // Convert UUID to string
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Phone:     u.Phone,
		Email:     u.Email,
		Role:      helpers.EntRoleToProtoRole(u.Role),
		ProfilePictureUrl: u.ProfilePictureURL,
	}
}

func validatedHashedPassword(password string) ([]byte, error) {
	if len(password) < 8 || len(password) > 72 {
		return nil, connect.NewError(connect.CodeInvalidArgument,
			fmt.Errorf("password must be between 8 and 72 characters").Error())
	}
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal,
			fmt.Errorf("failed hashing password: %w", err).Error())
	}
	return hashedBytes, nil;
}
