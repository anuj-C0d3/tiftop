package userservice

import (
	"context"
	"fmt"
	"my-rpc-app/auth"
	userv1 "my-rpc-app/gen/user/v1"
	"my-rpc-app/pkg/validators"

	"connectrpc.com/connect/v2"
	"github.com/google/uuid"
)

func (s *UserService) UpdateUser(ctx context.Context, req *userv1.UpdateUserRequest) (*userv1.User, error) {
	if req == nil && req.Id == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("User id or request cannot be empty").Error())
	}
	err := auth.AuthorizeUserAccess(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	hasUpdates := false
	usrId, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, err
	}
	u := s.store.User.UpdateOneID(usrId)
	if req.FirstName != nil && *req.FirstName != "" {
		u.SetFirstName(*req.FirstName)
		hasUpdates = true
	}
	if req.LastName != nil && *req.LastName != "" {
		u.SetLastName(*req.LastName)
		hasUpdates = true
	}
	if req.Phone != nil && *req.Phone != "" {
		normalisedPhone, err := validators.ValidatePhone(*req.Phone)
		if err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err.Error())
		}
		u.SetPhone(normalisedPhone)
	}
	if req.Password != nil && *req.Password != "" {
		hashedpassword, err := validatedHashedPassword(*req.Password)
		if err != nil {
			return nil, err
		}
		u.SetPasswordHash(string(hashedpassword))
		hasUpdates = true
	}
	if req.Profile != nil {
		if len(req.Profile.ImageBytes) == 0 || len(req.Profile.ImageBytes) > maxProfileImageBytes {
			return nil, connect.NewError(connect.CodeInvalidArgument,
				fmt.Errorf("profile image must be between 1 byte and 5MB").Error())
		}
		if s.bucket != nil {
			imageURL, err := s.bucket.UploadProfileImage(
				ctx,
				fmt.Sprint(usrId),
				req.Profile.ImageBytes,
				req.Profile.ContentType,
			)
			if err != nil {
				return nil, connect.NewError(connect.CodeInternal,
					fmt.Errorf("user created, but profile image upload failed: %w", err).Error())
			}
			u.SetProfilePictureURL(imageURL)
			hasUpdates = true
		}
	}
	if hasUpdates {
		err = u.Exec(ctx)
		if err != nil {
			return nil, connect.Errorf(connect.CodeInternal, "Error in execution update in db")
		}
		return toProtoUser(u.SaveX(ctx)), nil
	}
	return nil, fmt.Errorf("There is nothing to update")
}
