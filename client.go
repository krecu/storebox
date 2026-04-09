package storebox

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"net"
	"sync/atomic"
	"time"

	"github.com/valyala/bytebufferpool"
)

var (
	ErrToManyReConnect = fmt.Errorf("too many reconnects")
	ErrServerClosed    = fmt.Errorf("server stoppped")
	ErrWriteLen        = errors.New("error write len")
	ErrWriteMsg        = errors.New("error write msg")
	ErrMarshal         = errors.New("failed to marshal request")
)

type Shard struct {
	addr   string
	pool   net.Conn
	active atomic.Bool
	retry  atomic.Int64
	stop   chan error
}

func newShard(addr string) *Shard {
	return &Shard{
		addr: addr,
		stop: make(chan error),
	}
}

func (s *Shard) conn() (net.Conn, error) {
	return s.pool, nil
}

func (s *Shard) maintain() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	// поддерживаем соединение
	for {
		select {
		case <-ticker.C:
			// если не смогли подключится выходим совсем
			if s.active.Load() {
				continue
			} else
			// если превысили ко-лво попыток
			if s.retry.Load() > 5 {
				s.stop <- ErrToManyReConnect
			} else
			// иначе пробуем пере-подключится
			if err := s.connect(); err != nil {
				s.retry.Add(1)
			} else {
				s.active.Store(true)
				s.retry.Store(0)
			}
		case err := <-s.stop:
			if err != nil {
				log.Printf("failed connection: %v", err)
			} else if err := s.pool.Close(); err != nil {
				log.Printf("close connection: %v", err)
			}
			return
		}
	}
}

func (s *Shard) connect() error {

	if s.pool != nil {
		if err := s.pool.Close(); err != nil {
			return err
		}
	}

	conn, err := net.DialTimeout("tcp", s.addr, time.Second)
	if err != nil {
		s.active.Store(false)
		return err
	}

	// keep-alive
	if tcpConn, ok := conn.(*net.TCPConn); ok {
		tcpConn.SetKeepAlive(true)
		tcpConn.SetKeepAlivePeriod(30 * time.Second)
	}

	s.pool = conn
	s.active.Store(true)

	return nil
}

type Client interface {
	Put(ctx context.Context, key, value []byte) error
	Get(ctx context.Context, key []byte) ([]byte, error)
	Del(ctx context.Context, key []byte) error
}

type KeepAliveClient struct {
	shards []*Shard
}

func NewKeepAliveClient(address []string) (*KeepAliveClient, error) {
	client := &KeepAliveClient{}

	// создаем все шарды
	for _, addr := range address {
		shard := newShard(addr)
		if err := shard.connect(); err != nil {
			continue
		} else {
			go shard.maintain()
		}
		client.shards = append(client.shards, shard)
	}

	if len(client.shards) == 0 {
		return nil, fmt.Errorf("no shards")
	}

	return client, nil
}

func (c *KeepAliveClient) Put(key, value []byte) error {
	return nil
}

func (c *KeepAliveClient) Get(key []byte) ([]byte, error) {

	req := AcquireRequest()
	defer ReleaseRequest(req)

	req.Operation = Get
	req.SetKey(key)

	msgBuf, err := req.Marshal()
	if err != nil {
		return nil, ErrMarshal
	}

	// общий буфер на все операции
	buffer := bytebufferpool.Get()
	defer bytebufferpool.Put(buffer)

	// формируем
	lenBuf := lenPool.Get().(*[4]byte)
	defer lenPool.Put(lenBuf)

	binary.LittleEndian.PutUint32(lenBuf[:], uint32(len(msgBuf)))

	buffer.Write(lenBuf[:])
	buffer.Write(msgBuf)

	// выбираем соединение
	conn, err := c.shards[0].conn()

	if err != nil {
		return nil, ErrServerClosed
	} else if _, err = conn.Write(buffer.Bytes()); err != nil {
		return nil, ErrServerClosed
	}

	// читаем ответ
	if err := read(conn, buffer); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

func (c *KeepAliveClient) Del(ctx context.Context, key []byte) error {
	return nil
}

func read(conn net.Conn, buffer *bytebufferpool.ByteBuffer) error {

	reader := acquireReader(conn)
	releaseReader(reader)

	// читаем длину
	lenBuf := msgLenPool.Get()
	defer msgLenPool.Put(lenBuf)
	if data, err := reader.Peek(lenSize); err != nil {
		return err
	} else {
		lenBuf.Write(data)
	}

	resLen := int(binary.LittleEndian.Uint32(lenBuf.Bytes()))
	reader.Discard(lenSize)

	// читаем тело
	msgBuf := msgBufPool.Get()
	defer msgBufPool.Put(msgBuf)
	if data, err := reader.Peek(resLen); err != nil {
		return err
	} else {
		msgBuf.Write(data)
	}

	// парсим
	res := AcquireResponse()
	defer ReleaseResponse(res)

	if err := res.Unmarshal(msgBuf.Bytes()); err != nil {
		return err
	}

	buffer.Reset()
	buffer.Write(res.Body())

	return nil
}
