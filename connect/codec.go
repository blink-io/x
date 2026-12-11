package connect

import (
	"context"
	"errors"
	"fmt"
	"io"

	"connectrpc.com/connect/v2"
	gojson "github.com/goccy/go-json"
	"github.com/shamaton/msgpack/v3"
)

const (
	codecNameJSON    = "json"
	codecNameMsgPack = "msgpack"
)

var _ connect.Codec = (*jsonCodec)(nil)

type jsonCodec struct{}

func (c *jsonCodec) Name() string {
	return codecNameJSON
}

func (c *jsonCodec) MarshalWrite(_ context.Context, dst io.Writer, msg any) error {
	data, err := gojson.Marshal(msg)
	if err != nil {
		return err
	}

	_, err = dst.Write(data)

	return err
}

func (c *jsonCodec) UnmarshalRead(_ context.Context, src io.Reader, msg any) error {
	data, err := io.ReadAll(src)
	if err != nil {
		return err
	}

	return gojson.Unmarshal(data, msg)
}

var _ connect.Codec = (*msgpackCodec)(nil)

type msgpackCodec struct{}

func (c *msgpackCodec) Name() string {
	return codecNameMsgPack
}

func (c *msgpackCodec) MarshalWrite(_ context.Context, dst io.Writer, msg any) error {
	data, err := msgpack.Marshal(msg)
	if err != nil {
		return err
	}

	_, err = dst.Write(data)

	return err
}

func (c *msgpackCodec) UnmarshalRead(ctx context.Context, src io.Reader, msg any) (err error) {
	data, err := io.ReadAll(src)
	if err != nil {
		return err
	}

	// msgpack panics instead of returning an error on some malformed
	// payloads, e.g. a struct whose map value is cut off mid-message. A
	// codec decodes untrusted wire data, so a panic here would be a remote
	// denial of service. Recover it and report it as a decode failure
	// (https://github.com/shamaton/msgpack/issues/59 shows the same class
	// of bug fixed upstream before).
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("msgpack: failed to decode payload: %v", r)
		}
	}()

	if err := msgpack.Unmarshal(data, msg); err != nil {
		// msgpack reports a payload that ends before a complete message as
		// io.EOF, while the Codec contract expects io.ErrUnexpectedEOF for
		// truncated messages.
		if errors.Is(err, io.EOF) {
			return io.ErrUnexpectedEOF
		}

		return err
	}

	return nil
}
