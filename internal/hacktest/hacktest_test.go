package hacktest

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	rows, err := Parse(strings.NewReader("|time| in | sel | out |\n| 0+ | -2 | 110 | *** |\n| 1  |  5 | 001 |  1  |\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].Line != 2 {
		t.Fatalf("rows = %+v", rows)
	}
	if !rows[0].IsTick(t) || rows[1].IsTick(t) {
		t.Error("wrong clock phase")
	}
	if got := rows[0].Word(t, "in"); format(got[:]) != "1111111111111110" {
		t.Errorf("-2 = %s", format(got[:]))
	}
	if got := rows[0].Bits(t, "sel", 3); got[0] || !got[1] || !got[2] {
		t.Errorf("110 = %v, want least significant bit first", got)
	}
	rows[0].CheckBit(t, "out", false) // asterisks match anything
	rows[1].CheckBit(t, "out", true)
}

func TestParseErrors(t *testing.T) {
	for _, in := range []string{"", "|a|b|\n", "|a|b|\n|1|\n", "|a|\nx\n"} {
		if _, err := Parse(strings.NewReader(in)); err == nil {
			t.Errorf("Parse(%q) succeeded", in)
		}
	}
	for _, s := range []string{"", "x", "9"} {
		if _, err := parseBits(s, 3); err == nil {
			t.Errorf("parseBits(%q, 3) succeeded", s)
		}
	}
}

// TestCourseFiles checks that every course file for the hardware projects can
// be parsed.
func TestCourseFiles(t *testing.T) {
	root := filepath.Join(moduleRoot(t), "testdata")
	n := 0
	for _, project := range []string{"1", "2", "3", "5"} {
		filepath.WalkDir(filepath.Join(root, project), func(path string, d fs.DirEntry, err error) error {
			if err != nil || filepath.Ext(path) != ".cmp" {
				return nil
			}
			n++
			f, err := os.Open(path)
			if err != nil {
				t.Error(err)
				return nil
			}
			defer f.Close()
			if _, err := Parse(f); err != nil {
				t.Errorf("%s: %v", path, err)
			}
			return nil
		})
	}
	if n == 0 {
		t.Skip("no course files; see README.md")
	}
}
