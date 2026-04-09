package storebox

import (
	"sync"

	flatbuffers "github.com/google/flatbuffers/go"
)

const (
	requestSize = 1 << 10 // 1kb
)

var builderPool sync.Pool

func AcquireBuilder() *flatbuffers.Builder {
	b := builderPool.Get()
	if b == nil {
		b = flatbuffers.NewBuilder(requestSize)
		b.(*flatbuffers.Builder).Reset()
	}
	return b.(*flatbuffers.Builder)
}

func ReleaseBuilder(b *flatbuffers.Builder) {
	b.Reset()
	builderPool.Put(b)
}
