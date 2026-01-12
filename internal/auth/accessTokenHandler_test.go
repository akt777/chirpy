package auth

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMakeAndValidateJWT(t *testing.T) {
	userId:= uuid.New()
	expiresIn := time.Duration(time.Minute)
	tokenSecret := "new-test-token-secret"
	tokenStr, err := MakeJWT(userId, tokenSecret, expiresIn)
	if err != nil {
		t.Fatalf("MakeJWT() failed: %v", err)
	}
	id, err := ValidateJWT(tokenStr, tokenSecret)
	if err != nil {
		t.Fatalf("ValidateJWT() failed: %v", err)
	}
	if userId != id {
		t.Fatalf("Expected userID: %v, got: %v", userId, id)
	}
}

func TestGetBearerToken(t *testing.T) {
	token := "Xqwy4qJBoBtM/vJEwQezIrukV9p9bUf4prE5cv8bOxtqgM0e8MKfVOMKLoLzkSww"
	
	testCases := []struct {
		name          string
		header        http.Header
		expectedToken string
		expectError   bool
	}{
		{
			name: "valid Bearer token (capitalized)",
			header: http.Header{
				"Content-Type":  {"application/json"},
				"Authorization": {"Bearer " + token},
			},
			expectedToken: token,
			expectError:   false,
		},
		{
			name: "valid bearer token (lowercase)",
			header: http.Header{
				"Content-Type":  {"application/json"},
				"Authorization": {"bearer " + token},
			},
			expectedToken: token,
			expectError:   false,
		},
		{
			name: "valid bearer token (mixed case)",
			header: http.Header{
				"Content-Type":  {"application/json"},
				"Authorization": {"beAREr " + token},
			},
			expectedToken: token,
			expectError:   false,
		},
		{
			name: "empty token after bearer",
			header: http.Header{
				"Content-Type":  {"application/json"},
				"Authorization": {"bearer "},
			},
			expectedToken: "",
			expectError:   true, 
		},
		{
			name: "missing Authorization header",
			header: http.Header{
				"Content-Type": {"application/json"},
			},
			expectedToken: "",
			expectError:   true,
		},
		{
			name: "invalid auth scheme",
			header: http.Header{
				"Content-Type":  {"application/json"},
				"Authorization": {"Basic " + token},
			},
			expectedToken: "",
			expectError:   true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			str, err := GetBearerToken(tc.header)
			
			if tc.expectError {
				if err == nil {
					t.Fatalf("Expected an error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			
			if str != tc.expectedToken {
				t.Fatalf("Expected token: %q, but got: %q", tc.expectedToken, str)
			}
		})
	}
}