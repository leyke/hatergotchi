package config

import "testing"

func TestIntEnvUsesFallbackForNonPositiveOrInvalidValues(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  int
	}{
		{name: "positive", value: "25", want: 25},
		{name: "zero", value: "0", want: 100},
		{name: "negative", value: "-1", want: 100},
		{name: "invalid", value: "many", want: 100},
		{name: "empty", value: "", want: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TEST_BATCH_SIZE", tt.value)
			if got := intEnv("TEST_BATCH_SIZE", 100); got != tt.want {
				t.Fatalf("intEnv() = %d, want %d", got, tt.want)
			}
		})
	}
}
