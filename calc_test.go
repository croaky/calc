package main

import (
	"go/constant"
	"strings"
	"testing"

	"github.com/croaky/is"
)

func TestEval(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"2 + 2", "4"},
		{"(12 + 4) * 3 / 2.5", "19.2"},
		{"7 / 2", "3.5"},
		{"6 / 2", "3"},
		{"1 / 3", "0.3333333333333333"},
		{"0.1 * 3", "0.3"},
		{"0.1 + 0.2", "0.3"},
		{"-5 + +2", "-3"},
		{"7 % 3", "1"},
		{"1 << 10", "1024"},
		{"1 << 70", "1180591620717411303424"},
		{"0xff & 0x0f", "15"},
		{"6 | 1", "7"},
		{"6 ^ 3", "5"},
		{"6 &^ 2", "4"},
		{"^0", "-1"},
		{"1_000_000 * 3", "3000000"},
		{"2.5 * 4", "10"},
		{"1e3", "1000"},
		{"1e-9", "1e-09"},
		{"1e30 + 0.5", "1e+30"},
		{strings.Repeat("1+", 200) + "1", "201"},
		{"0b00001" + strings.Repeat("0", 9999) + " >> 9999", "1"},
	}
	for _, tt := range tests {
		v, err := eval(tt.in, nil)
		if err != nil {
			t.Errorf("eval(%q): %v", tt.in, err)
			continue
		}
		if got := format(v); got != tt.want {
			t.Errorf("eval(%q) = %s, want %s", tt.in, got, tt.want)
		}
	}
}

func TestEvalErrors(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"1 / 0", "division by zero"},
		{"1 % 0", "division by zero"},
		{"1.5 % 1", "% needs integers"},
		{"1.5 & 1", "& needs integers"},
		{"1 << 100000", "shift count must be 0 to 10000"},
		{"1 << -1", "shift count must be 0 to 10000"},
		{"(1 << 6000) << 5000", "integer exceeds 10000 bits"},
		{"(1 << 6000) * (1 << 5000)", "integer exceeds 10000 bits"},
		{"(1 << 9999) + (1 << 9999)", "integer exceeds 10000 bits"},
		{strings.Repeat("9", 3100), "integer exceeds 10000 bits"},
		{"0b" + strings.Repeat("1", 10001), "integer exceeds 10000 bits"},
		{"0x" + strings.Repeat("f", 2501), "integer exceeds 10000 bits"},
		{"0o" + strings.Repeat("7", 3335), "integer exceeds 10000 bits"},
		{"0" + strings.Repeat("7", 3335), "integer exceeds 10000 bits"},
		{strings.Repeat("1+", 8193) + "1", "expression exceeds 16384 bytes"},
		{strings.Repeat("@", 16385), "expression exceeds 16384 bytes"},
		{strings.Repeat("1+", 1001) + "1", "expression exceeds depth 1000"},
		{strings.Repeat("(", 1001) + "1" + strings.Repeat(")", 1001), "expression exceeds depth 1000"},
		{strings.Repeat("- ", 1001) + "1", "expression exceeds depth 1000"},
		{"1e10000", "float exceeds 10000 bits"},
		{"1e-10000", "float exceeds 10000 bits"},
		{"0x1p500000000 + 1", "float exceeds 10000 bits"},
		{"1e1000000000", "number overflow"},
		{"0x1p6000 * 0x1p6000", "float exceeds 10000 bits"},
		{"0x1p6000 / 0x1p-6000", "float exceeds 10000 bits"},
		{"x + 1", "unknown name x"},
		{"_ + 1", "_ has no value yet"},
		{"'a'", "'a' is not a number"},
		{"\"\x1b[31mhi\x07\"", "\"\\x1b[31mhi\\a\" is not a number"},
		{"'\x1b'", "'\\x1b' is not a number"},
		{"`a\nb`", "`a\\nb` is not a number"},
		{"\"a\rb\"", "\"a\\rb\" is not a number"},
		{"\"\u202ehi\"", "\"\\u202ehi\" is not a number"},
		{"\"" + strings.Repeat("a", 80) + "\"", "\"" + strings.Repeat("a", 63) + "... is not a number"},
		{"1 == 1", "unsupported operator =="},
		{"f(1)", "unsupported expression"},
		{"2 +", "syntax error"},
	}
	for _, tt := range tests {
		_, err := eval(tt.in, nil)
		if err == nil || err.Error() != tt.want {
			t.Errorf("eval(%q) error = %v, want %s", tt.in, err, tt.want)
		}
	}
}

func TestEvalPrev(t *testing.T) {
	is := is.New(t)
	v, err := eval("_ * 2", constant.MakeInt64(21))
	is.NoErr(err)
	is.Eq(format(v), "42")
}

func TestRun(t *testing.T) {
	is := is.New(t)
	in := "2 + 2\n\n_ * 10\n1 / 0\n_ + 1\nquit\n3 + 3\n"
	var out strings.Builder
	is.NoErr(run(strings.NewReader(in), &out))
	// An error leaves _ as it was, and nothing after quit runs.
	is.Eq(out.String(), "4\n40\nerror: division by zero\n41\n")
}

func TestRunIntegerLimit(t *testing.T) {
	is := is.New(t)
	in := "1 << 5000\n_ * _\n_ >> 5000\n"
	var out strings.Builder
	is.NoErr(run(strings.NewReader(in), &out))
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	is.Eq(len(lines), 3)
	is.Eq(lines[1], "error: integer exceeds 10000 bits")
	is.Eq(lines[2], "1")
}

func TestRunFloatLimit(t *testing.T) {
	is := is.New(t)
	in := "0x1p6000\n_ * _\n_ / 0x1p6000\n"
	var out strings.Builder
	is.NoErr(run(strings.NewReader(in), &out))
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	is.Eq(len(lines), 3)
	is.Eq(lines[0], "overflow")
	is.Eq(lines[1], "error: float exceeds 10000 bits")
	is.Eq(lines[2], "1")
}

func TestRunSanitizesErrors(t *testing.T) {
	is := is.New(t)
	in := "\"\x1b[2J\rhi\"\n'\x1b'\n\"\u202efake\"\n"
	var out strings.Builder
	is.NoErr(run(strings.NewReader(in), &out))
	got := out.String()
	is.Eq(strings.Contains(got, "\x1b"), false)
	is.Eq(strings.Contains(got, "\r"), false)
	is.Eq(strings.Contains(got, "\u202e"), false)
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	is.Eq(len(lines), 3)
	is.Eq(lines[0], `error: "\x1b[2J\rhi" is not a number`)
	is.Eq(lines[1], `error: '\x1b' is not a number`)
	is.Eq(lines[2], `error: "\u202efake" is not a number`)
}

func TestRunExpressionLimit(t *testing.T) {
	is := is.New(t)
	longLine := strings.Repeat("1+", 8193) + "1"
	deepLine := strings.Repeat("1+", 1001) + "1"
	in := "42\n" + longLine + "\n" + deepLine + "\n_ + 1\n"
	var out strings.Builder
	is.NoErr(run(strings.NewReader(in), &out))
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	is.Eq(len(lines), 4)
	is.Eq(lines[0], "42")
	is.Eq(lines[1], "error: expression exceeds 16384 bytes")
	is.Eq(lines[2], "error: expression exceeds depth 1000")
	is.Eq(lines[3], "43")
}
