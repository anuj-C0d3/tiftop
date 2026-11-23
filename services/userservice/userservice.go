package userservice

import (
	"fmt"
	"my-rpc-app/ent"
	entuser "my-rpc-app/ent/user"
	user "my-rpc-app/gen/user/v1"
	"my-rpc-app/storage"
)

type UserService struct {
	store *ent.Client
	bucket *storage.NeonStorage
}

func New(store *ent.Client, storage *storage.NeonStorage) *UserService {
	return &UserService{
		store: store,
		bucket: storage,
	}
}
func protoRoleToEntRole(role user.UserRole) (entuser.Role, error) {
	switch role {
	case user.UserRole_CUSTOMER:
		return entuser.RoleCUSTOMER, nil
	case user.UserRole_PARTNER:
		return entuser.RolePARTNER, nil
	case user.UserRole_RIDER:
		return entuser.RoleRIDER, nil
	case user.UserRole_ADMIN:
		return entuser.RoleADMIN, nil
	default:
		return "", fmt.Errorf("invalid user role: %v", role)
	}
}

// Map Ent Enum (string) back to Proto Enum (int).
func entRoleToProtoRole(role entuser.Role) user.UserRole {
	switch role {
	case entuser.RolePARTNER:
		return user.UserRole_PARTNER
	case entuser.RoleRIDER:
		return user.UserRole_RIDER
	case entuser.RoleADMIN:
		return user.UserRole_ADMIN
	default:
		return user.UserRole_CUSTOMER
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
		Role:      entRoleToProtoRole(u.Role),
	}
}
