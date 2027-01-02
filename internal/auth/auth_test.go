package auth

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestHashPassword(t *testing.T) {
	// creating some passwords and their hashes for testing
	password1 := "correctPassword123!"
	password2 := "anotherPassword456!"
	hash1, _ := HashPassword(password1)
	hash2, _ := HashPassword(password2)

	tests := []struct {
		name          string
		password      string
		hash          string
		wantErr       bool
		matchPassword bool
	}{
		{
			name:          "Correct Password",
			password:      password1,
			hash:          hash1,
			wantErr:       false,
			matchPassword: true,
		},
		{
			name:          "Incorrect Password",
			password:      password2,
			hash:          hash1,
			wantErr:       false,
			matchPassword: false,
		},
		{
			name:          "Password doesn't match different hash",
			password:      password1,
			hash:          hash2,
			wantErr:       false,
			matchPassword: false,
		},
		{
			name:          "Empty password",
			password:      "",
			hash:          hash1,
			wantErr:       false,
			matchPassword: false,
		},
		{
			name:          "Invalid hash",
			password:      password1,
			hash:          "invalidhash",
			wantErr:       true,
			matchPassword: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match, err := CheckPasswordHash(tt.password, tt.hash)
			if (err != nil) != tt.wantErr {
				t.Errorf("CheckPassword() error = %v, wantErr = %v", err, tt.wantErr)
			}
			if !tt.wantErr && match != tt.matchPassword {
				t.Errorf("CheckPassword() expects %v, got %v", tt.matchPassword, match)
			}
		})
	}
}

func TestValidateJWT(t *testing.T) {
	secret1 := "secret1"
	secret2 := "secret2"
	userID1, _ := uuid.NewRandom()
	userID2, _ := uuid.NewRandom()
	token1, _ := MakeJWT(userID1, secret1, 15*time.Second)
	token2, _ := MakeJWT(userID2, secret2, 1*time.Millisecond)
	tests := []struct {
		name        string
		tokenString string
		tokenSecret string
		wantUserID  uuid.UUID
		wantErr     bool
	}{
		{
			name:        "valid token",
			tokenString: token1,
			tokenSecret: secret1,
			wantUserID:  userID1,
			wantErr:     false,
		},
		{
			name:        "expired token",
			tokenString: token2,
			tokenSecret: secret2,
			wantUserID:  userID2,
			wantErr:     true,
		},
		{
			name:        "Invalid token",
			tokenString: "InvalidToken",
			tokenSecret: secret1,
			wantUserID:  userID1,
			wantErr:     true,
		},
		{
			name:        "Wrong secret",
			tokenString: token1,
			tokenSecret: secret2,
			wantUserID:  userID1,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID, err := ValidateJWT(tt.tokenString, tt.tokenSecret)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateJWT() error = %v, wantErr = %v", err, tt.wantErr)
			}
			if !tt.wantErr && userID != tt.wantUserID {
				t.Errorf("ValidateJWT() expected %v, got = %v", tt.wantUserID, userID)
			}
		})
	}
}

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name      string
		token     string
		wantToken string
		wantErr   bool
	}{
		{
			name:      "Valid token",
			token:     "Bearer validToken",
			wantToken: "validToken",
			wantErr:   false,
		},
		{
			name:      "Invalid token",
			token:     "Bearer invalid token",
			wantToken: "",
			wantErr:   true,
		},
		{
			name:      "Empty token",
			token:     "",
			wantToken: "",
			wantErr:   true,
		},
		{
			name:      "First word not Bearer",
			token:     "bearer Token",
			wantToken: "",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		headers := http.Header{}
		headers.Add("Authorization", tt.token)
		gotToken, err := GetBearerToken(headers)
		t.Run(tt.name, func(t *testing.T) {
			if (err != nil) != tt.wantErr {
				t.Errorf("GetBearerToken() error = %v, wantErr = %v", err, tt.wantErr)
			}
			if !tt.wantErr && gotToken != tt.wantToken {
				t.Errorf("GetBearerToken() expected %v, got %v", tt.wantToken, gotToken)
			}
		})
	}
}
