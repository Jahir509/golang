package main

// An anonymus function which have no name like standard function

func add(x int, y int) {
	println("The sum get from standard function: ", x+y)
}

func main() {
	add(1, 2)
	// IIFE Immidiately invoked Function Expression
	annonymusFunction := func(x int, y int) {
		println("The sum get from anonymus function: ", x+y)
	}

	annonymusFunction(5, 10)

	// IIFE Immidiately invoked Function Expression
	func(x int, y int) {
		println("The sum get from IIFE function: ", x+y)
	}(10, 20)

}

func init() {
	println("I am the init Function which will be called instantly when the function run")
}
