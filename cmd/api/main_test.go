package main

import "testing"

func TestListenAddressUsesCloudRunPort(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("PORT", "9090")
	if got := listenAddress(); got != ":9090" {
		t.Fatalf("listenAddress() = %q, want %q", got, ":9090")
	}
}

func TestListenAddressDefaultsTo8080(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("PORT", "")
	if got := listenAddress(); got != ":8080" {
		t.Fatalf("listenAddress() = %q, want %q", got, ":8080")
	}
}

func TestListenAddressHonorsHTTPAddrOverride(t *testing.T) {
	t.Setenv("HTTP_ADDR", "127.0.0.1:8081")
	t.Setenv("PORT", "9090")
	if got := listenAddress(); got != "127.0.0.1:8081" {
		t.Fatalf("listenAddress() = %q, want %q", got, "127.0.0.1:8081")
	}
}
