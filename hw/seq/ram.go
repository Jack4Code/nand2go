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
	for i := range m.blocks {
		m.blocks[i].Tock()
	}
}

func (m *RAM64) Out(address [6]bool) gate.Word {
	low := [3]bool(address[0:3])  // which register inside the block
	high := [3]bool(address[3:6]) // Which block

	return gate.Mux8Way16(m.blocks[0].Out(low), m.blocks[1].Out(low), m.blocks[2].Out(low),
		m.blocks[3].Out(low), m.blocks[4].Out(low),
		m.blocks[5].Out(low), m.blocks[6].Out(low), m.blocks[7].Out(low), high)
}

type RAM512 struct {
	blocks [8]RAM64
}

func (m *RAM512) Tick(in gate.Word, load bool, address [9]bool) {
	low := [6]bool(address[0:6])  // which word inside the block
	high := [3]bool(address[6:9]) // which block

	a, b, c, d, e, f, g, h := gate.DMux8Way(load, high)
	loads := [8]bool{a, b, c, d, e, f, g, h}

	for i := range m.blocks {
		m.blocks[i].Tick(in, loads[i], low)
	}
}

func (m *RAM512) Tock() {
	for i := range m.blocks {
		m.blocks[i].Tock()
	}
}

func (m *RAM512) Out(address [9]bool) gate.Word {
	low := [6]bool(address[0:6])  // which word inside the block
	high := [3]bool(address[6:9]) // which block

	return gate.Mux8Way16(m.blocks[0].Out(low), m.blocks[1].Out(low), m.blocks[2].Out(low),
		m.blocks[3].Out(low), m.blocks[4].Out(low),
		m.blocks[5].Out(low), m.blocks[6].Out(low), m.blocks[7].Out(low), high)
}

// RAM4K holds 4096 words, in eight blocks of 512.
type RAM4K struct {
	blocks [8]RAM512
}

func (m *RAM4K) Tick(in gate.Word, load bool, address [12]bool) {
	low := [9]bool(address[0:9])   // which word inside the block
	high := [3]bool(address[9:12]) // which block

	a, b, c, d, e, f, g, h := gate.DMux8Way(load, high)
	loads := [8]bool{a, b, c, d, e, f, g, h}

	for i := range m.blocks {
		m.blocks[i].Tick(in, loads[i], low)
	}
}

func (m *RAM4K) Tock() {
	for i := range m.blocks {
		m.blocks[i].Tock()
	}
}

func (m *RAM4K) Out(address [12]bool) gate.Word {
	low := [9]bool(address[0:9])   // which word inside the block
	high := [3]bool(address[9:12]) // which block

	return gate.Mux8Way16(m.blocks[0].Out(low), m.blocks[1].Out(low), m.blocks[2].Out(low),
		m.blocks[3].Out(low), m.blocks[4].Out(low),
		m.blocks[5].Out(low), m.blocks[6].Out(low), m.blocks[7].Out(low), high)
}

// RAM16K holds 16384 words, in four blocks of 4096.
type RAM16K struct {
	blocks [4]RAM4K
}

func (m *RAM16K) Tick(in gate.Word, load bool, address [14]bool) {
	low := [12]bool(address[0:12])  // which word inside the block
	high := [2]bool(address[12:14]) // which block

	a, b, c, d := gate.DMux4Way(load, high)
	loads := [4]bool{a, b, c, d}

	for i := range m.blocks {
		m.blocks[i].Tick(in, loads[i], low)
	}
}

func (m *RAM16K) Tock() {
	for i := range m.blocks {
		m.blocks[i].Tock()
	}
}

func (m *RAM16K) Out(address [14]bool) gate.Word {
	low := [12]bool(address[0:12])  // which word inside the block
	high := [2]bool(address[12:14]) // which block

	return gate.Mux4Way16(m.blocks[0].Out(low), m.blocks[1].Out(low),
		m.blocks[2].Out(low), m.blocks[3].Out(low), high)
}
