// Package koreader holds what Tippani must reproduce exactly to be understood by a KOReader.
//
// Today that is one function: the partial MD5 KOReader names a book file by. The same bytes hash
// the same on every device, which is what lets a position, a note and a shelf entry find their
// book without trusting a file name. Pure: it opens nothing and writes nothing.
package koreader

import (
	"crypto/md5"
	"encoding/hex"
	"io"
)

// sampleSize is how much KOReader reads at each offset.
const sampleSize = 1024

// PartialMD5 is KOReader's util.partialMD5 over the file r reads, size bytes long (r may be
// a file or a byte slice, and is never read past size).
//
// KOReader reads one 1 KiB sample at each offset 1024 << (2*i) for i = -1..10 and hashes the
// samples one after another, stopping at the first offset past the end of the file. For i = -1
// its shift count is -2, which LuaJIT's bit.lshift masks to 30, and 1024 << 30 does not fit in
// 32 bits: the first offset is 0, not a quarter of 1024. So the offsets are 0, 1 KiB, 4 KiB,
// 16 KiB ... 1 GiB. A short last sample is hashed as it is; an empty file hashes nothing.
//
// About twelve kilobytes are read however large the file is.
func PartialMD5(r io.ReaderAt, size int64) (string, error) {
	h := md5.New()
	buf := make([]byte, sampleSize)
	for i := -1; i <= 10; i++ {
		var off int64
		if i >= 0 {
			off = int64(sampleSize) << uint(2*i)
		}
		if off >= size {
			break
		}
		want := int64(sampleSize)
		if size-off < want {
			want = size - off
		}
		n, err := r.ReadAt(buf[:want], off)
		if int64(n) < want {
			if err == nil || err == io.EOF {
				err = io.ErrUnexpectedEOF // the file shrank under us: an answer would be about no file at all
			}
			return "", err
		}
		h.Write(buf[:n])
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
