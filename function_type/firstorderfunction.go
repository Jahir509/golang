package main

func add(x int, y int) {
	var sum = x + y
	println(sum)
}

func subtract(x int, y int) {
	z := x - y
	println(z)
}

func returnAdd(x int, y int) int {
	return x + y
}

func returnSub(x int, y int) int {
	return y - x
}

func operation(x int, y int, op func(a int, b int) int) int {
	return op(x, y)
}

func main() {
	// operation(5, 10, add)
	// operation(10, 5, subtract)

	sum := operation(10, 20, returnAdd)
	subr := operation(20, 10, returnSub)
	println(sum)
	println(subr)
}
