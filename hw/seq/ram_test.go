package seq

import (
	"testing"

	"github.com/Jack4Code/nand2go/internal/hacktest"
)

func TestRAM8(t *testing.T) {
	var ram RAM8
	hacktest.Run(t, "3/a/RAM8.cmp", func(t *testing.T, r hacktest.Row) {
		address := [3]bool(r.Bits(t, "address", 3))
		if r.IsTick(t) {
			ram.Tick(r.Word(t, "in"), r.Bit(t, "load"), address)
		} else {
			ram.Tock()
		}
		r.CheckWord(t, "out", ram.Out(address))
	})
}

func TestRAM64(t *testing.T) {
	var ram RAM64
	hacktest.Run(t, "3/a/RAM64.cmp", func(t *testing.T, r hacktest.Row) {
		address := [6]bool(r.Bits(t, "address", 6))
		if r.IsTick(t) {
			ram.Tick(r.Word(t, "in"), r.Bit(t, "load"), address)
		} else {
			ram.Tock()
		}
		r.CheckWord(t, "out", ram.Out(address))
	})
}

func TestRAM512(t *testing.T) {
	ram := new(RAM512)
	hacktest.Run(t, "3/b/RAM512.cmp", func(t *testing.T, r hacktest.Row) {
		address := [9]bool(r.Bits(t, "address", 9))
		if r.IsTick(t) {
			ram.Tick(r.Word(t, "in"), r.Bit(t, "load"), address)
		} else {
			ram.Tock()
		}
		r.CheckWord(t, "out", ram.Out(address))
	})
}

func TestRAM4K(t *testing.T) {
	ram := new(RAM4K)
	hacktest.Run(t, "3/b/RAM4K.cmp", func(t *testing.T, r hacktest.Row) {
		address := [12]bool(r.Bits(t, "address", 12))
		if r.IsTick(t) {
			ram.Tick(r.Word(t, "in"), r.Bit(t, "load"), address)
		} else {
			ram.Tock()
		}
		r.CheckWord(t, "out", ram.Out(address))
	})
}

func TestRAM16K(t *testing.T) {
	ram := new(RAM16K)
	hacktest.Run(t, "3/b/RAM16K.cmp", func(t *testing.T, r hacktest.Row) {
		address := [14]bool(r.Bits(t, "address", 14))
		if r.IsTick(t) {
			ram.Tick(r.Word(t, "in"), r.Bit(t, "load"), address)
		} else {
			ram.Tock()
		}
		r.CheckWord(t, "out", ram.Out(address))
	})
}
