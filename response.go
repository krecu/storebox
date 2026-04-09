package storebox

import (
	"fmt"
	"sync"

	flatbuffers "github.com/google/flatbuffers/go"
	"github.com/krotix/rita.ai/x/storebox/command"
	"github.com/valyala/bytebufferpool"
)

type Status uint

const (
	OK Status = iota + 1
	NF
	ER
)

var (
	responsePool      sync.Pool
	responseBodyPool  bytebufferpool.Pool
	responseErrorPool bytebufferpool.Pool
)

var (
	ErrBadStatus = fmt.Errorf("bad status")
)

type Response struct {
	Status Status
	body   *bytebufferpool.ByteBuffer
	error  *bytebufferpool.ByteBuffer
	len    [4]byte
}

func (r *Response) Reset() {
	r.Status = 0
	r.len = [4]byte{}
	r.body.Reset()
	r.error.Reset()
}

func (r *Response) Body() []byte {
	return r.body.Bytes()
}

func (r *Response) SetBody(val []byte) {
	r.body.Write(val)
}

func (r *Response) Error() []byte {
	return r.error.Bytes()
}

func (r *Response) SetError(val []byte) {
	r.error.Write(val)
}

func (r *Response) SetStatus(val Status) {
	r.Status = val
}

func (r *Response) Marshal() ([]byte, error) {

	builder := AcquireBuilder()
	defer ReleaseBuilder(builder)

	var errorOffset flatbuffers.UOffsetT
	if r.error != nil && r.error.Len() > 0 {
		errorOffset = builder.CreateByteVector(r.error.Bytes())
	}

	var valueOffset flatbuffers.UOffsetT
	if r.body != nil && r.body.Len() > 0 {
		valueOffset = builder.CreateByteVector(r.body.Bytes())
	}

	command.ResponseStart(builder)
	command.ResponseAddStatus(builder, command.Status(r.Status))

	if valueOffset > 0 {
		command.ResponseAddValue(builder, valueOffset)
	}
	if errorOffset > 0 {
		command.ResponseAddError(builder, errorOffset)
	}

	end := command.ResponseEnd(builder)
	builder.Finish(end)

	buf := builder.FinishedBytes()
	ReleaseBuilder(builder)

	return buf, nil
}

func (r *Response) Unmarshal(data []byte) error {

	fb := command.GetRootAsResponse(data, 0)
	r.Status = Status(fb.Status())
	if r.Status == 0 {
		return ErrBadStatus
	}

	if fb.ErrorLength() > 0 {
		_, _ = r.error.Write(fb.ErrorBytes())
	}

	if fb.ValueLength() > 0 {
		_, _ = r.body.Write(fb.ValueBytes())
	} else {
		return ErrBadBody
	}

	return nil
}

func AcquireResponse() *Response {
	v := responsePool.Get()
	if v == nil {
		return &Response{
			error: responseErrorPool.Get(),
			body:  responseBodyPool.Get(),
		}
	}
	return v.(*Response)
}

func ReleaseResponse(res *Response) {
	res.Reset()
	responsePool.Put(res)
}
