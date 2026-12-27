package patcher

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

// Minimal PE32+ with RIP-relative LEAs pointing into the supplied .rdata.
func expiryFixture(metadata string, targets ...int) []byte {
	data := make([]byte, 0x600+len(metadata))
	put16 := func(i, n int) { binary.LittleEndian.PutUint16(data[i:], uint16(n)) }
	put32 := func(i, n int) { binary.LittleEndian.PutUint32(data[i:], uint32(n)) }
	copy(data, "MZ")
	put32(0x3c, 0x80)
	copy(data[0x80:], "PE")
	put16(0x84, peMachineAMD64)
	put16(0x86, 2)
	put16(0x94, 240)
	put16(0x98, 0x20b)
	section := func(entry int, name string, rva, offset, size int) {
		copy(data[entry:], name)
		put32(entry+8, size)
		put32(entry+12, rva)
		put32(entry+16, size)
		put32(entry+20, offset)
	}
	section(0x188, ".text", 0x1000, 0x400, 512)
	put32(0x188+36, 0x60000020)
	section(0x188+40, ".rdata", 0x3000, 0x600, len(metadata))
	copy(data[0x600:], metadata)
	for i, target := range targets {
		pc := 7 * i
		copy(data[0x400+pc:], []byte{0x48, 0x8d, 0x05})
		put32(0x400+pc+3, 0x3000+target-(0x1000+pc+7))
	}
	return data
}

func TestPatchBuildExpiry(t *testing.T) {
	const old = "release/phoenix_desktop0.1.0-dev.20261220045957"
	const stable = "release/phoenix_desktop/stable0.1.0-dev.20261220045957.2026-12-18.gc5566663380"
	const stamp = "1797742797"
	for _, tc := range []struct {
		name, metadata string
		refs           []int
		want           int
	}{
		{"legacy", stamp + old, []int{0}, 0},
		{"stable", stamp + "0876b7ae721daenv20261220" + stable, []int{0}, 0},
		{"moved after marker", stable + string(make([]byte, 128)) + stamp, []int{len(stable) + 128}, len(stable) + 128},
		{"duplicate references", stamp + stamp + stable, []int{10, 10}, 10},
		{"clock skew", "1797742795" + old, []int{0}, 0},
		{"no reference", stamp + stable, nil, -1},
		{"wrong reference", stamp + stable, []int{1}, -1},
		{"truncated", stamp + "release/phoenix_desktop/stable0.1.0-dev.2026", []int{0}, -1},
		{"ambiguous", stamp + stamp + stable, []int{0, 10}, -2},
		{"different markers", stamp + "1797742798" + old + stable, []int{0, 10}, -2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := expiryFixture(tc.metadata, tc.refs...)
			want := bytes.Clone(data)
			off, err := PatchBuildExpiry(data)
			if tc.want < 0 {
				if err == nil || errors.Is(err, errAmbiguousCommitTime) != (tc.want == -2) {
					t.Fatalf("unexpected error: %v", err)
				}
			} else {
				if err != nil || off != 0x600+tc.want {
					t.Fatalf("offset=%#x err=%v", off, err)
				}
				copy(want[off:], "4102444800")
			}
			if !bytes.Equal(data, want) {
				t.Fatal("unexpected PE changes")
			}
		})
	}
}
