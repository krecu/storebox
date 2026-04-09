package storebox

import (
	"net"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var (
	onceServer sync.Once
	onceClient sync.Once
	client     *KeepAliveClient
	server     *Server
)

func runServer(t *testing.B, addr string) {
	proto, err := NewServer(addr, 100, &MockStore{})
	require.NoError(t, err)
	server = proto
	go func() {
		require.NoError(t, server.Start())
	}()

	time.Sleep(100 * time.Millisecond)
}

func runClient(b *testing.B, addr string) {
	proto, err := NewKeepAliveClient([]string{addr})
	require.NoError(b, err)
	client = proto
}

func BenchmarkBoxStore_Get(b *testing.B) {

	port, err := freePort()
	require.NoError(b, err)
	addr := "127.0.0.1:" + strconv.Itoa(port)
	onceServer.Do(func() { runServer(b, addr) })
	onceClient.Do(func() { runClient(b, addr) })
	defer server.Stop()

	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			buf, err := client.Get([]byte("test"))
			if err != nil {
				switch err.Error() {
				case "EOF", "server stoppped":
				default:
					b.Fatalf("%s", err)
				}
			} else if len(buf) == 0 {
				b.Fatal("empty response")
			}
		}
	})
}

func freePort() (int, error) {
	listener, err := net.Listen("tcp", ":0") // :0 означает автоматический выбор порта
	if err != nil {
		return 0, err
	}
	defer listener.Close()

	return listener.Addr().(*net.TCPAddr).Port, nil
}
