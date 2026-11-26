package userservice

import (
	"context"
	"fmt"

	"connectrpc.com/connect/v2"

	"my-rpc-app/auth"
	"my-rpc-app/ent"
	entuser "my-rpc-app/ent/user"
	userv1 "my-rpc-app/gen/user/v1"
	"my-rpc-app/pkg/helpers"
	"my-rpc-app/pkg/validators"
)

const maxProfileImageBytes = 5 * 1024 * 1024 // 5MB

func (s *UserService) CreateUser(
	ctx context.Context,
	req *userv1.CreateUserRequest,
) (*userv1.User, error) {
	// 1. Admin-only guard
	if err := auth.RequireAdmin(ctx); err != nil {
		return nil, err
	}
	// 2. Basic input validation
	if req == nil || req.Email == "" || req.FirstName == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument,
			fmt.Errorf("first_name and email are required").Error())
	}
	if req.Role == userv1.UserRole_CUSTOMER {
		return nil, connect.NewError(connect.CodeInvalidArgument,
			fmt.Errorf("CUSTOMER accounts can only be created via Google Sign-In").Error())
	}
	// Validate optional profile image before writing to DB
	if req.Profile != nil {
		if len(req.Profile.ImageBytes) == 0 || len(req.Profile.ImageBytes) > maxProfileImageBytes {
			return nil, connect.NewError(connect.CodeInvalidArgument,
				fmt.Errorf("profile image must be between 1 byte and 5MB").Error())
		}
	}
	entRole, err := helpers.ProtoRoleToEntRole(req.Role)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error())
	}

	// 3. Hash password
	hashedpassword, err := validatedHashedPassword(req.Password);
	if err!=nil {
		return nil, err;
	}
	normalizedPhone, err := validators.ValidatePhone(req.Phone)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error())
	}
	u, err := s.store.User.Create().
		SetFirstName(req.FirstName).
		SetLastName(req.LastName).
		SetEmail(req.Email).
		SetPhone(normalizedPhone). // Always stored as "+91..."
		SetRole(entRole).
		SetPasswordHash(string(hashedpassword)).
		SetAuthProvider(entuser.AuthProviderLOCAL).
		Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, connect.NewError(connect.CodeAlreadyExists,
				fmt.Errorf("user with this email or phone already exists").Error())
		}
		return nil, connect.NewError(connect.CodeInternal,
			fmt.Errorf("error creating user: %w", err).Error())
	}
	// 5. Upload optional profile picture to Neon Object Storage
	if req.Profile != nil && s.bucket != nil {
		imageURL, err := s.bucket.UploadProfileImage(
			ctx,
			fmt.Sprint(u.ID),
			req.Profile.ImageBytes,
			req.Profile.ContentType,
		)
		if err != nil {
			return nil, connect.NewError(connect.CodeInternal,
				fmt.Errorf("user created, but profile image upload failed: %w", err).Error())
		}
		u, err = u.Update().
			SetProfilePictureURL(imageURL).
			Save(ctx)
		if err != nil {
			return nil, connect.NewError(connect.CodeInternal,
				fmt.Errorf("failed saving profile url: %w", err).Error())
		}
	}
	return toProtoUser(u), nil
}
