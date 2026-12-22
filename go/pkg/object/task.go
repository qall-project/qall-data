package object

import (
	"fmt"
	"slices"

	"github.com/qall-project/qall-data/go/pkg/codec"
)

const (
	TypeTaskEnvironment = "task_environment"
	TypeTaskMetadata    = "task_metadata"
	TypeTaskResource    = "task_resource"
	TypeTaskPayload     = "task_payload"
	TypeTaskNode        = "task_node"

	DefaultTaskImage = "python:3.13"
)

type TaskEnvironment struct {
	Image        string
	Requirements []string
	Dockerfile   string
	Type         string
}

func (e TaskEnvironment) ToMap() map[string]any {
	reqs := make([]string, len(e.Requirements))
	copy(reqs, e.Requirements)
	slices.Sort(reqs)

	out := map[string]any{
		"image":        e.Image,
		"requirements": reqs,
		"type":         TypeTaskEnvironment,
	}
	if e.Dockerfile != "" {
		out["dockerfile"] = e.Dockerfile
	}
	return out
}

func taskEnvironmentFromMap(m map[string]any) TaskEnvironment {
	return TaskEnvironment{
		Image:        getString(m, "image", ""),
		Requirements: getStringSlice(m, "requirements"),
		Dockerfile:   getString(m, "dockerfile", ""),
		Type:         TypeTaskEnvironment,
	}
}

type TaskMetadata struct {
	Name        string
	Entrypoint  bool
	Pure        bool
	Retry       *int
	MaxDuration *string
	Dataloaders []string
	Type        string
}

func NewTaskMetadata() TaskMetadata {
	zero := 0
	return TaskMetadata{
		Pure:        true,
		Retry:       &zero,
		Dataloaders: []string{},
		Type:        TypeTaskMetadata,
	}
}

func (m TaskMetadata) ToMap() map[string]any {
	dataloaders := m.Dataloaders
	if dataloaders == nil {
		dataloaders = []string{}
	}

	return map[string]any{
		"name":         m.Name,
		"entrypoint":   m.Entrypoint,
		"pure":         m.Pure,
		"retry":        m.Retry,
		"max_duration": m.MaxDuration,
		"dataloaders":  dataloaders,
		"type":         TypeTaskMetadata,
	}
}

func taskMetadataFromMap(m map[string]any) TaskMetadata {
	return TaskMetadata{
		Name:        getString(m, "name", ""),
		Entrypoint:  getBool(m, "entrypoint", false),
		Pure:        getBool(m, "pure", true),
		Retry:       getOptionalInt(m, "retry"),
		MaxDuration: getOptionalString(m, "max_duration"),
		Dataloaders: getStringSlice(m, "dataloaders"),
		Type:        TypeTaskMetadata,
	}
}

type TaskResource struct {
	Classical *ClassicalResourceConstraints
	Quantum   *QuantumResourceConstraints
	Type      string
}

func (r TaskResource) ToMap() map[string]any {
	var classical any
	if r.Classical != nil {
		classical = r.Classical.ToMap()
	}

	var quantum any
	if r.Quantum != nil {
		quantum = r.Quantum.ToMap()
	}

	return map[string]any{
		"classical": classical,
		"quantum":   quantum,
		"type":      TypeTaskResource,
	}
}

func taskResourceFromMap(m map[string]any) TaskResource {
	res := TaskResource{Type: TypeTaskResource}

	if cm, ok := getMap(m, "classical"); ok {
		c := classicalFromMap(cm)
		res.Classical = &c
	}

	if qm, ok := getMap(m, "quantum"); ok {
		q := quantumFromMap(qm)
		res.Quantum = &q
	}

	return res
}

type TaskPayload struct {
	Code        string
	CodeFormat  string
	Environment TaskEnvironment
	Runtime     map[string]any
	Metadata    map[string]any
	Type        string
}

func (p TaskPayload) ToMap() map[string]any {
	runtime := p.Runtime
	if runtime == nil {
		runtime = map[string]any{}
	}

	metadata := p.Metadata
	if metadata == nil {
		metadata = map[string]any{}
	}

	return map[string]any{
		"code":        p.Code,
		"code_format": p.CodeFormat,
		"environment": p.Environment.ToMap(),
		"runtime":     runtime,
		"metadata":    metadata,
		"type":        TypeTaskPayload,
	}
}

func (p TaskPayload) ToBlock(c codec.Codec) (Block, error) {
	h, d, err := resolveCodec(c).Encode(p.ToMap())
	if err != nil {
		return Block{}, err
	}
	return Block{Hash: h, Data: d}, nil
}

func (p TaskPayload) Hash() (string, error) {
	b, err := p.ToBlock(nil)
	return b.Hash, err
}

func (p TaskPayload) Data() ([]byte, error) {
	b, err := p.ToBlock(nil)
	return b.Data, err
}

func (p TaskPayload) ToPayload() Payload {
	reqs := make([]string, len(p.Environment.Requirements))
	copy(reqs, p.Environment.Requirements)
	slices.Sort(reqs)

	return Payload{
		Type:               TypeTaskPayload,
		CodeFormat:         p.CodeFormat,
		Code:               p.Code,
		Requirements:       reqs,
		Image:              p.Environment.Image,
		RuntimeQallVersion: extractRuntimeQallVersion(p.Runtime),
		Dockerfile:         p.Environment.Dockerfile,
	}
}

func TaskPayloadFromBlock(b Block, c codec.Codec) (TaskPayload, error) {
	data, err := resolveCodec(c).DecodeMap(b.Data)
	if err != nil {
		return TaskPayload{}, err
	}

	blockType := getString(data, "type", "")
	if blockType != TypeTaskPayload {
		return TaskPayload{}, fmt.Errorf("task_payload.FromBlock failed: unexpected type %q", blockType)
	}

	envMap, _ := getMap(data, "environment")
	runtimeMap, _ := getMap(data, "runtime")
	metaMap, _ := getMap(data, "metadata")

	return TaskPayload{
		Code:        getString(data, "code", ""),
		CodeFormat:  getString(data, "code_format", ""),
		Environment: taskEnvironmentFromMap(envMap),
		Runtime:     nonNilMap(runtimeMap),
		Metadata:    nonNilMap(metaMap),
		Type:        TypeTaskPayload,
	}, nil
}

type TaskNode struct {
	PayloadHash string
	Resources   TaskResource
	Children    map[string]string
	Metadata    TaskMetadata
	Type        string
}

func NewTaskNode(payloadHash string) TaskNode {
	return TaskNode{
		PayloadHash: payloadHash,
		Resources:   TaskResource{Type: TypeTaskResource},
		Children:    map[string]string{},
		Metadata:    NewTaskMetadata(),
		Type:        TypeTaskNode,
	}
}

func (n TaskNode) ToMap() map[string]any {
	children := n.Children
	if children == nil {
		children = map[string]string{}
	}

	return map[string]any{
		"payload_hash": n.PayloadHash,
		"resources":    n.Resources.ToMap(),
		"children":     children,
		"metadata":     n.Metadata.ToMap(),
		"type":         TypeTaskNode,
	}
}

func (n TaskNode) ToBlock(c codec.Codec) (Block, error) {
	h, d, err := resolveCodec(c).Encode(n.ToMap())
	if err != nil {
		return Block{}, err
	}
	return Block{Hash: h, Data: d}, nil
}

func (n TaskNode) Hash() (string, error) {
	b, err := n.ToBlock(nil)
	return b.Hash, err
}

func (n TaskNode) Data() ([]byte, error) {
	b, err := n.ToBlock(nil)
	return b.Data, err
}

func (n TaskNode) IsQuantum() bool {
	q := n.Resources.Quantum
	if q == nil {
		return false
	}

	return q.MinQubits > 0 ||
		q.MinShots > 0 ||
		q.MinOps > 0 ||
		q.QPUModality != nil ||
		q.QPUProvider != nil ||
		q.QPUTechnology != nil ||
		q.QPUTopology != nil ||
		len(q.QPUGateset) > 0 ||
		q.QPUMCMSupport ||
		q.QPUResetSupport
}

func TaskNodeFromBlock(b Block, c codec.Codec) (TaskNode, error) {
	data, err := resolveCodec(c).DecodeMap(b.Data)
	if err != nil {
		return TaskNode{}, err
	}

	blockType := getString(data, "type", "")
	if blockType != TypeTaskNode {
		return TaskNode{}, fmt.Errorf("task_node.FromBlock failed: unexpected type %q", blockType)
	}

	resMap, _ := getMap(data, "resources")
	metaMap, _ := getMap(data, "metadata")

	return TaskNode{
		PayloadHash: getString(data, "payload_hash", ""),
		Resources:   taskResourceFromMap(resMap),
		Children:    getStringMap(data, "children"),
		Metadata:    taskMetadataFromMap(metaMap),
		Type:        TypeTaskNode,
	}, nil
}

type TaskDag struct {
	Nodes    []TaskNode
	Payloads []TaskPayload
	RootHash string
}

func (d TaskDag) String() string {
	return d.RootHash
}

func (d TaskDag) FindNode(hash string) (*TaskNode, bool) {
	for i := range d.Nodes {
		if h, err := d.Nodes[i].Hash(); err == nil && h == hash {
			return &d.Nodes[i], true
		}
	}
	return nil, false
}

func (d TaskDag) FindPayload(hash string) (*TaskPayload, bool) {
	for i := range d.Payloads {
		if h, err := d.Payloads[i].Hash(); err == nil && h == hash {
			return &d.Payloads[i], true
		}
	}
	return nil, false
}
