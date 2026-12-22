package provenance

import (
	"bytes"
	"testing"
)

func BenchmarkCapture(b *testing.B) {
	tests := []struct {
		name string
		size int
	}{
		{"64KiB", 64 << 10},
		{"1MiB", 1 << 20},
		{"8MiB", 8 << 20},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			content := bytes.Repeat(
				[]byte("a"),
				tt.size,
			)

			b.SetBytes(int64(tt.size))
			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				artifact, err := Capture(
					bytes.NewReader(content),
				)

				if err != nil {
					b.Fatal(err)
				}

				if artifact.Size() != tt.size {
					b.Fatal("incorrect size")
				}
			}
		})
	}
}
