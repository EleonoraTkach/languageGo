package identity

import (
	"context"
	"testing"
)

func TestWithUserIDAndUserIDFromContext(t *testing.T) {
	tests := []struct {
		name       string
		userID     int64
		wantUserID int64
		wantOK     bool
	}{
		{
			name:       "valid user ID",
			userID:     42,
			wantUserID: 42,
			wantOK:     true,
		},
		{
			name:   "zero user ID",
			userID: 0,
			wantOK: false,
		},
		{
			name:   "negative user ID",
			userID: -1,
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := WithUserID(context.Background(), tt.userID)

			gotUserID, gotOK := UserIDFromContext(ctx)

			if gotOK != tt.wantOK {
				t.Fatalf("ok = %v, want %v", gotOK, tt.wantOK)
			}

			if gotUserID != tt.wantUserID {
				t.Errorf(
					"userID = %d, want %d",
					gotUserID,
					tt.wantUserID,
				)
			}
		})
	}
}

func TestUserIDFromContextWithoutUserID(t *testing.T) {
	gotUserID, gotOK := UserIDFromContext(context.Background())

	if gotOK {
		t.Fatal("expected user ID to be absent")
	}

	if gotUserID != 0 {
		t.Errorf("userID = %d, want 0", gotUserID)
	}
}
