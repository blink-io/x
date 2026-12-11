package connect

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

type payload struct {
	Name  string            `json:"name"`
	Count int               `json:"count"`
	Tags  map[string]string `json:"tags"`
}

func roundTrip(t *testing.T, c interface {
	MarshalWrite(context.Context, io.Writer, any) error
	UnmarshalRead(context.Context, io.Reader, any) error
}) {
	t.Helper()

	var buf bytes.Buffer

	in := payload{Name: "x", Count: 3, Tags: map[string]string{"a": "b"}}
	if err := c.MarshalWrite(context.Background(), &buf, in); err != nil {
		t.Fatalf("MarshalWrite() error = %v", err)
	}

	var out payload
	if err := c.UnmarshalRead(context.Background(), &buf, &out); err != nil {
		t.Fatalf("UnmarshalRead() error = %v", err)
	}

	if out.Name != in.Name || out.Count != in.Count || len(out.Tags) != len(in.Tags) || out.Tags["a"] != in.Tags["a"] {
		t.Errorf("round trip = %+v, want %+v", out, in)
	}
}

func TestJSONCodecRoundTrip(t *testing.T) {
	roundTrip(t, &jsonCodec{})
}

func TestMsgpackCodecRoundTrip(t *testing.T) {
	roundTrip(t, &msgpackCodec{})
}

func TestCodecNames(t *testing.T) {
	if got := (&jsonCodec{}).Name(); got != codecNameJSON {
		t.Errorf("jsonCodec.Name() = %q, want %q", got, codecNameJSON)
	}

	if got := (&msgpackCodec{}).Name(); got != codecNameMsgPack {
		t.Errorf("msgpackCodec.Name() = %q, want %q", got, codecNameMsgPack)
	}
}

func TestMsgpackCodecTruncatedPayload(t *testing.T) {
	var buf bytes.Buffer

	if err := (&msgpackCodec{}).MarshalWrite(context.Background(), &buf, payload{Name: "x", Count: 3}); err != nil {
		t.Fatalf("MarshalWrite() error = %v", err)
	}

	truncated := buf.Bytes()[:buf.Len()-1]

	var out payload

	err := (&msgpackCodec{}).UnmarshalRead(context.Background(), bytes.NewReader(truncated), &out)
	if err == nil {
		t.Fatal("UnmarshalRead() error = nil, want an error for truncated payload")
	}

	if !errors.Is(err, io.ErrUnexpectedEOF) && !strings.Contains(err.Error(), "failed to decode payload") {
		t.Errorf("UnmarshalRead() error = %v, want io.ErrUnexpectedEOF or a panic-derived decode error", err)
	}
}

func TestJSONCodecTruncatedPayload(t *testing.T) {
	var buf bytes.Buffer

	if err := (&jsonCodec{}).MarshalWrite(context.Background(), &buf, payload{Name: "x", Count: 3}); err != nil {
		t.Fatalf("MarshalWrite() error = %v", err)
	}

	truncated := buf.Bytes()[:buf.Len()-1]

	if err := (&jsonCodec{}).UnmarshalRead(context.Background(), bytes.NewReader(truncated), &payload{}); err == nil {
		t.Error("UnmarshalRead() error = nil, want an error for truncated payload")
	}
}

func TestJSONCodecEmptyPayload(t *testing.T) {
	err := (&jsonCodec{}).UnmarshalRead(context.Background(), bytes.NewReader(nil), &payload{})
	if err == nil {
		t.Error("UnmarshalRead() error = nil, want an error for empty payload")
	}
}
