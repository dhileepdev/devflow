package backend

import "testing"

func TestBoundedBuffer(t *testing.T) {
	buffer := newBoundedBuffer(5)

	n, err := buffer.Write([]byte("abc"))

	if err != nil || n != 3 {
		t.Fatal("unexpected write result")
	}

	if buffer.Overflowed() {
		t.Fatal("unexpected overflow")
	}

	n, err = buffer.Write([]byte("defgh"))

	if err != nil || n != 5 {
		t.Fatal("unexpected overflow write result")
	}

	if string(buffer.Bytes()) != "abcde" {
		t.Fatal("incorrect retained content")
	}

	if !buffer.Overflowed() {
		t.Fatal("overflow was not detected")
	}
}

func TestBoundedBufferExactLimit(t *testing.T) {
	buffer := newBoundedBuffer(4)

	_, err := buffer.Write([]byte("abcd"))

	if err != nil {
		t.Fatal(err)
	}

	if buffer.Overflowed() {
		t.Fatal("exact limit should be accepted")
	}
}

func TestBoundedBufferZeroLimit(t *testing.T) {
	buffer := newBoundedBuffer(0)

	_, err := buffer.Write([]byte("data"))

	if err != nil {
		t.Fatal(err)
	}

	if len(buffer.Bytes()) != 0 {
		t.Fatal("unexpected retained bytes")
	}

	if !buffer.Overflowed() {
		t.Fatal("expected overflow")
	}
}
