package arith

import (
	"testing"

	"github.com/Jack4Code/nand2go/internal/hacktest"
)

func TestHalfAdder(t *testing.T) {
	hacktest.Run(t, "2/HalfAdder.cmp", func(t *testing.T, r hacktest.Row) {
		sum, carry := HalfAdder(r.Bit(t, "a"), r.Bit(t, "b"))
		r.CheckBit(t, "sum", sum)
		r.CheckBit(t, "car", carry)
	})
}

func TestFullAdder(t *testing.T) {
	hacktest.Run(t, "2/FullAdder.cmp", func(t *testing.T, r hacktest.Row) {
		sum, carry := FullAdder(r.Bit(t, "a"), r.Bit(t, "b"), r.Bit(t, "c"))
		r.CheckBit(t, "sum", sum)
		r.CheckBit(t, "carry", carry)
	})
}

func TestAdd16(t *testing.T) {
	hacktest.Run(t, "2/Add16.cmp", func(t *testing.T, r hacktest.Row) {
		r.CheckWord(t, "out", Add16(r.Word(t, "a"), r.Word(t, "b")))
	})
}

func TestInc16(t *testing.T) {
	hacktest.Run(t, "2/Inc16.cmp", func(t *testing.T, r hacktest.Row) {
		r.CheckWord(t, "out", Inc16(r.Word(t, "in")))
	})
}

func TestALUBasic(t *testing.T) {
	hacktest.Run(t, "2/ALU-basic.cmp", func(t *testing.T, r hacktest.Row) {
		out, _, _ := ALU(
			r.Word(t, "x"), r.Word(t, "y"),
			r.Bit(t, "zx"), r.Bit(t, "nx"),
			r.Bit(t, "zy"), r.Bit(t, "ny"),
			r.Bit(t, "f"), r.Bit(t, "no"),
		)
		r.CheckWord(t, "out", out)
	})
}

func TestALU(t *testing.T) {
	hacktest.Run(t, "2/ALU.cmp", func(t *testing.T, r hacktest.Row) {
		out, zr, ng := ALU(
			r.Word(t, "x"), r.Word(t, "y"),
			r.Bit(t, "zx"), r.Bit(t, "nx"),
			r.Bit(t, "zy"), r.Bit(t, "ny"),
			r.Bit(t, "f"), r.Bit(t, "no"),
		)
		r.CheckWord(t, "out", out)
		r.CheckBit(t, "zr", zr)
		r.CheckBit(t, "ng", ng)
	})
}
