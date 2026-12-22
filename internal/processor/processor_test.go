package processor

import (
	"fmt"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func TestIsBlockedByUser(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "blocked by user",
			err:  fmt.Errorf("send failed: %w", &tgbotapi.Error{Code: 403, Message: "Forbidden: bot was blocked by the user"}),
			want: true,
		},
		{
			name: "other forbidden error",
			err:  &tgbotapi.Error{Code: 403, Message: "Forbidden: bot was kicked from the group"},
			want: false,
		},
		{
			name: "same message with another status",
			err:  &tgbotapi.Error{Code: 400, Message: "bot was blocked by the user"},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isBlockedByUser(tt.err); got != tt.want {
				t.Fatalf("isBlockedByUser() = %t, want %t", got, tt.want)
			}
		})
	}
}
