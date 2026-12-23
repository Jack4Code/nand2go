// Package hacktest runs chips against the nand2tetris .cmp files.
//
// A .cmp file is a table of pipe-delimited columns with one row per step,
// holding both the inputs to a chip and its expected outputs:
//
//	func TestNot(t *testing.T) {
//		hacktest.Run(t, "1/Not.cmp", func(t *testing.T, r hacktest.Row) {
//			r.CheckBit(t, "out", Not(r.Bit(t, "in")))
//		})
//	}
//
// Buses are least significant bit first, as in the course: index 0 of a bus is
// the rightmost digit in the file.
package hacktest

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Row is one line of a .cmp file.
type Row struct {
	Line  int // line number in the file
	names []string
	cells []string
}

// Run calls f in a subtest for each row of a file in testdata, in order.
// It skips the test if the file is missing.
func Run(t *testing.T, name string, f func(t *testing.T, r Row)) {
	t.Helper()
	path := filepath.Join(moduleRoot(t), "testdata", filepath.FromSlash(name))
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		t.Skipf("%s is missing; see README.md for how to get the course test files", path)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows, err := Parse(file)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	for _, r := range rows {
		t.Run(fmt.Sprintf("line%d", r.Line), func(t *testing.T) { f(t, r) })
	}
}

// Parse reads a .cmp table.
func Parse(rd io.Reader) ([]Row, error) {
	var names []string
	var rows []Row
	sc := bufio.NewScanner(rd)
	for line := 1; sc.Scan(); line++ {
		text := strings.TrimSpace(sc.Text())
		if text == "" {
			continue
		}
		if len(text) < 2 || text[0] != '|' || text[len(text)-1] != '|' {
			return nil, fmt.Errorf("line %d: not a table row: %q", line, text)
		}
		cells := strings.Split(text[1:len(text)-1], "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		if names == nil {
			names = cells
			continue
		}
		if len(cells) != len(names) {
			return nil, fmt.Errorf("line %d: %d columns, want %d", line, len(cells), len(names))
		}
		rows = append(rows, Row{line, names, cells})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errors.New("no rows")
	}
	return rows, nil
}

// Bit returns a single-bit column.
func (r Row) Bit(t *testing.T, name string) bool {
	t.Helper()
	return r.Bits(t, name, 1)[0]
}

// Word returns a 16-bit column.
func (r Row) Word(t *testing.T, name string) [16]bool {
	t.Helper()
	return [16]bool(r.Bits(t, name, 16))
}

// Bits returns a column as an n-bit bus.
func (r Row) Bits(t *testing.T, name string, n int) []bool {
	t.Helper()
	bits, err := parseBits(r.cell(t, name), n)
	if err != nil {
		t.Fatalf("line %d, column %s: %v", r.Line, name, err)
	}
	return bits
}

// IsTick reports whether a row of a clocked chip's file was recorded after the
// tick (time "3+") and not after the tock (time "4").
func (r Row) IsTick(t *testing.T) bool {
	t.Helper()
	return strings.HasSuffix(r.cell(t, "time"), "+")
}

// CheckBit compares a single-bit output with its column.
func (r Row) CheckBit(t *testing.T, name string, got bool) {
	t.Helper()
	r.CheckBits(t, name, []bool{got})
}

// CheckWord compares a 16-bit output with its column.
func (r Row) CheckWord(t *testing.T, name string, got [16]bool) {
	t.Helper()
	r.CheckBits(t, name, got[:])
}

// CheckBits compares an output bus with its column. A column of asterisks
// matches anything.
func (r Row) CheckBits(t *testing.T, name string, got []bool) {
	t.Helper()
	if cell := r.cell(t, name); cell != "" && strings.Trim(cell, "*") == "" {
		return
	}
	if want := r.Bits(t, name, len(got)); !slices.Equal(got, want) {
		t.Errorf("%s = %s, want %s\n  %s\n  %s", name, format(got), format(want),
			strings.Join(r.names, " | "), strings.Join(r.cells, " | "))
	}
}

func (r Row) cell(t *testing.T, name string) string {
	t.Helper()
	i := slices.Index(r.names, name)
	if i < 0 {
		t.Fatalf("no column %q; have %q", name, r.names)
	}
	return r.cells[i]
}

// parseBits reads a cell holding either exactly n binary digits or a decimal
// number, which may be negative. No decimal in the course files has as many
// digits as its bus has bits, except on 1-bit buses, where both agree.
func parseBits(s string, n int) ([]bool, error) {
	bits := make([]bool, n)
	if len(s) == n && strings.Trim(s, "01") == "" {
		for i := range bits {
			bits[i] = s[n-1-i] == '1'
		}
		return bits, nil
	}
	v, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("%q is neither %d binary digits nor a decimal number", s, n)
	}
	if v >= 1<<n || v < -(1<<(n-1)) {
		return nil, fmt.Errorf("%s does not fit in %d bits", s, n)
	}
	for i := range bits {
		bits[i] = v>>i&1 == 1
	}
	return bits, nil
}

func format(bits []bool) string {
	var b strings.Builder
	for _, bit := range slices.Backward(bits) {
		if bit {
			b.WriteByte('1')
		} else {
			b.WriteByte('0')
		}
	}
	return b.String()
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
