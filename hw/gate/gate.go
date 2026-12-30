package gate

func Nand(a, b bool) bool {
	return !(a && b)
}

func Not(a bool) bool {
	return Nand(a, a)
}

func And(a, b bool) bool {
	return Not(Nand(a, b))
}

func Or(a, b bool) bool {
	return Nand(Not(a), Not(b))
}

func Xor(a, b bool) bool {
	return And(Or(a, b), Nand(a, b))
}

// Mux stands for multiplexer, which selects one of multiple input signals based on the selector.
// If the selector is 0, the output is the first input.
// If the selector is 1, the output is the second input.
func Mux(a, b, sel bool) bool {
	fromA := And(a, Not(sel))
	fromB := And(b, sel)
	return Or(fromA, fromB)
}

// DMux stands for demultiplexer, which takes a single input and routes it to one of multiple outputs
// based on the selector. If the selector is 0, the input goes to the first output.
// If the selector is 1, the input goes to the second output.
// The outputs are returned as a tuple, with the first output corresponding
// to selector 0 and the second to selector 1.
func DMux(in, sel bool) (a, b bool) {
	b = And(sel, in)
	a = And(Not(sel), in)
	return
}

// 16 Bit ones

type Word [16]bool

func Not16(in Word) Word {
	var out Word
	for i := range in {
		out[i] = Not(in[i])
	}
	return out
}

func And16(a16, b16 Word) Word {
	var out Word
	for i := range a16 {
		out[i] = And(a16[i], b16[i])
	}
	return out
}

func Or16(a16, b16 Word) Word {
	var out Word
	for i := range a16 {
		out[i] = Or(a16[i], b16[i])
	}
	return out
}

// Mux16 selects one of two 16-bit input words based on the selector.
// If the selector is 0, the output is the first input word.
// If the selector is 1, the output is the second input word.
// The selector is a single bit that determines which input word is selected.
// The output is a 16-bit word selected from the inputs based on the selector.
func Mux16(a16, b16 Word, sel bool) Word {
	var out Word
	for i := range a16 {
		out[i] = Mux(a16[i], b16[i], sel)
	}
	return out
}

// Is the num zero?

func Or8Way(in [8]bool) bool {
	out := false
	for i := range in {
		out = Or(out, in[i])
	}
	return out
}

// Mux4Way16 selects one of four 16-bit input words based on the selector.
// The selector is a 2-bit value that determines which input word is selected.
// The output is a 16-bit word selected from the inputs based on the selector.
// The selector bits are interpreted as a binary number to select the input word.
// For example, selector 00 selects the first input, 01 selects the second, and so on.
func Mux4Way16(a, b, c, d Word, sel [2]bool) Word {
	ab := Mux16(a, b, sel[0])
	cd := Mux16(c, d, sel[0])
	return Mux16(ab, cd, sel[1])
}

// Mux8Way16 selects one of eight 16-bit input words based on the selector.
// The selector is a 3-bit value that determines which input word is selected.
// The output is a 16-bit word selected from the inputs based on the selector.
// The selector bits are interpreted as a binary number to select the input word.
// For example, selector 000 selects the first input, 001 selects the second, and so on.
func Mux8Way16(a, b, c, d, e, f, g, h Word, sel [3]bool) Word {
	firstWord := Mux4Way16(a, b, c, d, [2]bool{sel[0], sel[1]})
	secondWord := Mux4Way16(e, f, g, h, [2]bool{sel[0], sel[1]})
	return Mux16(firstWord, secondWord, sel[2])
}

// DMux4Way takes a single input and routes it to one of four outputs based on the selector.
// The selector is a 2-bit value that determines which output receives the input.
// The outputs are returned as a tuple, with the first output corresponding to selector 00,
// the second to selector 01, the third to selector 10, and the fourth to selector 11.
func DMux4Way(in bool, sel [2]bool) (a, b, c, d bool) {

	ab, cd := DMux(in, sel[1])

	a, b = DMux(ab, sel[0])
	c, d = DMux(cd, sel[0])

	return a, b, c, d
}

// DMux8Way takes a single input and routes it to one of eight outputs based on the selector.
// The selector is a 3-bit value that determines which output receives the input.
// The outputs are returned as a tuple, with the first output corresponding to selector 000,
// the second to selector 001, the third to selector 010, the fourth to selector 011,
// the fifth to selector 100, the sixth to selector 101, the seventh to selector 110,
// and the eighth to selector 111.
func DMux8Way(in bool, sel [3]bool) (a, b, c, d, e, f, g, h bool) {

	abcd, efgh := DMux(in, sel[2])

	ab, cd := DMux(abcd, sel[1])
	ef, gh := DMux(efgh, sel[1])

	a, b = DMux(ab, sel[0])
	c, d = DMux(cd, sel[0])
	e, f = DMux(ef, sel[0])
	g, h = DMux(gh, sel[0])

	return
}
