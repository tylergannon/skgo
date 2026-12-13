// Package kithash reproduces SvelteKit's djb2 string hash.
//
// Ported from `packages/kit/src/utils/hash.js`: the hash walks the string's
// UTF-16 code units backwards, and the result is the unsigned 32-bit value in
// base 36. Remote function ids are `Kit(vite-root-relative posix path)` joined
// to the export name with a slash.
package kithash

import (
	"strconv"
	"unicode/utf16"
)

// Kit hashes a string the way kit's utils/hash.js does.
func Kit(s string) string {
	units := utf16.Encode([]rune(s))

	h := int32(5381)
	for i := len(units) - 1; i >= 0; i-- {
		h = int32(int64(h)*33) ^ int32(units[i])
	}

	return strconv.FormatUint(uint64(uint32(h)), 36)
}

// Bytes hashes UTF-8 response bytes the way Kit 3.4's page/hash_bytes.js
// does: MurmurHash3 x86-32, formatted as an unsigned base-36 integer.
func Bytes(bytes []byte) string {
	var h uint32
	words := len(bytes) / 4
	for i := 0; i < words; i++ {
		word := uint32(bytes[i*4]) | uint32(bytes[i*4+1])<<8 | uint32(bytes[i*4+2])<<16 | uint32(bytes[i*4+3])<<24
		h = mix(h, word)
	}

	rest := bytes[words*4:]
	var k uint32
	switch len(rest) {
	case 3:
		k ^= uint32(rest[2]) << 16
		fallthrough
	case 2:
		k ^= uint32(rest[1]) << 8
		fallthrough
	case 1:
		k ^= uint32(rest[0])
		k *= 0xcc9e2d51
		k = k<<15 | k>>17
		h ^= k * 0x1b873593
	}

	h ^= uint32(len(bytes))
	h = (h ^ h>>16) * 0x85ebca6b
	h = (h ^ h>>13) * 0xc2b2ae35
	h ^= h >> 16
	return strconv.FormatUint(uint64(h), 36)
}

func mix(hash, word uint32) uint32 {
	word *= 0xcc9e2d51
	word = word<<15 | word>>17
	hash ^= word * 0x1b873593
	hash = hash<<13 | hash>>19
	return hash*5 + 0xe6546b64
}
