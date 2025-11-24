package main

func hello(a int, b int) (int, float32) {
	sum := a + b
	// div := float32(a) / float32(b)
	var div float32 = float32(a) / float32(b)
	return sum, div
}

func main() {
	p, q := hello(20, 10)
	println(p, q)
}
