package object

import (
	"fmt"
	"slices"

	"github.com/qall-project/qall-data/go/pkg/codec"
)

const (
	TypeWorkerEnvironment = "worker_environment"
	TypeWorkerMetadata    = "worker_metadata"
	TypeWorkerPayload     = "worker_payload"
	TypeWorkerNode        = "worker_node"

	DefaultWorkerImage = "python:3.13"
)

type WorkerEnvironment struct {
	Image        string
	Requirements []string
	Dockerfile   string
	Type         string
}

func NewWorkerEnvironment() WorkerEnvironment {
	return WorkerEnvironment{
		Image:        DefaultWorkerImage,
		Requirements: []string{},
		Type:         TypeWorkerEnvironment,
	}
}

func (e WorkerEnvironment) ToMap() map[string]any {
	reqs := make([]string, len(e.Requirements))
	copy(reqs, e.Requirements)
	slices.Sort(reqs)

	out := map[string]any{
		"image":        e.Image,
		"requirements": reqs,
		"type":         TypeWorkerEnvironment,
	}
	if e.Dockerfile != "" {
		out["dockerfile"] = e.Dockerfile
	}
	return out
}

func (e WorkerEnvironment) ToBlock(c codec.Codec) (Block, error) {
	h, d, err := resolveCodec(c).Encode(e.ToMap())
	if err != nil {
		return Block{}, err
	}
	return Block{Hash: h, Data: d}, nil
}

func WorkerEnvironmentFromBlock(b Block, c codec.Codec) (WorkerEnvironment, error) {
	data, err := resolveCodec(c).DecodeMap(b.Data)
	if err != nil {
		return WorkerEnvironment{}, err
	}

	blockType := getString(data, "type", "")
	if blockType != TypeWorkerEnvironment {
		return WorkerEnvironment{}, fmt.Errorf("worker_environment.FromBlock failed: unexpected type %q", blockType)
	}

	return WorkerEnvironment{
		Image:        getString(data, "image", DefaultWorkerImage),
		Requirements: getStringSlice(data, "requirements"),
		Dockerfile:   getString(data, "dockerfile", ""),
		Type:         TypeWorkerEnvironment,
	}, nil
}

type WorkerMetadata struct {
	Name        string
	Provider    string
	InputFormat string
	Type        string
}

func (m WorkerMetadata) ToMap() map[string]any {
	return map[string]any{
		"name":         m.Name,
		"provider":     m.Provider,
		"input_format": m.InputFormat,
		"type":         TypeWorkerMetadata,
	}
}

func (m WorkerMetadata) ToBlock(c codec.Codec) (Block, error) {
	h, d, err := resolveCodec(c).Encode(m.ToMap())
	if err != nil {
		return Block{}, err
	}
	return Block{Hash: h, Data: d}, nil
}

func WorkerMetadataFromBlock(b Block, c codec.Codec) (WorkerMetadata, error) {
	data, err := resolveCodec(c).DecodeMap(b.Data)
	if err != nil {
		return WorkerMetadata{}, err
	}

	blockType := getString(data, "type", "")
	if blockType != TypeWorkerMetadata {
		return WorkerMetadata{}, fmt.Errorf("worker_metadata.FromBlock failed: unexpected type %q", blockType)
	}

	return WorkerMetadata{
		Name:        getString(data, "name", ""),
		Provider:    getString(data, "provider", ""),
		InputFormat: getString(data, "input_format", ""),
		Type:        TypeWorkerMetadata,
	}, nil
}

type WorkerPayload struct {
	Code        string
	CodeFormat  string
	Environment map[string]any
	Runtime     map[string]any
	Metadata    map[string]any
	Type        string
}

func (p WorkerPayload) ToMap() map[string]any {
	return map[string]any{
		"code":        p.Code,
		"code_format": p.CodeFormat,
		"environment": nonNilMap(p.Environment),
		"runtime":     nonNilMap(p.Runtime),
		"metadata":    nonNilMap(p.Metadata),
		"type":        TypeWorkerPayload,
	}
}

func (p WorkerPayload) ToBlock(c codec.Codec) (Block, error) {
	h, d, err := resolveCodec(c).Encode(p.ToMap())
	if err != nil {
		return Block{}, err
	}
	return Block{Hash: h, Data: d}, nil
}

func (p WorkerPayload) Hash() (string, error) {
	b, err := p.ToBlock(nil)
	return b.Hash, err
}

func (p WorkerPayload) Data() ([]byte, error) {
	b, err := p.ToBlock(nil)
	return b.Data, err
}

func (p WorkerPayload) ToPayload() Payload {
	reqs := getStringSlice(p.Environment, "requirements")
	slices.Sort(reqs)

	return Payload{
		Type:               TypeWorkerPayload,
		CodeFormat:         p.CodeFormat,
		Code:               p.Code,
		Requirements:       reqs,
		Image:              getString(p.Environment, "image", ""),
		RuntimeQallVersion: extractRuntimeQallVersion(p.Runtime),
		Dockerfile:         getString(p.Environment, "dockerfile", ""),
	}
}

func WorkerPayloadFromBlock(b Block, c codec.Codec) (WorkerPayload, error) {
	data, err := resolveCodec(c).DecodeMap(b.Data)
	if err != nil {
		return WorkerPayload{}, err
	}

	blockType := getString(data, "type", "")
	if blockType != TypeWorkerPayload {
		return WorkerPayload{}, fmt.Errorf("worker_payload.FromBlock failed: unexpected type %q", blockType)
	}

	envMap, _ := getMap(data, "environment")
	runtimeMap, _ := getMap(data, "runtime")
	metaMap, _ := getMap(data, "metadata")

	return WorkerPayload{
		Code:        getString(data, "code", ""),
		CodeFormat:  getString(data, "code_format", ""),
		Environment: nonNilMap(envMap),
		Runtime:     nonNilMap(runtimeMap),
		Metadata:    nonNilMap(metaMap),
		Type:        TypeWorkerPayload,
	}, nil
}

type WorkerNode struct {
	PayloadHash string
	Metadata    map[string]any
	Type        string
}

func (n WorkerNode) ToMap() map[string]any {
	return map[string]any{
		"payload_hash": n.PayloadHash,
		"metadata":     nonNilMap(n.Metadata),
		"type":         TypeWorkerNode,
	}
}

func (n WorkerNode) ToBlock(c codec.Codec) (Block, error) {
	h, d, err := resolveCodec(c).Encode(n.ToMap())
	if err != nil {
		return Block{}, err
	}
	return Block{Hash: h, Data: d}, nil
}

func (n WorkerNode) Hash() (string, error) {
	b, err := n.ToBlock(nil)
	return b.Hash, err
}

func (n WorkerNode) Data() ([]byte, error) {
	b, err := n.ToBlock(nil)
	return b.Data, err
}

func WorkerNodeFromBlock(b Block, c codec.Codec) (WorkerNode, error) {
	data, err := resolveCodec(c).DecodeMap(b.Data)
	if err != nil {
		return WorkerNode{}, err
	}

	blockType := getString(data, "type", "")
	if blockType != TypeWorkerNode {
		return WorkerNode{}, fmt.Errorf("worker_node.FromBlock failed: unexpected type %q", blockType)
	}

	metaMap, _ := getMap(data, "metadata")

	return WorkerNode{
		PayloadHash: getString(data, "payload_hash", ""),
		Metadata:    nonNilMap(metaMap),
		Type:        TypeWorkerNode,
	}, nil
}

type WorkerDag struct {
	Nodes    []WorkerNode
	Payloads []WorkerPayload
	RootHash string
}

func (d WorkerDag) String() string {
	return d.RootHash
}

func (d WorkerDag) FindNode(hash string) (*WorkerNode, bool) {
	for i := range d.Nodes {
		if h, err := d.Nodes[i].Hash(); err == nil && h == hash {
			return &d.Nodes[i], true
		}
	}
	return nil, false
}

func (d WorkerDag) FindPayload(hash string) (*WorkerPayload, bool) {
	for i := range d.Payloads {
		if h, err := d.Payloads[i].Hash(); err == nil && h == hash {
			return &d.Payloads[i], true
		}
	}
	return nil, false
}
