// SPDX-License-Identifier: MIT

package engine

import (
	"encoding/binary"
	"hash/fnv"
)

// Seed derives a seed from a seed and the names that tell things apart: a session's key,
// a scenario's identifier, a state's identifier, the number of a visit. The FNV-1a hash
// of the standard library makes it. The same seed and the same names always give the same
// result, and every name is written with its length, so that no two sequences of names
// read the same.
func Seed(seed uint64, names ...string) uint64 {
	data := binary.BigEndian.AppendUint64(nil, seed)
	for _, name := range names {
		data = binary.AppendUvarint(data, uint64(len(name)))
		data = append(data, name...)
	}
	h := fnv.New64a()
	_, _ = h.Write(data) // the write of a hash never fails
	return h.Sum64()
}
