package main

import "fmt"

func test2() {

	var x [3]int
	fmt.Println("The values are ", x)

	var y = [3]int{10, 20, 30}
	fmt.Println("The values are ", y)

	// sparse array
	var z = [12]int{1, 5: 4, 6, 10: 100, 15}

	fmt.Println("The values in a sparse array are ", z)

	var a = [...]int{12, 13, 14}

	fmt.Println("The values in array a are ", a)

	fmt.Println("The length of the array is ", len(a))

}
