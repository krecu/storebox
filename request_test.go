// request_test.go
package storebox

import (
	"testing"
)

var (
	testKey   = []byte("user:1234567890")
	testValue = []byte(`{"name":"John Doe","age":30,"email":"john@example.com"}`)
)

// BenchmarkRequestMarshal
// BenchmarkRequestMarshal-12    	13135874	        87.89 ns/op	       0 B/op	       0 allocs/op
func BenchmarkRequestMarshal(b *testing.B) {

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		req := AcquireRequest()
		req.Operation = Set
		req.SetKey(testKey)
		req.SetBody(testValue)
		req.Marshal()
		ReleaseRequest(req)
	}
}

// BenchmarkRequestUnmarshal
// BenchmarkRequestUnmarshal-12    	30076538	        37.76 ns/op	       0 B/op	       0 allocs/op
func BenchmarkRequestUnmarshal(b *testing.B) {
	req := AcquireRequest()
	req.Operation = Set
	req.SetKey(testKey)
	req.SetBody(testValue)

	data, _ := req.Marshal()

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		r := AcquireRequest()
		err := r.Unmarshal(data)
		if err != nil {
			b.Fatalf("%s", err)
		}
		if r.Operation != Set {
			b.Fatalf("bad operation")
		}
		if len(r.Body()) == 0 {
			b.Fatalf("bad body")
		}

		ReleaseRequest(r)
	}
}
