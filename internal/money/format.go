package money

import (
	"strconv"
	"strings"
)

func Format(minor int64, code string) string {
	digits, _ := Exponent(code)
	return format(minor, digits, "")
}

func FormatGrouped(minor int64, code, sep string) string {
	digits, _ := Exponent(code)
	if sep == "" {
		sep = ","
	}
	return format(minor, digits, sep)
}

func format(minor int64, digits int, sep string) string {
	neg := minor < 0
	var u uint64
	if neg {
		u = uint64(-(minor + 1)) + 1
	} else {
		u = uint64(minor)
	}
	s := strconv.FormatUint(u, 10)
	if len(s) <= digits {
		s = strings.Repeat("0", digits-len(s)+1) + s
	}
	whole, frac := s[:len(s)-digits], s[len(s)-digits:]
	if sep != "" {
		whole = group(whole, sep)
	}
	out := whole
	if digits > 0 {
		out += "." + frac
	}
	if neg {
		out = "-" + out
	}
	return out
}

func group(whole, sep string) string {
	if len(whole) <= 3 {
		return whole
	}
	var b strings.Builder
	head := len(whole) % 3
	if head > 0 {
		b.WriteString(whole[:head])
	}
	for i := head; i < len(whole); i += 3 {
		if b.Len() > 0 {
			b.WriteString(sep)
		}
		b.WriteString(whole[i : i+3])
	}
	return b.String()
}
