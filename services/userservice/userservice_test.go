package userservice

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"connectrpc.com/authn"
	"connectrpc.com/connect/v2"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/testing/protocmp"

	"my-rpc-app/auth"
	userv1 "my-rpc-app/gen/user/v1"
	"my-rpc-app/maintest"
)

// --- Test Helpers (Keep test setup decoupled from main.go) ---

func withClaims(ctx context.Context, userID string, role userv1.UserRole) context.Context {
	return authn.SetInfo(ctx, &auth.Claims{
		UserID: userID,
		Role:   role,
	})
}

func withAdminCtx(ctx context.Context) context.Context {
	return withClaims(ctx, "test-admin-id", userv1.UserRole_ADMIN)
}

func assertProtoEqual(t *testing.T, want, got proto.Message, ignoreFields ...protoreflect.Name) {
	t.Helper()
	opts := []cmp.Option{protocmp.Transform()}
	if len(ignoreFields) > 0 {
		opts = append(opts, protocmp.IgnoreFields(want, ignoreFields...))
	}
	if diff := cmp.Diff(want, got, opts...); diff != "" {
		t.Errorf("proto mismatch (-want +got):\n%s", diff)
	}
}

func ptr[T any](v T) *T { return &v }

// --- Test Suite ---

func TestUserService(t *testing.T) {
	ctx := t.Context()
	testenv, err := maintest.GetTestEnv(ctx)
	if err != nil {
		t.Skipf("skipping integration test: %v", err)
	}

	service := New(testenv.Client, testenv.Storage)
	adminCtx := withAdminCtx(ctx)

	imgBytes, err := os.ReadFile("testdata/sample.png")
	if err != nil {
		t.Skipf("skipping test: could not read testdata/sample.png: %v", err)
	}

	// Unique suffix so repeated runs on staging don't collide
	unique := time.Now().UnixNano() % 100000000
	baseEmail := fmt.Sprintf("partner_%d@tiftop.dev", unique)
	rawPhone := fmt.Sprintf("98%08d", unique)
	expectedPhone := "+91" + rawPhone // Normalized to E.164 by validator

	var createdUser *userv1.User

	// 1. CREATE USER (Happy Path)
	t.Run("CreateUser/Success_WithProfileImage", func(t *testing.T) {
		res, err := service.CreateUser(adminCtx, &userv1.CreateUserRequest{
			FirstName: "Staging",
			LastName:  "Partner",
			Email:     baseEmail,
			Phone:     rawPhone,
			Password:  "StrongPass123!",
			Role:      userv1.UserRole_PARTNER,
			Profile: &userv1.ProfilePicture{
				ImageBytes:  imgBytes,
				ContentType: "image/png",
			},
		})
		if err != nil {
			t.Fatalf("CreateUser failed: %v", err)
		}
		createdUser = res

		if res.Id == "" {
			t.Fatal("expected non-empty generated user ID")
		}
		if res.ProfilePictureUrl == nil || *res.ProfilePictureUrl == "" {
			t.Error("expected profile_picture_url to be populated")
		}

		want := &userv1.User{
			FirstName: "Staging",
			LastName:  "Partner",
			Email:     baseEmail,
			Phone:     expectedPhone,
			Role:      userv1.UserRole_PARTNER,
		}
		// Ignore dynamic server-generated fields
		assertProtoEqual(t, want, res, "id", "profile_picture_url")
	})

	// 2. CREATE USER (Validation & Authorization Table-Driven Tests)
	t.Run("CreateUser/ValidationsAndAuth", func(t *testing.T) {
		tests := []struct {
			name     string
			ctx      context.Context
			req      *userv1.CreateUserRequest
			wantCode connect.Code
		}{
			{
				name: "unauthenticated caller rejected",
				ctx:  ctx, // No claims
				req: &userv1.CreateUserRequest{
					FirstName: "NoAuth", Email: "noauth@tiftop.dev", Phone: "9876543210",
					Password: "StrongPass123!", Role: userv1.UserRole_RIDER,
				},
				wantCode: connect.CodeUnauthenticated,
			},
			{
				name: "non-admin caller rejected",
				ctx:  withClaims(ctx, "some-partner", userv1.UserRole_PARTNER),
				req: &userv1.CreateUserRequest{
					FirstName: "NotAdmin", Email: "notadmin@tiftop.dev", Phone: "9876543210",
					Password: "StrongPass123!", Role: userv1.UserRole_RIDER,
				},
				wantCode: connect.CodePermissionDenied,
			},
			{
				name: "customer role blocked in CreateUser",
				ctx:  adminCtx,
				req: &userv1.CreateUserRequest{
					FirstName: "Cust", Email: "cust@tiftop.dev", Phone: "9876543210",
					Password: "StrongPass123!", Role: userv1.UserRole_CUSTOMER,
				},
				wantCode: connect.CodeInvalidArgument,
			},
			{
				name: "missing required email",
				ctx:  adminCtx,
				req: &userv1.CreateUserRequest{
					FirstName: "NoEmail", Email: "", Phone: "9876543210",
					Password: "StrongPass123!", Role: userv1.UserRole_RIDER,
				},
				wantCode: connect.CodeInvalidArgument,
			},
			{
				name: "invalid phone number",
				ctx:  adminCtx,
				req: &userv1.CreateUserRequest{
					FirstName: "BadPhone", Email: "badphone@tiftop.dev", Phone: "12345",
					Password: "StrongPass123!", Role: userv1.UserRole_RIDER,
				},
				wantCode: connect.CodeInvalidArgument,
			},
			{
				name: "password too short",
				ctx:  adminCtx,
				req: &userv1.CreateUserRequest{
					FirstName: "Weak", Email: "weak@tiftop.dev", Phone: "9876543210",
					Password: "123", Role: userv1.UserRole_RIDER,
				},
				wantCode: connect.CodeInvalidArgument,
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				_, err := service.CreateUser(tc.ctx, tc.req)
				if err == nil {
					t.Fatalf("expected error %v, got nil", tc.wantCode)
				}
				if got := connect.CodeOf(err); got != tc.wantCode {
					t.Errorf("expected code %v, got %v (err: %v)", tc.wantCode, got, err)
				}
			})
		}
	})

	// 3. UPDATE USER
	t.Run("UpdateUser", func(t *testing.T) {
		if createdUser == nil {
			t.Skip("skipping UpdateUser: CreateUser did not succeed")
		}

		t.Run("other user cannot update", func(t *testing.T) {
			otherCtx := withClaims(ctx, "different-user-id", userv1.UserRole_PARTNER)
			_, err := service.UpdateUser(otherCtx, &userv1.UpdateUserRequest{
				Id:        createdUser.Id,
				FirstName: ptr("Hacker"),
			})
			if connect.CodeOf(err) != connect.CodePermissionDenied {
				t.Errorf("expected CodePermissionDenied, got %v", connect.CodeOf(err))
			}
		})

		t.Run("invalid phone rejected", func(t *testing.T) {
			selfCtx := withClaims(ctx, createdUser.Id, userv1.UserRole_PARTNER)
			_, err := service.UpdateUser(selfCtx, &userv1.UpdateUserRequest{
				Id:    createdUser.Id,
				Phone: new("000"),
			})
			if connect.CodeOf(err) != connect.CodeInvalidArgument {
				t.Errorf("expected CodeInvalidArgument, got %v", connect.CodeOf(err))
			}
		})

		t.Run("self update succeeds", func(t *testing.T) {
			selfCtx := withClaims(ctx, createdUser.Id, userv1.UserRole_PARTNER)
			updated, err := service.UpdateUser(selfCtx, &userv1.UpdateUserRequest{
				Id:        createdUser.Id,
				FirstName: ptr("UpdatedFirst"),
				LastName:  ptr("UpdatedLast"),
			})
			if err != nil {
				t.Fatalf("UpdateUser failed: %v", err)
			}

			want := &userv1.User{
				Id:        createdUser.Id,
				FirstName: "UpdatedFirst",
				LastName:  "UpdatedLast",
				Email:     baseEmail,
				Phone:     expectedPhone,
				Role:      userv1.UserRole_PARTNER,
			}
			assertProtoEqual(t, want, updated, "profile_picture_url")
		})
	})

	// 4. DELETE USER
	t.Run("DeleteUser", func(t *testing.T) {
		if createdUser == nil {
			t.Skip("skipping DeleteUser: CreateUser did not succeed")
		}

		t.Run("other user cannot delete", func(t *testing.T) {
			otherCtx := withClaims(ctx, "different-user-id", userv1.UserRole_PARTNER)
			_, err := service.DeleteUser(otherCtx, &userv1.DeleteUserRequest{
				Id: createdUser.Id,
			})
			if connect.CodeOf(err) != connect.CodePermissionDenied {
				t.Errorf("expected CodePermissionDenied, got %v", connect.CodeOf(err))
			}
		})

		t.Run("admin deletes user", func(t *testing.T) {
			_, err := service.DeleteUser(adminCtx, &userv1.DeleteUserRequest{
				Id: createdUser.Id,
			})
			if err != nil {
				t.Fatalf("DeleteUser failed: %v", err)
			}
		})
	})
}