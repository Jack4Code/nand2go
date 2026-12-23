package seq

import "github.com/Jack4Code/nand2go/hw/gate"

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
