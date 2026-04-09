package storebox

import (
	"bufio"
	"net"
	"sync"

	"github.com/valyala/bytebufferpool"
)

var lenPool = sync.Pool{
	New: func() interface{} {
		return &[4]byte{}
	},
}

var msgLenPool bytebufferpool.Pool
var msgBufPool bytebufferpool.Pool

var readerPool sync.Pool

func acquireReader(conn net.Conn) *bufio.Reader {
	v := readerPool.Get()
	if v == nil {
		return bufio.NewReaderSize(conn, 1024*4)
	}
	br := v.(*bufio.Reader)
	br.Reset(conn)
	return br
}

func releaseReader(br *bufio.Reader) {
	readerPool.Put(br)
}
