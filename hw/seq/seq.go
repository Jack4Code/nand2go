package seq

import (
	"github.com/Jack4Code/nand2go/hw/arith"
	"github.com/Jack4Code/nand2go/hw/gate"
)

// DFF outputs what its input was one clock cycle ago.
type DFF struct {
	next, out bool
}

func (d *DFF) Tick(in bool) { d.next = in }
func (d *DFF) Tock()        { d.out = d.next }
func (d *DFF) Out() bool    { return d.out }

// Bit holds one bit, and takes a new one when load is 1.
type Bit struct {
	dff DFF
}

func (b *Bit) Tick(in, load bool) {
	b.dff.Tick(gate.Mux(b.dff.Out(), in, load))
}

func (b *Bit) Tock()     { b.dff.Tock() }
func (b *Bit) Out() bool { return b.dff.Out() }

// Register holds one word, and takes a new one when load is 1.
type Register struct {
	bits [16]Bit
}

func (r *Register) Tick(in gate.Word, load bool) {
	for i := range r.bits {
		r.bits[i].Tick(in[i], load)
	}
}

func (r *Register) Tock() {
	for i := range r.bits {
		r.bits[i].Tock()
	}
}

func (r *Register) Out() gate.Word {
	var out gate.Word
	for i := range r.bits {
		out[i] = r.bits[i].Out()
	}
	return out
}

// PC holds the address of the current instruction.
type PC struct {
	reg Register
}

func (p *PC) Tick(in gate.Word, load, inc, reset bool) {
	next := p.reg.Out()
	next = gate.Mux16(next, arith.Inc16(next), inc)
	next = gate.Mux16(next, in, load)
	next = gate.Mux16(next, gate.Word{}, reset)
	p.reg.Tick(next, true)
}

func (p *PC) Tock()          { p.reg.Tock() }
func (p *PC) Out() gate.Word { return p.reg.Out() }
