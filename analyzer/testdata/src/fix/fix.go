package fix

func badParams(a int, // want `parameters should be either all on one line or each on its own line`
	b string) int {
	_ = b
	return a
}

func badResults() (int, // want `results should be either all on one line or each on its own line`
	error) {
	return 0, nil
}

func badCalls() {
	sum(1, // want `call arguments should be either all on one line or each on its own line`
		2, 3)

	nums := []int{1, 2}
	sumFrom(0, // want `call arguments should be either all on one line or each on its own line`
		nums...)

	sum(sum(4, // want `call arguments should be either all on one line or each on its own line` `call arguments should be either all on one line or each on its own line`
		5), 6)
}

func badClosing() int {
	return sum( // want `call arguments should be either all on one line or each on its own line`
		7,
		8)
}

func sum(xs ...int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total
}

func sumFrom(base int, xs ...int) int {
	return base + sum(xs...)
}
