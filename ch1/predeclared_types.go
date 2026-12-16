package main

import "fmt"

func sayHello() {
	fmt.Println("I am from another file")

	var x int = 10
	var y float64 = 30.2

	var sum1 float64 = float64(x) + y
	var sum2 int = x + int(y)

	fmt.Println(sum1, sum2)

	var a int = 10
	const b = -5

	var c int = 10.2 * 5

	fmt.Println(a + b)

	fmt.Println("The value of c is ", c)

	x, z := 30, 40

	fmt.Println("The value of z is ", z)

}
