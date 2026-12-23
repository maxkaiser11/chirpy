package auth_test

import (
	"testing"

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
