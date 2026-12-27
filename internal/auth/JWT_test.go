package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestToken(t *testing.T) {

	id := uuid.New()
	tokenSecStr := "ThisisASecrectToken"
	timeDur := 1 * time.Hour

	tests := []struct {
		name           string
		userID         uuid.UUID
		tokenSecret    string
		expiresIn      time.Duration
		validateSecret string
		wantErr        bool
	}{
		{
			name:           "Normal Case",
			userID:         id,
			tokenSecret:    tokenSecStr,
			expiresIn:      timeDur,
			validateSecret: tokenSecStr,
			wantErr:        false,
		},

		{
			name:           "Expired",
			userID:         id,
			tokenSecret:    tokenSecStr,
			expiresIn:      -1 * (timeDur),
			validateSecret: tokenSecStr,
			wantErr:        true,
		},

		{
			name:           "Wrong Secret",
			userID:         id,
			tokenSecret:    tokenSecStr,
			expiresIn:      timeDur,
			validateSecret: "ThisNotYourSecrect",
			wantErr:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Make token
			tokenStr, err := MakeJWT(tt.userID, tt.tokenSecret, tt.expiresIn)
			if err != nil {
				t.Errorf("MakeJWT() cannot make JWT %v", err)
			}

			// Validate token - id
			id, err := ValidateJWT(tokenStr, tt.validateSecret)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("expected no error but got: %v", err)
				}
				if id != tt.userID {
					t.Errorf("expected %v, got %v", tt.userID, id)
				}
			}
		})
	}

}
