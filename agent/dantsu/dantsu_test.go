package dantsu

import (
	"bytes"
	"testing"
)

var (
	reset  = []byte{gs, 0x21, 0x00, gs, 0x42, 0x00, esc, 0x2d, 0x00, esc, 0x45, 0x00}
	resetB = []byte{gs, 0x21, 0x00, gs, 0x42, 0x00, esc, 0x2d, 0x00, esc, 0x45, 0x01}
	cut    = []byte{gs, 0x56, 0x42, 0x00}
)

func join(parts ...[]byte) []byte { return bytes.Join(parts, nil) }

func TestPlainLine(t *testing.T) {
	got := ToEscPos("[L]Hello")
	want := join([]byte{esc, 0x40}, []byte{esc, 0x61, 0, esc, 0x45, 0}, []byte("Hello"), []byte("\n"), reset, cut)
	if !bytes.Equal(got, want) {
		t.Fatalf("got % x\nwant % x", got, want)
	}
}

func TestBoldAndCentre(t *testing.T) {
	got := ToEscPos("[C]<b>Total</b> 10")
	want := join(
		[]byte{esc, 0x40},
		[]byte{esc, 0x61, 1, esc, 0x45, 0},
		[]byte{esc, 0x45, 1}, []byte("Total"), []byte{esc, 0x45, 0}, []byte(" 10"),
		[]byte("\n"), reset, cut,
	)
	if !bytes.Equal(got, want) {
		t.Fatalf("got % x\nwant % x", got, want)
	}
}

func TestSizeTallBold(t *testing.T) {
	got := ToEscPos("[L]<font size='tall'><b>2 x Pizza</b></font>")
	want := join(
		[]byte{esc, 0x40},
		[]byte{esc, 0x61, 0, esc, 0x45, 0},
		[]byte{gs, 0x21, 0x01, gs, 0x42, 0},
		[]byte{esc, 0x45, 1}, []byte("2 x Pizza"), []byte{esc, 0x45, 0},
		[]byte{gs, 0x21, 0x00, gs, 0x42, 0},
		[]byte("\n"), reset, cut,
	)
	if !bytes.Equal(got, want) {
		t.Fatalf("got % x\nwant % x", got, want)
	}
}

func TestDarknessLineIsNotPrintedAndMakesTextBold(t *testing.T) {
	got := ToEscPos("[L]<font darkness='1'></font>\n[L]Hi")
	want := join(
		[]byte{esc, 0x40},
		[]byte{esc, 0x61, 0, esc, 0x45, 1}, []byte("Hi"), []byte("\n"), resetB, cut,
	)
	if !bytes.Equal(got, want) {
		t.Fatalf("got % x\nwant % x", got, want)
	}
}

func TestDarkestAddsDoubleStrike(t *testing.T) {
	got := ToEscPos("[L]<font darkness='2'></font>\n[L]Hi")
	if !bytes.Contains(got, []byte{esc, 0x47, 1}) {
		t.Fatalf("double strike missing: % x", got)
	}
}

func TestImagesAreLeftOut(t *testing.T) {
	got := ToEscPos("[C]<img>https://x/y.png</img>")
	if bytes.Contains(got, []byte("https")) {
		t.Fatalf("image address was printed: % x", got)
	}
}
