package backend

import "bytes"

type boundedBuffer struct {
	buffer   bytes.Buffer
	limit    int
	overflow bool
}

func newBoundedBuffer(limit int) *boundedBuffer {
	return &boundedBuffer{
		limit: limit,
	}
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	total := len(p)
	remaining := b.limit - b.buffer.Len()

	if remaining <= 0 {
		if total > 0 {
			b.overflow = true
		}

		return total, nil
	}

	if total > remaining {
		b.overflow = true
		p = p[:remaining]
	}

	_, err := b.buffer.Write(p)
	if err != nil {
		return 0, err
	}

	return total, nil
}

func (b *boundedBuffer) Bytes() []byte {
	return b.buffer.Bytes()
}

func (b *boundedBuffer) Overflowed() bool {
	return b.overflow
}
