package callsonly

// Parameter and result violations are not reported when only check-calls is enabled.
func paramsIgnored(a int,
	b string) (int,
	error) {
	_ = b
	v := sum(1, // want `call arguments should be either all on one line or each on its own line`
		2)
	return a + v, nil
}

func sum(xs ...int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total
}
