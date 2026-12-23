package arith

import (
	"github.com/Jack4Code/nand2go/hw/gate"
)

func HalfAdder(a, b bool) (sum, carry bool) {
	sum = gate.Xor(a, b)
	carry = gate.And(a, b)
	return
}

func FullAdderNaive(a, b, c bool) (sum, carry bool) {
	sum = gate.Xor(gate.Xor(a, b), c)
	carry = gate.Or(gate.Or(gate.And(a, b), gate.And(b, c)), gate.And(a, c))
	return
}

func FullAdder(a, b, c bool) (sum, carry bool) {
	ab, carry1 := HalfAdder(a, b)
	sum, carry2 := HalfAdder(ab, c)
	carry = gate.Or(carry1, carry2)
	return
}

func Add16(a, b gate.Word) gate.Word {
	var out gate.Word

	carry := false
	for i := range a {
		out[i], carry = FullAdder(a[i], b[i], carry)
	}

	return out
}

func Inc16(in gate.Word) gate.Word {
	wordOne := gate.Word{
		true, false, false, false, false, false, false, false,
		false, false, false, false, false, false, false, false,
	} // Clever trick to remember: wordOne := gate.Word{0: true}
	return Add16(in, wordOne)
}

/*
	For my own sanity:

  │ wire │         when it's 1          │
  ├──────┼──────────────────────────────┤
  │ zx   │ replace x with 0             │
  ├──────┼──────────────────────────────┤
  │ nx   │ flip every bit of x          │
  ├──────┼──────────────────────────────┤
  │ zy   │ replace y with 0             │
  ├──────┼──────────────────────────────┤
  │ ny   │ flip every bit of y          │
  ├──────┼──────────────────────────────┤
  │ f    │ 1: x + y, 0: x & y           │
  ├──────┼──────────────────────────────┤
  │ no   │ flip every bit of the result │


*/

func ALU(x, y gate.Word, zx, nx, zy, ny, f, no bool) (out gate.Word, zr, ng bool) {
	x = gate.Mux16(x, gate.Word{}, zx)
	x = gate.Mux16(x, gate.Not16(x), nx)
	y = gate.Mux16(y, gate.Word{}, zy)
	y = gate.Mux16(y, gate.Not16(y), ny)

	sum := Add16(x, y)
	and := gate.And16(x, y)

	out = gate.Mux16(and, sum, f)

	out = gate.Mux16(out, gate.Not16(out), no)

	// Now handle zero and negative status outputs

	zr = gate.Not(gate.Or(gate.Or8Way([8]bool(out[0:8])), gate.Or8Way([8]bool(out[8:16]))))
	ng = out[15]
	return
}
