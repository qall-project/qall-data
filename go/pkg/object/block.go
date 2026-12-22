package object

import "github.com/qall-project/qall-data/go/pkg/codec"

type Block struct {
	Hash string
	Data []byte
}

func resolveCodec(c codec.Codec) codec.Codec {
	if c == nil {
		return codec.DefaultCodec
	}
	return c
}
