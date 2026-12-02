package main

import (
	"bytes"
	"os"
	"testing"
)

// TestGeneratedIsCurrent fails when data_gen.go no longer matches the
// documents in spec/.
func TestGeneratedIsCurrent(t *testing.T) {
	want, err := build("spec")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../data_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("data_gen.go is stale: run go generate ./internal/aria")
	}
}
