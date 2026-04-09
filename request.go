package storebox

import (
	"fmt"
	"sync"

	flatbuffers "github.com/google/flatbuffers/go"
	"github.com/krotix/rita.ai/x/storebox/command"
	"github.com/valyala/bytebufferpool"
)

type Operation uint

const (
	Get Operation = iota + 1
	Set
	Del
)

var (
	requestPool     sync.Pool
	requestBodyPool bytebufferpool.Pool
	requestKeyPool  bytebufferpool.Pool
)

var (
	ErrBadOperation = fmt.Errorf("bad operation")
	ErrBadKey       = fmt.Errorf("bad key")
	ErrBadBody      = fmt.Errorf("bad body")
)

type Request struct {
	Operation Operation
	key       *bytebufferpool.ByteBuffer
	body      *bytebufferpool.ByteBuffer
}

func (r *Request) Body() []byte {
	return r.body.Bytes()
}

func (r *Request) SetBody(val []byte) {
	r.body.Write(val)
}

func (r *Request) Key() []byte {
	return r.key.Bytes()
}

func (r *Request) SetKey(val []byte) {
	r.key.Write(val)
}

func (r *Request) Reset() {
	r.Operation = 0
	r.key.Reset()
	r.body.Reset()
}

func (r *Request) Marshal() ([]byte, error) {

	builder := AcquireBuilder()

	var keyOffset flatbuffers.UOffsetT
	if r.key != nil && r.key.Len() > 0 {
		keyOffset = builder.CreateByteVector(r.key.Bytes())
	}

	var valueOffset flatbuffers.UOffsetT
	if r.body != nil && r.body.Len() > 0 {
		valueOffset = builder.CreateByteVector(r.body.Bytes())
	}

	command.RequestStart(builder)
	command.RequestAddOperation(builder, command.Operation(r.Operation))

	if keyOffset > 0 {
		command.RequestAddKey(builder, keyOffset)
	}
	if valueOffset > 0 {
		command.RequestAddValue(builder, valueOffset)
	}
	end := command.RequestEnd(builder)
	builder.Finish(end)

	buf := builder.FinishedBytes()
	ReleaseBuilder(builder)

	return buf, nil
}

func (r *Request) Unmarshal(data []byte) error {
	fb := command.GetRootAsRequest(data, 0)
	r.Operation = Operation(fb.Operation())
	if r.Operation == 0 {
		return ErrBadOperation
	}

	if fb.KeyLength() > 0 {
		_, _ = r.key.Write(fb.KeyBytes())
	} else {
		return ErrBadKey
	}

	if fb.ValueLength() > 0 {
		_, _ = r.body.Write(fb.ValueBytes())
	}

	return nil
}

func AcquireRequest() *Request {
	v := requestPool.Get()
	if v == nil {
		return &Request{
			key:  requestKeyPool.Get(),
			body: requestBodyPool.Get(),
		}
	}
	return v.(*Request)
}

func ReleaseRequest(req *Request) {
	req.Reset()
	requestPool.Put(req)
}
