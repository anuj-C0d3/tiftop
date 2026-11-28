package helpers

import (
	"fmt"
	entuser "my-rpc-app/ent/user"
	user "my-rpc-app/gen/user/v1"
)



func ProtoRoleToEntRole(role user.UserRole) (entuser.Role, error) {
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
func EntRoleToProtoRole(role entuser.Role) user.UserRole {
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