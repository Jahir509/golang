package main

const a = 10

var p = 100

func outer() func() {
	money := 100
	age := 30

	println("Age = ", age)

	show := func() {
		money = money + a + p
		println("Money: ", money)
	}

	return show
}

func call() {
	incr1 := outer()
	incr1()
	incr1()

	incr2 := outer()
	incr2()
	incr2()
}
 
func main() {
	call()
}

func init() {
	println("This is from init function")
}
