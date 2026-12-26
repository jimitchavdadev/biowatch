package main

import "testing"

func TestEnvOrFallback(t *testing.T) {
	if got := envOr("BIOWATCH_UNSET_TEST_VAR", "fallback"); got != "fallback" {
		t.Fatalf("expected fallback, got %s", got)
	}
}
