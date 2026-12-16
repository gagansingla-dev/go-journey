package main

import "fmt"

const x = 10

const (
	idKey   = "id"
	nameKey = "name"
)

const z = 20 * 10

var f = 20

func test() {

	var y int = x
	var z float64 = x
	var d byte = x

	fmt.Println(y, z, d)

	const g = 50

	c := 10
	c = 30
	fmt.Println(c)

	c = 40
}
