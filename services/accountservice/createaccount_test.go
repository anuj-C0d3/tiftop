package accountservice

import (
	"context"
	"testing"

	"connectrpc.com/connect/v2"
	accountv1 "my-rpc-app/gen/account/v1"
)

func TestCreateAccountValidatesRequest(t *testing.T) {
	tests := []struct {
		name string
		req  *accountv1.CreateAccountRequest
		code connect.Code
	}{
		{
			name: "nil request",
			code: connect.CodeInvalidArgument,
		},
		{
			name: "missing owner user",
			req: &accountv1.CreateAccountRequest{
				OwnerName: "Owner",
				Location:  &accountv1.Address{},
			},
			code: connect.CodeInvalidArgument,
		},
		{
			name: "blank owner name",
			req: &accountv1.CreateAccountRequest{
				OwnerUserId: 1,
				Location:    &accountv1.Address{},
			},
			code: connect.CodeInvalidArgument,
		},
		{
			name: "missing location",
			req: &accountv1.CreateAccountRequest{
				OwnerUserId: 1,
				OwnerName:   "Owner",
			},
			code: connect.CodeInvalidArgument,
		},
		{
			name: "missing database client",
			req: &accountv1.CreateAccountRequest{
				OwnerUserId: 1,
				OwnerName:   "Owner",
				Location:    &accountv1.Address{},
			},
			code: connect.CodeInternal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(nil).CreateAccount(context.Background(), tt.req)
			if err == nil {
				t.Fatal("CreateAccount() error = nil, want error")
			}
			rpcErr, ok := err.(*connect.Error)
			if !ok {
				t.Fatalf("CreateAccount() error type = %T, want *connect.Error", err)
			}
			if got := rpcErr.Code(); got != tt.code {
				t.Errorf("CreateAccount() code = %v, want %v", got, tt.code)
			}
		})
	}
}
