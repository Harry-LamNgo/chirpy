package auth

import (
	"strings"
	"testing"
)

func TestHashPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
	}{
		{"simple password", "01234"},
		{"long password", "VeryLongPassWord"},
		{"unicode password", "pässwörd-ünïcøde-9876"},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			hash, err := HashPassword(testCase.password)
			if err != nil {
				t.Fatalf("HashPassword() return unexpected error: %v", err)
			}

			if hash == testCase.password {
				t.Errorf("HashPassword() returned plain text")
			}

			if !strings.HasPrefix(hash, "$argon2id$") {
				t.Errorf("HashPassword() hash does not look like an Argon2id hash, %q", hash)
			}
		})
	}
}

func TestCheckPasswordHash(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wanted   bool
	}{
		{"correct password", "01234", true},
		{"wrong password", "000022225555", false},
		{"empty password", "", false},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			hash, err := HashPassword(testCase.password)
			if err != nil {
				t.Fatalf("HashPassword() returned unexpected error %v\n", err)
			}

			ok, err := CheckPasswordHash("01234", hash)
			if err != nil {
				t.Fatalf("CheckPasswordHash() Failed - %v\n", err)
			}

			if ok != testCase.wanted {
				t.Errorf("CheckPasswordHash() = %v, want %v\n", ok, testCase.wanted)
			}
		})
	}
}

func TestCheckPasswordHash_2nd(t *testing.T) {

	password1 := "correctPassword123!"
	password2 := "AnotherPassword456!"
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
			name:          "Correct password",
			password:      password1,
			hash:          hash1,
			wantErr:       false,
			matchPassword: true,
		},
		{
			name:          "Incorrect password",
			password:      "WrongPassword",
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
				t.Errorf("CheckPasswordHash() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && match != tt.matchPassword {
				t.Errorf("CheckPasswordHash() expects %v, got %v", tt.matchPassword, match)
			}
		})
	}
}
