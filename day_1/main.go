package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
)

func hello() string {
    return "hello"
}

func findMostCommon(numbers []int, top int) map[int]int {
    // count instances
    found := make(map[int]int)
    for _, num := range numbers {
        found[num]++
    }
    
    // sort found by value
    sorted := slices.SortedFunc(maps.Keys(found), func(a, b int) int {
        return cmp.Compare(found[a], found[b])
    })
    
    // Return the first 3 as a slice
    result := make(map[int]int)
    slices.Reverse(sorted)
    for _, v := range sorted[:min(top, len(sorted))] {
        result[v] = found[v]
    }
    
    return result
}

func multiplyTotal(numbers map[int]int) int {
    total := 1
    for k, _ := range numbers {
        total = total * k
    }
    
    return total
}

func readInput(file string) []int {
    f, err := os.Open(file)
    if err != nil {
        log.Fatal(err)
    }
    defer f.Close()
    
    var nums []int
    scanner := bufio.NewScanner(f)
    for scanner.Scan() {
        line := scanner.Text()
        num, err := strconv.Atoi(line)
        if err != nil {
            log.Fatal(err)
        }
        
        nums = append(nums, num)
    }
    
    if err := scanner.Err(); err != nil {
        log.Fatal(err)
    }
    
    return nums
}

func main() {
    fmt.Println(multiplyTotal(findMostCommon(readInput("input.txt"), 3)))
}
