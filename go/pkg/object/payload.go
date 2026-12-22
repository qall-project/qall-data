package object

import (
	"fmt"

	"github.com/qall-project/qall-data/go/pkg/codec"
)

// BuildPayload is the flattened build representation consumed by qall-builder
// from either a TaskPayload or a WorkerPayload block.
type Payload struct {
	Type               string
	CodeFormat         string
	Code               string
	Requirements       []string
	Image              string
	RuntimeQallVersion string
	Dockerfile         string
}

// BuildPayloadFromBlock decodes a TaskPayload or WorkerPayload block directly into a BuildPayload.
func PayloadFromBlock(b Block, c codec.Codec) (Payload, error) {
	data, err := resolveCodec(c).DecodeMap(b.Data)
	if err != nil {
		return Payload{}, err
	}

	switch getString(data, "type", "") {
	case TypeTaskPayload:
		tp, err := TaskPayloadFromBlock(b, c)
		if err != nil {
			return Payload{}, err
		}
		return tp.ToPayload(), nil
	case TypeWorkerPayload:
		wp, err := WorkerPayloadFromBlock(b, c)
		if err != nil {
			return Payload{}, err
		}
		return wp.ToPayload(), nil
	default:
		return Payload{}, fmt.Errorf("block is not a buildable payload (type=%q)", getString(data, "type", ""))
	}
}

func extractRuntimeQallVersion(runtime map[string]any) string {
	if runtime == nil {
		return ""
	}
	if v := getString(runtime, "qall_version", ""); v != "" {
		return v
	}
	return getString(runtime, "runtime_qall_version", "")
}
