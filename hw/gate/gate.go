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

func Mux(a, b, sel bool) bool {
	fromA := And(a, Not(sel))
	fromB := And(b, sel)
	return Or(fromA, fromB)
}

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

func Mux4Way16(a, b, c, d Word, sel [2]bool) Word {
	ab := Mux16(a, b, sel[0])
	cd := Mux16(c, d, sel[0])
	return Mux16(ab, cd, sel[1])
}

func Mux8Way16(a, b, c, d, e, f, g, h Word, sel [3]bool) Word {
	firstWord := Mux4Way16(a, b, c, d, [2]bool{sel[0], sel[1]})
	secondWord := Mux4Way16(e, f, g, h, [2]bool{sel[0], sel[1]})
	return Mux16(firstWord, secondWord, sel[2])
}

func DMux4Way(in bool, sel [2]bool) (a, b, c, d bool) {

	ab, cd := DMux(in, sel[1])

	a, b = DMux(ab, sel[0])
	c, d = DMux(cd, sel[0])

	return a, b, c, d
}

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
