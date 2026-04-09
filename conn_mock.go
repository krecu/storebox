package storebox

import (
	"encoding/binary"
	"net"
	"sync"
	"time"

	"github.com/k0kubun/pp"
)

// MockConn реализует интерфейс net.Conn для тестирования
type MockConn struct {
	readBuf  []byte
	readPos  int
	writeBuf []byte
	closed   bool
	mu       sync.Mutex
}

var mockResponse = func() []byte {
	response := AcquireResponse()
	response.SetStatus(OK)
	response.SetBody([]byte("test_value"))
	responseData, _ := response.Marshal()
	ReleaseResponse(response)
	lenBuf := make([]byte, 4)
	binary.LittleEndian.PutUint32(lenBuf, uint32(len(responseData)))
	return append(lenBuf, responseData...)
}()

// NewMockConn создает новый MockConn с предустановленным ответом
func NewMockConn() *MockConn {
	mock := &MockConn{}
	mock.readBuf = mockResponse
	pp.Println(mock.readBuf[0:4], mock.readBuf[4:len(mock.readBuf)])
	return mock
}

// Read читает данные из внутреннего буфера
func (m *MockConn) Read(b []byte) (n int, err error) {
	n = copy(b, m.readBuf)
	return n, nil
}

func (m *MockConn) Write(b []byte) (n int, err error) {
	return len(b), nil
}

func (m *MockConn) Close() error {
	return nil
}

// LocalAddr возвращает локальный адрес
func (m *MockConn) LocalAddr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 12345}
}

// RemoteAddr возвращает удаленный адрес
func (m *MockConn) RemoteAddr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 54321}
}

// SetDeadline устанавливает deadline
func (m *MockConn) SetDeadline(t time.Time) error {
	return nil
}

// SetReadDeadline устанавливает read deadline
func (m *MockConn) SetReadDeadline(t time.Time) error {
	return nil
}

// SetWriteDeadline устанавливает write deadline
func (m *MockConn) SetWriteDeadline(t time.Time) error {
	return nil
}

// GetWrittenData возвращает данные которые были записаны
func (m *MockConn) GetWrittenData() []byte {
	return m.writeBuf
}

// Reset сбрасывает состояние mock'а
func (m *MockConn) Reset() {
	m.readPos = 0
	m.writeBuf = nil
	m.closed = false
}

// SetReadData устанавливает данные для чтения
func (m *MockConn) SetReadData(data []byte) {
	m.readBuf = data
	m.readPos = 0
}
