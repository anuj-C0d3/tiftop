package userservice

import (
	"fmt"
	userv1 "my-rpc-app/gen/user/v1"
	"my-rpc-app/maintest"
	"os"
	"testing"
	"time"

	attest "github.com/stretchr/testify/assert"
)

func TestUserService(t *testing.T) {
	fmt.Print("Test 15");
	testenv, err := maintest.GetTestEnv(t.Context())
	ctx := t.Context();
	if err != nil {
		t.Skipf("Error: %v", err)
	}
	t.Cleanup(func() {
		if err := testenv.Client.Close(); err != nil {
			t.Errorf("close test database client: %v", err)
		}
	})
	unique := time.Now().Unix();
	service := New(testenv.Client, testenv.Storage)
	imgBytes, err := os.ReadFile("testdata/sample.png");
	if err!=nil {
		t.Skipf("Error: %v", err);
	}
	res, err := service.CreateUser(ctx, &userv1.CreateUserRequest{
		FirstName: "Staging",
		LastName:  "Tester",
		Email:     fmt.Sprintf("test_%d@tiftop.dev", unique),
		Phone:     fmt.Sprintf("99%08d", unique%100000000),
		Role:      userv1.UserRole_CUSTOMER,
		Profile: &userv1.ProfilePicture{
			ImageBytes:  imgBytes,
			ContentType: "image/jpeg",
		},
	})
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}
	attest.EqualExportedValues(t, res, userv1.User{
		FirstName: "Staging",
		LastName: "Tester",
		Email:     fmt.Sprintf("test_%d@tiftop.dev", unique),
		Phone:     fmt.Sprintf("99%08d", unique%100000000),
		Role:      userv1.UserRole_CUSTOMER,
		Profile: &userv1.ProfilePicture{
			ImageBytes: imgBytes,
			ContentType: "image/jpeg",
		},
	})
	
}