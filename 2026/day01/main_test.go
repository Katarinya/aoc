package main

import (
	"reflect"
	"slices"
	"testing"
)

func TestBucketByFrequency(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  [][]int
	}{
		{
			name:  "Base Case",
			input: []int{1, 2, 2, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 5},
			want:  [][]int{nil, {1}, {2}, {3}, {4}, {5}},
		},
		{
			name:  "Collision",
			input: []int{1, 2, 2, 3, 4, 4, 5, 5, 5},
			want:  [][]int{nil, {1, 3}, {2, 4}, {5}},
		},
		{
			name:  "Same Number",
			input: []int{1, 1, 1, 1},
			want:  [][]int{nil, nil, nil, nil, {1}},
		},
		{
			name:  "Out of Order",
			input: []int{8, 2, 2, 5, 5, 5, 9, 67, 37, 37, 37, 2, 2, 2},
			want:  [][]int{nil, {8, 9, 67}, nil, {5, 37}, nil, {2}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := bucketByFrequency(tt.input)
			for _, bucket := range got {
				slices.Sort(bucket)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("bucketByFrequency(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestMultiplyTopK(t *testing.T) {
	tests := []struct {
		name  string
		input [][]int
		k     int
		want  int
	}{
		{
			name:  "Base Case",
			input: [][]int{nil, {1}, {2}, {3}, {4}, {5}},
			k:     3,
			want:  60,
		},
		{
			name:  "Collision",
			input: [][]int{nil, {1, 3}, {2, 4}, {5}},
			k:     3,
			want:  40,
		},
		{
			name:  "Skipped Buckets",
			input: [][]int{nil, {8, 9, 67}, nil, {5, 37}, nil, {2}},
			k:     3,
			want:  370,
		},
		{
			name:  "Skipped Buckets - K = 4",
			input: [][]int{nil, {8, 9, 67}, nil, {5, 10, 37}, nil, {2}},
			k:     4,
			want:  3700,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := multiplyTopK(tt.input, tt.k)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("multiplyTopK(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestMultiplyBottomK(t *testing.T) {
	tests := []struct {
		name  string
		input [][]int
		k     int
		want  int
	}{
		{
			name:  "Base Case",
			input: [][]int{nil, {1}, {2}, {3}, {4}, {5}},
			k:     3,
			want:  6,
		},
		{
			name:  "Collision",
			input: [][]int{nil, {3}, {2, 4}, {5, 9}},
			k:     3,
			want:  24,
		},
		{
			name:  "Skipped Buckets",
			input: [][]int{nil, {8}, nil, {5, 10}, nil, {2}},
			k:     3,
			want:  400,
		},
		{
			name:  "Skipped Buckets - K = 4",
			input: [][]int{nil, {8, 9, 67}, nil, {2}, {5, 10, 37}, nil, {2}},
			k:     4,
			want:  9648,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := multiplyBottomK(tt.input, tt.k)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("multiplyBottomK(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
