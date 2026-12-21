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

	a := []int32{1, 2, 3, 4, 5}
	b := []int32{1, 2, 3, 4, 5}
	//c := []string{"a", "b", "c"}
	d := []rune{'a', 'b', 'c', 'd', 'e'}

	//c := ''

	fmt.Println("Both the slices are equal or not: ", slices.Equal(a, b))
	fmt.Println("Both the slices are equal or not: ", slices.Equal(a, d))

	r := rune(65)
	fmt.Println("The character is ", r)

	// append to grow slices
	var s []int
	s = append(s, 10)

	a = append(a, 100, 200)

	n := []string{"a"}
	fmt.Println("The length of a new slice is ", len(n))
	clear(n)
	fmt.Println("The length of a new slice after clear is ", len(n))

	// slicing slices

	s1 := []string{"a", "b", "c", "d"}
	s2 := s1[:2]
	s3 := s1[1:]
	s4 := s1[:]

	fmt.Println(s2)
	fmt.Println(s3)
	fmt.Println(s4)

	s1[1] = "d"

	fmt.Println(s1)
	fmt.Println(s2)
}
