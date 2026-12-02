package main

import (
	"maps"
	"slices"
	"testing"
)

func TestHello(t *testing.T) {
    got := hello()
    expected := "hello"
    
    if got != expected {
        t.Errorf("hello not returning hello")
    }
}

func TestFindMostCommon(t *testing.T) {
    numbers := []int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}
    got := findMostCommon(numbers, 3)
    
    expected := map[int]int {
        43: 5,
        57: 6,
        76: 4,
    }
    
    if (!maps.Equal(got, expected)) {
        t.Errorf("Find Most Common not finding the most common correctly. Got %v", got)
    }
}

func TestMultiplyTotal(t *testing.T) {
    numbers := map[int]int {
        43: 5,
        57: 6,
        76: 4,
    }
    
    got := multiplyTotal(numbers)
    expected := 186276
    
    if (got != expected) {
        t.Errorf("Got unexpected total: %v , expected %v", got, expected)
    }
}

func TestReadInput(t *testing.T) {
    file := "test.txt"
    got := readInput(file)
    expected := []int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}
    
    if (!slices.Equal(got, expected)) {
        t.Errorf("Got unexpected input: %v , expected %v", got, expected)
    }
}
