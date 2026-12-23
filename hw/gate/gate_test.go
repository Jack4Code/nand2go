package gate

import (
	"testing"

	"github.com/Jack4Code/nand2go/internal/hacktest"
)

func TestNot(t *testing.T) {
	hacktest.Run(t, "1/Not.cmp", func(t *testing.T, r hacktest.Row) {
		r.CheckBit(t, "out", Not(r.Bit(t, "in")))
	})
}

func TestNand(t *testing.T) {
	a := true
	b := true

	out := Nand(a, b)
	if out != false {
		t.Fatal("Nand(true, true) should equal false")
	}

	a = true
	b = false
	out = Nand(a, b)
	if out != true {
		t.Fatal("Nand(true, false) should equal true")
	}

	a = false
	b = false
	out = Nand(a, b)
	if out != true {
		t.Fatal("Nand(false, false) should equal true")
	}

	a = false
	b = true
	out = Nand(a, b)
	if out != true {
		t.Fatal("Nand(false, true) should equal true")
	}
}

func TestAnd(t *testing.T) {
	hacktest.Run(t, "1/And.cmp", func(t *testing.T, r hacktest.Row) {
		a := r.Bit(t, "a")
		b := r.Bit(t, "b")
		r.CheckBit(t, "out", And(a, b))
	})
}

func TestOr(t *testing.T) {
	hacktest.Run(t, "1/Or.cmp", func(t *testing.T, r hacktest.Row) {
		a := r.Bit(t, "a")
		b := r.Bit(t, "b")
		r.CheckBit(t, "out", Or(a, b))
	})
}

func TestXor(t *testing.T) {
	hacktest.Run(t, "1/Xor.cmp", func(t *testing.T, r hacktest.Row) {
		a := r.Bit(t, "a")
		b := r.Bit(t, "b")
		r.CheckBit(t, "out", Xor(a, b))
	})
}

func TestMux(t *testing.T) {
	hacktest.Run(t, "1/Mux.cmp", func(t *testing.T, r hacktest.Row) {
		a := r.Bit(t, "a")
		b := r.Bit(t, "b")
		sel := r.Bit(t, "sel")
		r.CheckBit(t, "out", Mux(a, b, sel))
	})
}

func TestDMux(t *testing.T) {
	hacktest.Run(t, "1/DMux.cmp", func(t *testing.T, r hacktest.Row) {
		in := r.Bit(t, "in")
		sel := r.Bit(t, "sel")
		a, b := DMux(in, sel)
		r.CheckBit(t, "a", a)
		r.CheckBit(t, "b", b)
	})
}

// 16 bit ones

func TestNot16(t *testing.T) {
	hacktest.Run(t, "1/Not16.cmp", func(t *testing.T, r hacktest.Row) {
		r.CheckWord(t, "out", Not16(r.Word(t, "in")))
	})
}

func TestAnd16(t *testing.T) {
	hacktest.Run(t, "1/And16.cmp", func(t *testing.T, r hacktest.Row) {
		r.CheckWord(t, "out", And16(r.Word(t, "a"), r.Word(t, "b")))
	})
}

func TestOr16(t *testing.T) {
	hacktest.Run(t, "1/Or16.cmp", func(t *testing.T, r hacktest.Row) {
		r.CheckWord(t, "out", Or16(r.Word(t, "a"), r.Word(t, "b")))
	})
}

func TestMux16(t *testing.T) {
	hacktest.Run(t, "1/Mux16.cmp", func(t *testing.T, r hacktest.Row) {
		r.CheckWord(t, "out", Mux16(r.Word(t, "a"), r.Word(t, "b"), r.Bit(t, "sel")))
	})
}

// Is num zero test

func TestOr8Way(t *testing.T) {
	hacktest.Run(t, "1/Or8Way.cmp", func(t *testing.T, r hacktest.Row) {
		in := [8]bool(r.Bits(t, "in", 8))
		r.CheckBit(t, "out", Or8Way(in))
	})
}

func TestMux4Way16(t *testing.T) {
	hacktest.Run(t, "1/Mux4Way16.cmp", func(t *testing.T, r hacktest.Row) {
		a := r.Word(t, "a")
		b := r.Word(t, "b")
		c := r.Word(t, "c")
		d := r.Word(t, "d")
		sel := [2]bool(r.Bits(t, "sel", 2))
		r.CheckWord(t, "out", Mux4Way16(a, b, c, d, sel))
	})
}

func TestMux8Way16(t *testing.T) {
	hacktest.Run(t, "1/Mux8Way16.cmp", func(t *testing.T, r hacktest.Row) {
		a := r.Word(t, "a")
		b := r.Word(t, "b")
		c := r.Word(t, "c")
		d := r.Word(t, "d")
		e := r.Word(t, "e")
		f := r.Word(t, "f")
		g := r.Word(t, "g")
		h := r.Word(t, "h")
		sel := [3]bool(r.Bits(t, "sel", 3))
		r.CheckWord(t, "out", Mux8Way16(a, b, c, d, e, f, g, h, sel))
	})
}

func TestDMux4Way(t *testing.T) {
	hacktest.Run(t, "1/DMux4Way.cmp", func(t *testing.T, r hacktest.Row) {
		in := r.Bit(t, "in")
		sel := [2]bool(r.Bits(t, "sel", 2))
		a, b, c, d := DMux4Way(in, sel)
		r.CheckBit(t, "a", a)
		r.CheckBit(t, "b", b)
		r.CheckBit(t, "c", c)
		r.CheckBit(t, "d", d)
	})
}

func TestDMux8Way(t *testing.T) {
	hacktest.Run(t, "1/DMux8Way.cmp", func(t *testing.T, r hacktest.Row) {
		in := r.Bit(t, "in")
		sel := [3]bool(r.Bits(t, "sel", 3))
		a, b, c, d, e, f, g, h := DMux8Way(in, sel)
		r.CheckBit(t, "a", a)
		r.CheckBit(t, "b", b)
		r.CheckBit(t, "c", c)
		r.CheckBit(t, "d", d)
		r.CheckBit(t, "e", e)
		r.CheckBit(t, "f", f)
		r.CheckBit(t, "g", g)
		r.CheckBit(t, "h", h)
	})
}
