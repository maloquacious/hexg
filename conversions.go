// Copyright (c) 2025 Michael D Henderson. All rights reserved.

package hexg

import (
	"fmt"
	"strconv"
)

// maxConciseLen is the longest Hex.ConciseString: three signed 64-bit integers.
const maxConciseLen = 3 * len("-9223372036854775808")

// String returns the coordinates formatted as "(q, r, s)".
func (h Hex) String() string {
	return fmt.Sprintf("(%d, %d, %d)", h.q, h.r, h.s)
}

// ConciseString returns the coordinates with signs.
// It returns the coordinates formatted as "+q+r+s".
func (h Hex) ConciseString() string {
	var buf [maxConciseLen]byte
	return string(h.appendConcise(buf[:0]))
}

// appendConcise appends h formatted as "+q+r+s", matching fmt's "%+d%+d%+d".
func (h Hex) appendConcise(dst []byte) []byte {
	for _, n := range [3]int{h.q, h.r, h.s} {
		if n >= 0 {
			dst = append(dst, '+')
		}
		dst = strconv.AppendInt(dst, int64(n), 10)
	}
	return dst
}
