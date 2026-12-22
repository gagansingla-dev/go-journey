package main

import "fmt"

func practice_slices() {

	// slicing slices
	x := []string{"a", "b", "c", "d"}
	y := x[:2]
	z := x[1:]
	d := x[1:3]
	e := x[:]

	fmt.Println("x:", x)
	fmt.Println("y:", y)
	fmt.Println("z:", z)
	fmt.Println("d:", d)
	fmt.Println("e:", e)

	// slices with overlapping storages
	x[1] = "y"
	y[0] = "x"
	z[1] = "z"

	fmt.Println("x:", x)
	fmt.Println("y:", y)
	fmt.Println("z:", z)

	// append makes overlapping slices more confusing

	a := []string{"a", "b", "c", "d", "e", "f"}
	b := a[2:2]

	fmt.Println("a:", a)
	fmt.Println("b:", b)

	fmt.Println(cap(a), cap(b))

	b = append(b, "z")
	fmt.Println("a:", a)
	fmt.Println("b:", b)

	s := make([]string, 0, 5)
	s = append(s, "a", "b", "c", "d")
	s1 := s[:2:2]
	s2 := s[2:4:4]

	fmt.Println("The value of slice s1 is ", s1)
	fmt.Println("The capacity of s1 is ", cap(s1))
	fmt.Println("The value of slice s2 is ", s2)
	fmt.Println("The capacity of slice s2 is ", cap(s2))

}
