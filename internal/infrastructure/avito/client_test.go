package avito

import (
	"testing"

	"hatergotchi/internal/config"
)

func TestRandomProductURLReturnsConfiguredListing(t *testing.T) {
	const itemURL = "https://www.avito.ru/moskva/lichnye_veschi/item_123456789"
	client, err := New(config.AvitoConfig{ItemURL: itemURL})
	if err != nil {
		t.Fatal(err)
	}
	if got := client.RandomProductURL(); got != itemURL {
		t.Fatalf("RandomProductURL() = %q, want %q", got, itemURL)
	}
}

func TestNewRejectsInvalidItemURL(t *testing.T) {
	if _, err := New(config.AvitoConfig{}); err == nil {
		t.Fatal("New() expected an error for an empty item URL")
	}
}
