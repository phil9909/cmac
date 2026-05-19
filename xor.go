// Copyright (c) 2016 Andreas Auernhammer. All rights reserved.
// Use of this source code is governed by a license that can be
// found in the LICENSE file.

package cmac

import "crypto/subtle"

// xor xors the bytes in dst with src and writes the result to dst.
// The destination is assumed to have enough space.
func xor(dst, src []byte) {
	subtle.XORBytes(dst, dst, src)
}
