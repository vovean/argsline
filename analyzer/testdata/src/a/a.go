package a

func okOneLine(a int, b string) (int, error) {
	_ = b
	return a, nil
}

func okMultiline(
	a int,
	b string,
) (
	int,
	error,
) {
	_ = b
	return a, nil
}

func okNoParens() error { return nil }

func okSingle(a int) error {
	_ = a
	return nil
}

func okGroupedNames(a, b int, c string) {
	_, _, _ = a, b, c
}

func badParams(a int, // want `parameters should be either all on one line or each on its own line`
	b string) {
	_, _ = a, b
}

func badParamsClosing( // want `parameters should be either all on one line or each on its own line`
	a int,
	b string) {
	_, _ = a, b
}

func badParamsShared( // want `parameters should be either all on one line or each on its own line`
	a int, b string,
	c bool,
) {
	_, _, _ = a, b, c
}

func badResults(a int) (int, // want `results should be either all on one line or each on its own line`
	error) {
	return a, nil
}

type iface interface {
	Ok(a int, b string) error
	Bad(a int, // want `parameters should be either all on one line or each on its own line`
		b string) error
}

type handler func(a int, // want `parameters should be either all on one line or each on its own line`
	b string)

func calls(nums ...int) {
	sum(1, 2, 3)

	sum(
		1,
		2,
		3,
	)

	sum(sum(1, 2), 3)

	noArgs()

	sum(1, // want `call arguments should be either all on one line or each on its own line`
		2,
		3)

	sum(1, 2, // want `call arguments should be either all on one line or each on its own line`
		3)

	sum( // want `call arguments should be either all on one line or each on its own line`
		1, 2,
		3,
	)

	sum( // want `call arguments should be either all on one line or each on its own line`
		1,
		2,
		3)

	sum(1, 2, // want `call arguments should be either all on one line or each on its own line`
	)

	sum(nums...)

	sumFrom(nums[0], // want `call arguments should be either all on one line or each on its own line`
		nums[1:]...)

	withFunc("name", func() {
		_ = 1
	})

	withFunc(
		"name",
		func() {
			_ = 1
		},
	)
}

func sum(xs ...int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total
}

func noArgs() {}

func sumFrom(base int, xs ...int) int {
	return base + sum(xs...)
}

func withFunc(name string, fn func()) {
	_ = name
	fn()
}
