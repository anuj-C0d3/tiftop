package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	userv1 "my-rpc-app/gen/user/v1"
	"net/http"
	"os"
	"time"

	"connectrpc.com/authn"
	"connectrpc.com/connect/v2"
	"github.com/golang-jwt/jwt/v5"
)

const AccessTokenTTL = 15 * time.Minute;
const RefreshTokenTTL  = 30 * 24 * time.Hour;

type Claims struct{
	UserID string `json:"uid"`
	Role userv1.UserRole `json:"role"`
	jwt.RegisteredClaims
}
var publicProcedures = map[string]bool{
	"/auth.v1.AuthService/Login":           true,
	"/auth.v1.AuthService/RefreshToken":    true,
	// Future: "/auth.v1.AuthService/LoginWithGoogle": true,
}
func jwtSecret() ([]byte, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("JWT_SECRET is not set")
	}
	return []byte(secret), nil
}
func GenerateAccessToken(userID string, role userv1.UserRole) (string, error){
	secret, err := jwtSecret();
	if err !=nil {
		return "", err
	}
	claims := Claims{
		UserID: userID,
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: userID,
			Issuer: "tiftop",
			IssuedAt: jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(AccessTokenTTL)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodES256,claims)
	return token.SignedString(secret);
}
func GenerateRefreshToken() (string, string, error){
	b := make([]byte, 32);
	if _,err := rand.Read(b); err!=nil {
		return "","",err;
	}
	raw := hex.EncodeToString(b);
	return raw, HashToken(raw), nil;
}
func HashToken(raw string) string{
	sum := sha256.Sum256([]byte(raw));
	return hex.EncodeToString(sum[:]);
}

func VerifyAccessToken(tokenStr string)(*Claims, error){
	secret, err := jwtSecret()
	if err !=nil {
		return nil, err;
	}
	token, err := jwt.ParseWithClaims(tokenStr,&Claims{}, 
		func(t *jwt.Token) (any,error) {return secret, err},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer("tiftop"),
	)
	if err !=nil || !token.Valid{
		return nil, fmt.Errorf("Invalid or expired token");
	}
	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, fmt.Errorf("Invalid token claims");
	}
	return claims, nil;
}
func NewAuthMiddleware() *authn.Middleware {
	return authn.NewMiddleware(func(ctx context.Context, req *http.Request) (any, error) {
		procedure, _ := authn.InferProcedure(req.URL)
		if publicProcedures[procedure] {
			return nil, nil
		}

		tokenStr, ok := authn.BearerToken(req)
		if !ok {
			return nil, authn.Errorf("missing bearer token");
		}

		claims, err := VerifyAccessToken(tokenStr)
		if err != nil {
			return nil, authn.Errorf("unauthorized: %v", err)
		}

		return claims, nil
	})
}
func AuthorizeUserAccess(ctx context.Context, targetUserID string) error {
	claims, ok := authn.GetInfo(ctx).(*Claims)
	if !ok || claims == nil {
		return connect.NewError(connect.CodeUnauthenticated, "")
	}

	if claims.Role == userv1.UserRole_ADMIN || claims.UserID == targetUserID {
		return nil
	}

	return connect.NewError(connect.CodePermissionDenied, "")
}
func RequireAdmin(ctx context.Context) error {
	claims, ok := authn.GetInfo(ctx).(*Claims)
	if !ok || claims == nil {
		return connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("authentication required").Error())
	}
	if claims.Role != userv1.UserRole_ADMIN {
		return connect.NewError(connect.CodePermissionDenied, fmt.Errorf("admin access required").Error())
	}
	return nil
}