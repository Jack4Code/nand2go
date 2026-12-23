package seq

import "github.com/Jack4Code/nand2go/hw/gate"

// RAM8 holds eight words, or 8 registers where each register has one word.
// Address picks which one is read or written.
type RAM8 struct {
	regs [8]Register
}

// send load to one register, then tick all eight
func (m *RAM8) Tick(in gate.Word, load bool, address [3]bool) {

	a, b, c, d, e, f, g, h := gate.DMux8Way(load, address)

	loads := [8]bool{a, b, c, d, e, f, g, h}

	for i := range m.regs {
		m.regs[i].Tick(in, loads[i])
	}
}

// tock all eight
func (m *RAM8) Tock() {
	for i := range m.regs {
		m.regs[i].Tock()
	}
}

func (m *RAM8) Out(address [3]bool) gate.Word {
	return gate.Mux8Way16(m.regs[0].Out(), m.regs[1].Out(), m.regs[2].Out(),
		m.regs[3].Out(), m.regs[4].Out(),
		m.regs[5].Out(), m.regs[6].Out(), m.regs[7].Out(), address)
}

// RAM64 holds 64 words, in eight blocks of eight.
type RAM64 struct {
	blocks [8]RAM8
}

func (m *RAM64) Tick(in gate.Word, load bool, address [6]bool) {
	low := [3]bool(address[0:3])  // which register inside the block
	high := [3]bool(address[3:6]) // which block

	a, b, c, d, e, f, g, h := gate.DMux8Way(load, high)
	loads := [8]bool{a, b, c, d, e, f, g, h}

	for i := range m.blocks {
		m.blocks[i].Tick(in, loads[i], low)
	}
}

func (m *RAM64) Tock() {
}

func (m *RAM64) Out(address [6]bool) gate.Word {
	return gate.Word{}
}
