package storebox

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/k0kubun/pp"
	"github.com/panjf2000/ants/v2"
	"github.com/panjf2000/gnet/v2"
	"github.com/valyala/bytebufferpool"
)

var (
	ErrNotFound = errors.New("key not found")
)

var contextPool sync.Pool

func AcquireContext() *Context {
	v := contextPool.Get()
	if v == nil {
		return &Context{
			buffer: bytebufferpool.Get(),
		}
	}
	return v.(*Context)
}

func ReleaseContext(ctx *Context) {
	if ctx.request != nil {
		ReleaseRequest(ctx.request)
	}
	if ctx.response != nil {
		ReleaseResponse(ctx.response)
	}
	if ctx.buffer != nil {
		bytebufferpool.Put(ctx.buffer)
	}
	ctx.connection = nil
	contextPool.Put(ctx)
}

type Server struct {
	gnet.BuiltinEventEngine
	addr   string
	store  Store
	pool   *ants.Pool
	engine gnet.Engine
}

type Context struct {
	connection gnet.Conn
	request    *Request
	response   *Response
	buffer     *bytebufferpool.ByteBuffer
}

func NewServer(addr string, workerCount int, store Store) (*Server, error) {

	pool, err := ants.NewPool(workerCount,
		ants.WithExpiryDuration(10*time.Second),
		ants.WithPreAlloc(true),
		ants.WithNonblocking(false),
	)
	if err != nil {
		return nil, err
	}

	server := &Server{
		store: store,
		pool:  pool,
		addr:  addr,
	}

	return server, nil
}

func (s *Server) Start() error {
	return gnet.Run(s, "tcp://"+s.addr,
		gnet.WithMulticore(true),
		gnet.WithReusePort(true),
		gnet.WithTCPKeepAlive(time.Minute*5),
		gnet.WithLoadBalancing(gnet.RoundRobin),
	)
}

func (s *Server) Stop() error {
	return s.engine.Stop(context.Background())
}

func (s *Server) OnBoot(eng gnet.Engine) (action gnet.Action) {
	log.Printf("Server started on %s with %d workers", s.addr, s.pool.Cap())
	s.engine = eng
	return gnet.None
}

func (s *Server) OnShutdown(eng gnet.Engine) {
	log.Println("Server shutting down...")
	s.pool.Release()
}

func (s *Server) OnTraffic(conn gnet.Conn) gnet.Action {

	req, err := parse(conn)
	if err != nil {
		log.Printf("request: %v", err)
		return gnet.Close
	}

	ctx := AcquireContext()
	ctx.connection = conn
	ctx.request = req

	if err := s.pool.Submit(func() { s.process(ctx) }); err != nil {
		log.Printf("process: %v", err)
		return gnet.Close
	}

	return gnet.None
}

const lenSize = 4

func parse(conn gnet.Conn) (*Request, error) {

	// читаем длину сообщения
	lenBuf, err := conn.Next(lenSize)
	if err != nil {
		return nil, err
	} else if len(lenBuf) < lenSize {
		pp.Fatal(1111)
		return nil, fmt.Errorf("bad length buf")
	}

	// парсим длину
	msgLen := binary.LittleEndian.Uint32(lenBuf)
	if msgLen == 0 {
		pp.Fatal(2)
		return nil, fmt.Errorf("bad length size")
	}

	// парсим тело
	msgBuf, err := conn.Next(int(msgLen))
	if err != nil {
		pp.Fatal(err)
		return nil, fmt.Errorf("read err: %s", err)
	}

	// распакуем
	req := AcquireRequest()
	if err := req.Unmarshal(msgBuf); err != nil {
		pp.Fatal(err)
		return nil, fmt.Errorf("parse err: %s", err)
	}

	return req, nil
}

var constRes = []byte("OK")

func (s *Server) process(ctx *Context) {

	defer ReleaseContext(ctx)
	response := AcquireResponse()
	response.SetBody(constRes)
	response.SetStatus(OK)

	msgBuf, err := response.Marshal()
	if err != nil {
		log.Printf("Failed to marshal response: %v", err)
		return
	}

	ctx.buffer.Reset()

	lenBytes := [4]byte{} // массив в стеке
	binary.LittleEndian.PutUint32(lenBytes[:], uint32(len(msgBuf)))
	ctx.buffer.Write(lenBytes[:])
	ctx.buffer.Write(msgBuf)

	// отправляем
	if _, err := ctx.connection.Write(ctx.buffer.Bytes()); err != nil {
		log.Printf("write err: %v", err)
	}
}
