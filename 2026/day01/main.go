package main

import "fmt"

func main() {
	freqBuckets := bucketByFrequency(input)

	k := 3
	fmt.Println(multiplyTopK(freqBuckets, k))
	fmt.Println(multiplyBottomK(freqBuckets, k))
}

func bucketByFrequency(input []int) [][]int {
	// Create a map of each number's frequencies
	freqMap := make(map[int]int)

	maxCount := 0
	for _, num := range input {
		freqMap[num]++
		maxCount = max(maxCount, freqMap[num])
	}

	// Create bucket array of each frequency
	freqBuckets := make([][]int, maxCount+1)

	for num, count := range freqMap {
		freqBuckets[count] = append(freqBuckets[count], num)
	}

	return freqBuckets
}

func multiplyTopK(bucket [][]int, k int) int {
	product := 1
	for i := len(bucket) - 1; i >= 0 && k > 0; i-- {
		for _, num := range bucket[i] {
			product *= num
			k--
		}
	}
	return product
}

func multiplyBottomK(bucket [][]int, k int) int {
	product := 1
	for i := 0; i < len(bucket) && k > 0; i++ {
		for _, num := range bucket[i] {
			product *= num
			k--
		}
	}
	return product
}
