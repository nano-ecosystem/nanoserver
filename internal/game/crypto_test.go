package game

import (
	"bytes"
	"testing"

	"github.com/nano-ecosystem/nano/pipeline"
)

func TestPipelineRoundTrip(t *testing.T) {
	c := newCrypto()
	body := []byte(`{"name":"test","length":1}`)
	msg := &pipeline.Message{Data: bytes.Clone(body)}
	if err := c.outbound(t.Context(), nil, msg); err != nil {
		t.Fatal(err)
	}
	if err := c.inbound(t.Context(), nil, msg); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(msg.Data, body) {
		t.Fatal("inbound payload differs from original")
	}
}

func BenchmarkCrypto_Inbound(b *testing.B) {
	c := newCrypto()
	msg := &pipeline.Message{Data: []byte(`[{"name":"test","length":1}]`)}
	if err := c.outbound(b.Context(), nil, msg); err != nil {
		b.Fatal(err)
	}
	encoded := msg.Data
	for b.Loop() {
		msg.Data = encoded
		if err := c.inbound(b.Context(), nil, msg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCrypto_Outbound(b *testing.B) {
	c := newCrypto()
	body := []byte(`[{"name":"test","length":1}]`)
	for b.Loop() {
		msg := &pipeline.Message{Data: body}
		if err := c.outbound(b.Context(), nil, msg); err != nil {
			b.Fatal(err)
		}
	}
}
