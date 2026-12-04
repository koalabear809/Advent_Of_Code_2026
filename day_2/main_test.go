package main

import (
	"testing"
)

func TestRoygbv(t *testing.T) {
	input := "roygbv"

	got := calcDistance(input)
	expected := 11

	if (got != expected) {
		t.Errorf("Incorrect distance for %v. Expected %v, got %v", input, expected, got)
	}
}

func TestVbgyor(t *testing.T) {
	input := "vbgyor"

	got := calcDistance(input)
	expected := 30

	if (got != expected) {
		t.Errorf("Incorrect distance for %v. Expected %v, got %v", input, expected, got)
	}
}

func TestVvvvvv(t *testing.T) {
	input := "vvvvvv"

	got := calcDistance(input)
	expected := 35

	if (got != expected) {
		t.Errorf("Incorrect distance for %v. Expected %v, got %v", input, expected, got)
	}
}
