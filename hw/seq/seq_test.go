package seq

import (
	"testing"

	"github.com/Jack4Code/nand2go/internal/hacktest"
)

func TestDFF(t *testing.T) {
	var d DFF
	d.Tick(true)
	if d.Out() != false {
		t.Fatal("output should not change on the tick")
	}
	d.Tock()
	if d.Out() != true {
		t.Fatal("output should be true after the tock")
	}
}

func TestBit(t *testing.T) {
	var b Bit
	hacktest.Run(t, "3/a/Bit.cmp", func(t *testing.T, r hacktest.Row) {
		if r.IsTick(t) {
			b.Tick(r.Bit(t, "in"), r.Bit(t, "load"))
		} else {
			b.Tock()
		}
		r.CheckBit(t, "out", b.Out())
	})
}

func TestRegister(t *testing.T) {
	var reg Register
	hacktest.Run(t, "3/a/Register.cmp", func(t *testing.T, r hacktest.Row) {
		if r.IsTick(t) {
			reg.Tick(r.Word(t, "in"), r.Bit(t, "load"))
		} else {
			reg.Tock()
		}
		r.CheckWord(t, "out", reg.Out())
	})
}

func TestPC(t *testing.T) {
	var pc PC
	hacktest.Run(t, "3/a/PC.cmp", func(t *testing.T, r hacktest.Row) {
		if r.IsTick(t) {
			pc.Tick(r.Word(t, "in"), r.Bit(t, "load"), r.Bit(t, "inc"), r.Bit(t, "reset"))
		} else {
			pc.Tock()
		}
		r.CheckWord(t, "out", pc.Out())
	})
}
