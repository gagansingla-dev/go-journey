package main

import (
	"fmt"
	"slices"
)

func practice_slices() {

	var x = []int{1, 2, 3}

	fmt.Println("The elements stored in the slice are ", x)

	// slice literal

	var y = []int{1, 5: 4, 6, 10: 100, 15}

	fmt.Println("The elements in the slice literal are ", y)

	a := []int{1, 2, 3, 4, 5}
	b := []int{1, 2, 3, 4, 5}
	c := []string{"a", "b", "c"}

	fmt.Println("Both the slices are equal or not: ", slices.Equal(a, b))
}
