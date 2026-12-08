package config

import "testing"

func TestLoadUsesCloudRunPortAndDefaultFrontend(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("PORT", "9090")
	t.Setenv("FRONTEND_ORIGIN", "")

	got := Load()
	if got.HTTPAddress != ":9090" {
		t.Fatalf("HTTPAddress = %q, want %q", got.HTTPAddress, ":9090")
	}
	if got.FrontendOrigin != "http://localhost:5173" {
		t.Fatalf("FrontendOrigin = %q, want localhost default", got.FrontendOrigin)
	}
}

func TestLoadHonorsExplicitAddressAndOrigin(t *testing.T) {
	t.Setenv("HTTP_ADDR", "127.0.0.1:8081")
	t.Setenv("PORT", "9090")
	t.Setenv("FRONTEND_ORIGIN", "https://shop.example")

	got := Load()
	if got.HTTPAddress != "127.0.0.1:8081" {
		t.Fatalf("HTTPAddress = %q, want explicit address", got.HTTPAddress)
	}
	if got.FrontendOrigin != "https://shop.example" {
		t.Fatalf("FrontendOrigin = %q, want configured origin", got.FrontendOrigin)
	}
}
