package solutions

import (
	"os"
	"testing"
)

func TestDay02PartA(t *testing.T) {
	input, err := os.ReadFile("../inputs/2-sample.txt")
	if err != nil {
		t.Fatalf("failed to read sample input: %v", err)
	}

	got, err := Day02PartA(string(input), true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := 16
	if got != want {
		t.Errorf("Day02PartA() = %d, want %d", got, want)
	}
}

func TestDay02PartB(t *testing.T) {
	input, err := os.ReadFile("../inputs/2-sample-2.txt")
	if err != nil {
		t.Fatalf("failed to read sample input: %v", err)
	}

	got, err := Day02PartB(string(input), true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := 32
	if got != want {
		t.Errorf("Day02PartB() = %d, want %d", got, want)
	}
}
