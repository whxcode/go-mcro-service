package handler

import (
	"context"
	"io"
	"testing"

	pb "oss/proto"
)

type mockUploadStream struct {
	chunks []*pb.UploadStreamRequest
	idx    int
	resp   *pb.UploadStreamResponse
}

func (m *mockUploadStream) Context() context.Context {
	return context.Background()
}

func (m *mockUploadStream) SendMsg(v interface{}) error {
	if r, ok := v.(*pb.UploadStreamResponse); ok {
		m.resp = r
	}
	return nil
}

func (m *mockUploadStream) RecvMsg(v interface{}) error {
	// 你业务代码用的是 Recv()，这里简单转发，保证接口满足即可
	if m.idx >= len(m.chunks) {
		return io.EOF
	}
	if r, ok := v.(*pb.UploadStreamRequest); ok {
		*r = *m.chunks[m.idx]
	}
	m.idx++
	return nil
}

func (m *mockUploadStream) Close() error {
	return nil
}

func (m *mockUploadStream) Recv() (*pb.UploadStreamRequest, error) {
	if m.idx >= len(m.chunks) {
		return nil, io.EOF
	}
	req := m.chunks[m.idx]
	m.idx++
	return req, nil
}

func TestUploadStream(t *testing.T) {
	stream := &mockUploadStream{
		chunks: []*pb.UploadStreamRequest{
			{FileName: "test1.txt", FileSize: 11, Chunk: []byte("hello 123412")},
			{Chunk: []byte("feafewworld32")},
		},
	}

	o := New()

	if err := o.UploadStream(context.Background(), stream); err != nil {
		t.Fatalf("UploadStream error: %v", err)
	}

	if stream.resp == nil {
		t.Fatal("no response")
	}

	t.Logf("hash=%s addr=%s", stream.resp.Hash, stream.resp.Addr)
}
