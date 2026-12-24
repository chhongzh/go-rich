package rich

// Port of rich/filesize.py.
//
// The module converts a file size (an integer number of bytes, or a float as
// accepted by Python's dynamic typing) in to a human readable string using
// decimal (SI) units: 1000 B = 1 kB. Python's rich only ships the decimal
// convention (the binary / traditional variants of the original pyfilesystem
// module are not part of rich), so this port provides [Decimal],
// [PickUnitAndSuffix] and the internal _to_str helper.

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// DecimalSuffixes are the SI suffixes used by [Decimal]. They mirror the
// suffix tuple in rich.filesize.decimal.
var DecimalSuffixes = []string{"kB", "MB", "GB", "TB", "PB", "EB", "ZB", "YB"}

// FilesizeOption configures [Decimal].
type FilesizeOption func(*filesizeOptions)

type filesizeOptions struct {
	precision int
	separator string
}

// WithFilesizePrecision sets the number of decimal places (Python's precision
// argument, default 1).
func WithFilesizePrecision(precision int) FilesizeOption {
	return func(options *filesizeOptions) { options.precision = precision }
}

// WithFilesizeSeparator sets the string placed between the number and the
// unit (Python's separator argument, default " ").
func WithFilesizeSeparator(separator string) FilesizeOption {
	return func(options *filesizeOptions) { options.separator = separator }
}

// filesizeNumber is the internal numeric representation used by
// [filesizeToStr]. Python uses arbitrary precision integers and floats; Go
// keeps the three kinds apart so that exact integer formatting can be
// preserved while accepting floats like Python's dynamic typing.
type filesizeNumber struct {
	kind int // 0 = int64, 1 = uint64, 2 = float64
	i    int64
	u    uint64
	f    float64
}

// filesizeParseNumber converts a Go numeric value to a filesizeNumber. It
// accepts any integer, unsigned integer or floating point type (and nil as
// zero), mirroring the int (or float, as used by the upstream tests) accepted
// by Python's filesize.decimal.
func filesizeParseNumber(size any) filesizeNumber {
	switch value := size.(type) {
	case nil:
		return filesizeNumber{kind: 0, i: 0}
	case int:
		return filesizeNumber{kind: 0, i: int64(value)}
	case int8:
		return filesizeNumber{kind: 0, i: int64(value)}
	case int16:
		return filesizeNumber{kind: 0, i: int64(value)}
	case int32:
		return filesizeNumber{kind: 0, i: int64(value)}
	case int64:
		return filesizeNumber{kind: 0, i: value}
	case uint:
		return filesizeNumber{kind: 1, u: uint64(value)}
	case uint8:
		return filesizeNumber{kind: 1, u: uint64(value)}
	case uint16:
		return filesizeNumber{kind: 1, u: uint64(value)}
	case uint32:
		return filesizeNumber{kind: 1, u: uint64(value)}
	case uint64:
		return filesizeNumber{kind: 1, u: value}
	case float32:
		return filesizeNumber{kind: 2, f: float64(value)}
	case float64:
		return filesizeNumber{kind: 2, f: value}
	}
	panic(fmt.Sprintf("rich: filesize must be an int or float, not %T", size))
}

// isOne reports whether the size is exactly 1.
func (n filesizeNumber) isOne() bool {
	switch n.kind {
	case 0:
		return n.i == 1
	case 1:
		return n.u == 1
	default:
		return n.f == 1
	}
}

// lessThan reports whether the size is smaller than limit (a positive int64).
func (n filesizeNumber) lessThan(limit int64) bool {
	switch n.kind {
	case 0:
		return n.i < limit
	case 1:
		return n.u < uint64(limit)
	default:
		return n.f < float64(limit)
	}
}

// lessThanBig reports whether the size is smaller than limit (a positive
// arbitrary precision integer).
func (n filesizeNumber) lessThanBig(limit *big.Int) bool {
	switch n.kind {
	case 0:
		return big.NewInt(n.i).Cmp(limit) < 0
	case 1:
		value := new(big.Int).SetUint64(n.u)
		return value.Cmp(limit) < 0
	default:
		limitFloat, _ := new(big.Float).SetInt(limit).Float64()
		return n.f < limitFloat
	}
}

// toBigInt converts an integer size to a big.Int.
func (n filesizeNumber) toBigInt() *big.Int {
	switch n.kind {
	case 0:
		return big.NewInt(n.i)
	case 1:
		return new(big.Int).SetUint64(n.u)
	default:
		return nil
	}
}

// formatBytes formats the "< base" branch: Python's f"{size:,} bytes".
func (n filesizeNumber) formatBytes() string {
	switch n.kind {
	case 0:
		return filesizeGroupDigits(strconv.FormatInt(n.i, 10))
	case 1:
		return filesizeGroupDigits(strconv.FormatUint(n.u, 10))
	default:
		text := prettyPyFloatRepr(n.f)
		if strings.ContainsAny(text, "eE") {
			return text
		}
		return filesizeGroupDigits(text)
	}
}

// filesizeGroupDigits inserts commas between groups of three digits in the
// integer part of a decimal number string. It mirrors Python's "," format
// type.
func filesizeGroupDigits(text string) string {
	sign := ""
	digits := text
	if strings.HasPrefix(digits, "-") || strings.HasPrefix(digits, "+") {
		sign = digits[:1]
		digits = digits[1:]
	}
	intPart := digits
	fracPart := ""
	if index := strings.IndexByte(digits, '.'); index >= 0 {
		intPart = digits[:index]
		fracPart = digits[index:]
	}
	if len(intPart) <= 3 {
		return sign + intPart + fracPart
	}
	var builder strings.Builder
	builder.WriteString(sign)
	first := len(intPart) % 3
	if first == 0 {
		first = 3
	}
	builder.WriteString(intPart[:first])
	for index := first; index < len(intPart); index += 3 {
		builder.WriteByte(',')
		builder.WriteString(intPart[index : index+3])
	}
	builder.WriteString(fracPart)
	return builder.String()
}

// filesizeToStr converts a size to a string with the given suffixes and base.
// It mirrors rich.filesize._to_str.
func filesizeToStr(size filesizeNumber, suffixes []string, base int, precision int, separator string) string {
	if size.isOne() {
		return "1 byte"
	}
	if size.lessThan(int64(base)) {
		return size.formatBytes() + " bytes"
	}
	if precision < 0 {
		// Python's format() raises ValueError("Format specifier missing precision")
		// for a negative precision.
		panic(fmt.Errorf("Format specifier missing precision"))
	}

	unit := new(big.Int).SetInt64(1)
	baseBig := big.NewInt(int64(base))
	unit.Mul(unit, baseBig)
	unit.Mul(unit, baseBig) // base ** 2
	suffix := ""
	for _, candidate := range suffixes {
		suffix = candidate
		if size.lessThanBig(unit) {
			break
		}
		unit.Mul(unit, baseBig)
	}

	var scaled float64
	if size.kind == 2 {
		unitFloat, _ := new(big.Float).SetInt(unit).Float64()
		scaled = float64(base) * size.f / unitFloat
	} else {
		numerator := new(big.Int).Mul(big.NewInt(int64(base)), size.toBigInt())
		ratio := new(big.Rat).SetFrac(numerator, unit)
		scaled, _ = ratio.Float64()
	}

	formatted := strconv.FormatFloat(scaled, 'f', precision, 64)
	return filesizeGroupDigits(formatted) + separator + suffix
}

// Decimal converts a file size in to a string using powers of 1000 (SI
// prefixes): 1000 B = 1 kB. It mirrors rich.filesize.decimal.
//
// size may be any Go integer, unsigned integer or floating point value (as in
// Python, where the function accepts ints and, in practice, floats). Options
// are [WithFilesizePrecision] (default 1) and [WithFilesizeSeparator]
// (default " ").
//
// Examples:
//
//	Decimal(30000)                               // "30.0 kB"
//	Decimal(30000, WithFilesizePrecision(2), WithFilesizeSeparator("")) // "30.00kB"
func Decimal(size any, opts ...FilesizeOption) string {
	options := filesizeOptions{precision: 1, separator: " "}
	for _, option := range opts {
		if option != nil {
			option(&options)
		}
	}
	return filesizeToStr(filesizeParseNumber(size), DecimalSuffixes, 1000, options.precision, options.separator)
}

// PickUnitAndSuffix picks a suffix and unit for the given size. It mirrors
// rich.filesize.pick_unit_and_suffix.
//
// The returned unit is base**i for the first suffix where size < base**(i+1).
// If the unit would exceed the range of an int (Python's integers are
// arbitrary precision) the largest representable power for that suffix is
// returned.
func PickUnitAndSuffix(size int, suffixes []string, base int) (int, string) {
	if len(suffixes) == 0 {
		return 0, ""
	}
	unit := big.NewInt(1)
	baseBig := big.NewInt(int64(base))
	sizeBig := big.NewInt(int64(size))
	suffix := suffixes[0]
	for index, candidate := range suffixes {
		suffix = candidate
		if index > 0 {
			unit.Mul(unit, baseBig)
		}
		threshold := new(big.Int).Mul(unit, baseBig)
		if sizeBig.Cmp(threshold) < 0 {
			break
		}
	}
	if !unit.IsInt64() {
		return math.MaxInt, suffix
	}
	return int(unit.Int64()), suffix
}
