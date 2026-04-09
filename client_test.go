package storebox

import (
	"testing"
)

func BenchmarkNewKeepAliveClient(b *testing.B) {

	cli := &KeepAliveClient{
		shards: []*Shard{
			{
				pool: NewMockConn(),
			},
		},
	}

	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			cli.Get([]byte("test"))
			//buf, err := cli.Get([]byte("test"))
			//if err != nil {
			//	b.Fatal(err)
			//}
			//if buf == nil {
			//	b.Fatal()
			//}
		}
	})
}
