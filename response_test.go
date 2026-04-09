// request_test.go
package storebox

import (
	"testing"
)

var (
	testError         = []byte("1234567890")
	testResponseValue = []byte(`{"name":"John Doe","age":30,"email":"john@example.com"}`)
)

// BenchmarkResponseMarshal
// BenchmarkResponseMarshal-12    	12309270	        89.27 ns/op	       0 B/op	       0 allocs/op
func BenchmarkResponseMarshal(b *testing.B) {
	req := AcquireResponse()
	req.Status = OK
	req.SetError(testError)
	req.SetBody(testResponseValue)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = req.Marshal()
	}
}

// BenchmarkResponseUnmarshal
// BenchmarkResponseUnmarshal-12    	29828608	        37.99 ns/op	       0 B/op	       0 allocs/op
func BenchmarkResponseUnmarshal(b *testing.B) {
	res := AcquireResponse()
	res.Status = OK
	res.SetError(testError)
	res.SetBody(testResponseValue)

	data, _ := res.Marshal()

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		r := AcquireResponse()
		_ = r.Unmarshal(data)
		if r.Status != OK {
			b.Fatalf("bad status")
		}
		if len(r.Body()) == 0 {
			b.Fatalf("bad body")
		}

		ReleaseResponse(r)
	}
}
