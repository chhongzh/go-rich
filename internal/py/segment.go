package py

// pyFloorDivInt returns Python's floor division (//) for integers.
func FloorDivInt(a, b int) int {
	quotient := a / b
	remainder := a % b
	if remainder != 0 && (remainder < 0) != (b < 0) {
		quotient--
	}
	return quotient
}
