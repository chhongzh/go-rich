package syntax

// SyntaxPosition is a position in source code: Line is 1-based and Column is
// 0-based. It mirrors rich.syntax.SyntaxPosition.
type SyntaxPosition struct {
	// Line is the 1-based line number.
	Line int
	// Column is the 0-based column index.
	Column int
}
