package sroar

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func taskReczzValidationBuffer(t *testing.T) []byte {
	bm := NewBitmap()
	for _, x := range []uint64{1, 1 << 16, (3 << 16) | 7, 5 << 16} {
		bm.Set(x)
	}
	buf := bm.ToBufferWithCopy()
	require.NotNil(t, buf)
	return buf
}

func TestTaskReczzFromBufferValidation(t *testing.T) {
	t.Run("valid buffer", func(t *testing.T) {
		require.NotNil(t, FromBuffer(taskReczzValidationBuffer(t)))
	})

	t.Run("odd length", func(t *testing.T) {
		buf := taskReczzValidationBuffer(t)
		require.Nil(t, FromBuffer(buf[:len(buf)-1]))
	})

	t.Run("node size beyond buffer", func(t *testing.T) {
		buf := taskReczzValidationBuffer(t)
		du := toUint16Slice(buf)
		keys := toUint64Slice(du[:4])
		keys[indexNodeSize] = uint64(len(du) + 1)
		require.Nil(t, FromBuffer(buf))
	})

	t.Run("key count exceeds key node", func(t *testing.T) {
		buf := taskReczzValidationBuffer(t)
		du := toUint16Slice(buf)
		x := toUint64Slice(du[:4])[indexNodeSize]
		keys := toUint64Slice(du[:x])
		keys[indexNumKeys] = math.MaxUint64
		require.Nil(t, FromBuffer(buf))
	})

	t.Run("container offset beyond buffer", func(t *testing.T) {
		buf := taskReczzValidationBuffer(t)
		du := toUint16Slice(buf)
		x := toUint64Slice(du[:4])[indexNodeSize]
		keys := toUint64Slice(du[:x])
		keys[valOffset(0)] = uint64(len(du) + 1)
		require.Nil(t, FromBuffer(buf))
	})

	t.Run("container offset in key node", func(t *testing.T) {
		buf := taskReczzValidationBuffer(t)
		du := toUint16Slice(buf)
		x := toUint64Slice(du[:4])[indexNodeSize]
		keys := toUint64Slice(du[:x])
		keys[valOffset(0)] = 0
		require.Nil(t, FromBuffer(buf))
	})

	t.Run("truncated container", func(t *testing.T) {
		buf := taskReczzValidationBuffer(t)
		du := toUint16Slice(buf)
		x := toUint64Slice(du[:4])[indexNodeSize]
		keys := toUint64Slice(du[:x])
		offset := keys[valOffset(0)]
		cut := (offset + uint64(startIdx)) * 2
		require.Nil(t, FromBuffer(buf[:cut]))
	})
}

func TestTaskReczzFromBufferTruncatedDoesNotPanic(t *testing.T) {
	buf := taskReczzValidationBuffer(t)
	for i := 0; i <= len(buf); i++ {
		var bm *Bitmap
		require.NotPanics(t, func() {
			bm = FromBuffer(buf[:i])
		})
		if bm == nil {
			continue
		}
		require.NotPanics(t, func() {
			bm.IsEmpty()
			bm.GetCardinality()
			bm.ToArray()
			bm.Contains(1)
		})
	}
}

func TestTaskReczzFromBufferDoesNotCopy(t *testing.T) {
	buf := taskReczzValidationBuffer(t)
	bm := FromBuffer(buf)
	require.NotNil(t, bm)

	buf16 := toUint16Slice(buf)
	require.Same(t, &buf16[0], &bm.data[0])
	require.Same(t, &buf[0], &bm._ptr[0])
}

func TestTaskReczzFromBufferAcceptsBufferSlack(t *testing.T) {
	buf := taskReczzValidationBuffer(t)
	require.NotNil(t, FromBuffer(append(buf, make([]byte, 64)...)))

	// Spare key slots and non-monotonic container offsets are valid parts of the
	// on-disk layout and must not be rejected by validation.
	bm := NewBitmapWith(8)
	bm.Set(5<<16 | 1)
	bm.Set(1<<16 | 1)
	bm.Set(3<<16 | 1)
	require.NotNil(t, FromBuffer(bm.ToBuffer()))

	// Reset can leave the node size larger than the number of key slots in use.
	bm = NewBitmap()
	for i := uint64(0); i < 10; i++ {
		bm.Set(i << 16)
	}
	bm.And(nil)
	bm.Set(1)
	require.NotNil(t, FromBuffer(bm.ToBuffer()))
}
