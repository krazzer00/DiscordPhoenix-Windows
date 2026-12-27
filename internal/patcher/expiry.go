package patcher

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

const (
	phoenixReleaseMarker = "release/phoenix_desktop0.1.0-dev."
	phoenixStableMarker  = "release/phoenix_desktop/stable0.1.0-dev."
	buildLayout          = "20060102150405"
	// 2100-01-01 00:00:00 UTC — exact 10 ASCII digits, keeps .rdata layout identical.
	futureCommitTimestamp = "4102444800"
)

var errAmbiguousCommitTime = errors.New("multiple Phoenix commit_time candidates referenced from .text")

// PatchBuildExpiry replaces the embedded build commit_time Unix timestamp string in .rdata
// with 4102444800 (2100-01-01 UTC) so the 14-day Phoenix build expiry timer never triggers.
func PatchBuildExpiry(data []byte) (int, error) {
	img, err := ReadPE64(data)
	if err != nil {
		return 0, err
	}
	if img.Machine != peMachineAMD64 {
		return 0, fmt.Errorf("Phoenix host PE architecture 0x%x does not match x86_64", img.Machine)
	}

	code, err := img.Section(".text", true)
	if err != nil {
		return 0, err
	}
	rodata, err := img.Section(".rdata", false)
	if err != nil {
		return 0, err
	}

	off, err := locateCommitTime(code, rodata)
	if err != nil {
		return 0, err
	}
	copy(rodata.Bytes[off:], futureCommitTimestamp)
	return int(rodata.FileOffset) + off, nil
}

func locateCommitTime(code, rodata *Section) (int, error) {
	timestamps := make(map[string]struct{})
	for _, marker := range []string{phoenixReleaseMarker, phoenixStableMarker} {
		for _, pos := range ByteSequenceOffsets(rodata.Bytes, []byte(marker)) {
			tail := rodata.Bytes[pos+len(marker):]
			if len(tail) < len(buildLayout) {
				continue
			}
			build, err := time.Parse(buildLayout, string(tail[:len(buildLayout)]))
			if err != nil {
				continue
			}
			// Preserve the original two-second tolerance for build metadata.
			for delta := int64(-2); delta <= 2; delta++ {
				stamp := strconv.FormatInt(build.Unix()+delta, 10)
				if len(stamp) == len(futureCommitTimestamp) && stamp[0] != '-' {
					timestamps[stamp] = struct{}{}
				}
			}
		}
	}

	// Rust strings may be packed together without delimiters, in either order.
	slots := make(map[uint64]struct{})
	for stamp := range timestamps {
		for _, off := range ByteSequenceOffsets(rodata.Bytes, []byte(stamp)) {
			slots[rodata.Address+uint64(off)] = struct{}{}
		}
	}
	if len(slots) != 0 {
		refs := FindX64References(code, slots)
		if len(refs) > 0 {
			target := refs[0].Target
			for _, ref := range refs[1:] {
				if ref.Target != target {
					return 0, errAmbiguousCommitTime
				}
			}
			return int(target - rodata.Address), nil
		}
	}
	return 0, errors.New("could not locate embedded Phoenix commit_time timestamp in .rdata")
}
