package main

import (
	"fmt"
	"math"
)

func arithmetic_op() {

	var a, b int = 10, 3
	var result int

	result = a + b

	fmt.Println("Addition is ", result)

	result = a - b

	fmt.Println("Subtraction is ", result)

	result = a * b

	fmt.Println("Muplication is ", result)

	result = a / b

	fmt.Println("Divison is ", result)

	result = a % b
	fmt.Println("Remainder is ", result)

	const p float64 = float64(22 / 7)

	fmt.Println("Pi is ", p)

	const s = "abc"
	fmt.Println("The value of a string s is ", s)

	// cannot use 256 as uint8 value in constant declaration(overflow)
	const x = 256
	fmt.Println("The value of x is ", x)

	// integer overflow
	maxInt := math.MaxInt64

	fmt.Println(maxInt + 1)

	// var smallFloat
	var smallFloat float64 = 1.0e-323
	smallFloat = smallFloat / math.MaxFloat64
	fmt.Println(smallFloat)

}
