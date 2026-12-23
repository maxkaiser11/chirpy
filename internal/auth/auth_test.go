package auth_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/maxkaiser11/chirpy/internal/auth"
)

func TestHashPassword(t *testing.T) {
	const password = "password123"

	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		password  string
		hash      string
		wantMatch bool
		wantErr   bool
	}{
		// TODO: Add test cases.
		{name: "correct password", password: "password123", hash: hash, wantMatch: true},
		{name: "wrong password", password: "hahahahahah", hash: hash},
		{name: "empty password", password: "", hash: hash},
		{name: "malformed hash", password: password, hash: "not-a-hash", wantErr: true},
		{name: "empty hash", password: password, hash: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match, err := auth.CheckPasswordHash(tt.password, tt.hash)
			if (err != nil) != tt.wantErr {
				t.Fatalf("CheckPasswordHash() error = %v, wantErr %v", err, tt.wantErr)
			}
			if match != tt.wantMatch {
				t.Errorf("CheckPasswordHash() = %v, want %v", match, tt.wantMatch)
			}
		})
	}
}

func TestValidateJWT(t *testing.T) {
	const secret = "test-secret"
	userID := uuid.New()

	validToken, err := auth.MakeJWT(userID, secret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT() error = %v", err)
	}
	expiredToken, err := auth.MakeJWT(userID, secret, -time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT() error = %v", err)
	}

	tests := []struct {
		name        string
		tokenString string
		tokenSecret string
		wantUserID  uuid.UUID
		wantErr     bool
	}{
		{name: "valid token", tokenString: validToken, tokenSecret: secret, wantUserID: userID},
		{name: "expired token", tokenString: expiredToken, tokenSecret: secret, wantErr: true},
		{name: "wrong secret", tokenString: validToken, tokenSecret: "wrong-secret", wantErr: true},
		{name: "malformed token", tokenString: "not-a-token", tokenSecret: secret, wantErr: true},
		{name: "empty token", tokenString: "", tokenSecret: secret, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotUserID, err := auth.ValidateJWT(tt.tokenString, tt.tokenSecret)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateJWT() error = %v, wantErr %v", err, tt.wantErr)
			}
			if gotUserID != tt.wantUserID {
				t.Errorf("ValidateJWT() = %v, want %v", gotUserID, tt.wantUserID)
			}
		})
	}
}
