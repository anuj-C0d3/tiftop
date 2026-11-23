package userservice

import (
	"context"
	"fmt"

	"my-rpc-app/ent"
	userv1 "my-rpc-app/gen/user/v1"

	"connectrpc.com/connect/v2"
)

// Note: If you applied the proto updates from earlier, your signature
// will look like this, returning a CreateUserResponse wrapper.
const maxProfileImageBytes = 5 * 1024 * 1024 // 5MB
func (s *UserService) CreateUser(
	ctx context.Context,
	req *userv1.CreateUserRequest,
) (*userv1.User, error) {
	// Extract the payload from the Connect request
	if req == nil {
		return nil, fmt.Errorf("create user request is required")
	}
	if req.Email == "" || req.FirstName == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("Email or First name are required").Error())
	}
	if req.Profile != nil {
		if len(req.Profile.ImageBytes) == 0 || len(req.Profile.ImageBytes) > maxProfileImageBytes {
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("profile image must be between 1 byte and 5MB").Error())
		}
	}
	// 1. Map the role
	entRole, err := protoRoleToEntRole(req.Role)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error());
	}
	// 2. Save to database
	u, err := s.store.User.Create().
		SetFirstName(req.FirstName).
		SetLastName(req.LastName).
		SetEmail(req.Email).
		SetPhone(req.Phone).
		SetRole(entRole).
		Save(ctx)

	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, connect.NewError(connect.CodeAlreadyExists, fmt.Errorf("user with this email or phone already exists").Error());
		}
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("error creating user: %w", err).Error());
	}
	if req.Profile != nil {
		imageURL, err := s.bucket.UploadProfileImage(
			ctx,
			fmt.Sprint(u.ID),
			req.Profile.ImageBytes,
			req.Profile.ContentType,
		)
		if err != nil {
			// User is created, but image failed — log it or return error based on your preference
			return nil, connect.NewError(connect.CodeInternal, err.Error())
		}

		u, err = u.Update().
			SetProfilePictureURL(imageURL).
			Save(ctx)
		if err != nil {
			return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed saving profile url: %w", err).Error())
		}
	}

	// 3. Convert back to the protobuf User returned by the RPC.
	return toProtoUser(u), nil
}
