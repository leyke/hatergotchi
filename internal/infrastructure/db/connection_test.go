package db

import (
	"net/url"
	"testing"

	"hatergotchi/internal/config"
)

func TestPostgresDSNEncodesCredentialsAndSupportsIPv6(t *testing.T) {
	const password = "p@ss:/?#word"
	dsn := postgresDSN(config.PostgresConfig{
		Host:     "2001:db8::1",
		Port:     "5432",
		User:     "bot user",
		Password: password,
		DBName:   "hatergotchi",
		SSLMode:  "require",
	})

	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	gotPassword, ok := parsed.User.Password()
	if !ok || gotPassword != password {
		t.Fatalf("password = %q, want %q", gotPassword, password)
	}
	if got, want := parsed.User.Username(), "bot user"; got != want {
		t.Fatalf("username = %q, want %q", got, want)
	}
	if got, want := parsed.Host, "[2001:db8::1]:5432"; got != want {
		t.Fatalf("host = %q, want %q", got, want)
	}
	if got, want := parsed.Query().Get("sslmode"), "require"; got != want {
		t.Fatalf("sslmode = %q, want %q", got, want)
	}
}
