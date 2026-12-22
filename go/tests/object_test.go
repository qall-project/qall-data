package tests

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/qall-project/qall-data/go/pkg/object"
)

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }

func TestTag_ParseAndURI(t *testing.T) {
	tag, err := object.ParseTag("my-wf:v1.2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tag.Name != "my-wf" || tag.Version != "v1.2" || tag.URI() != "my-wf:v1.2" {
		t.Fatalf("unexpected tag: %+v", tag)
	}

	tagLatest, err := object.ParseTag("  my-wf  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tagLatest.Name != "my-wf" || tagLatest.Version != "latest" {
		t.Fatalf("expected latest default version, got %+v", tagLatest)
	}

	for _, bad := range []string{"", "   ", ":v1", "wf:", " : "} {
		if _, err := object.ParseTag(bad); err == nil {
			t.Errorf("expected error for invalid tag %q", bad)
		}
	}
}

func TestTaskPayload_RoundtripDeterminismAndBuildSpec(t *testing.T) {
	p1 := object.TaskPayload{
		Code:       "def run(x): return x + 1",
		CodeFormat: "qall v1",
		Environment: object.TaskEnvironment{
			Image:        "python:3.12-slim",
			Requirements: []string{"scipy", "numpy==2.1.0"},
		},
		Runtime:  map[string]any{"qall_version": "0.4.2"},
		Metadata: map[string]any{"author": "werner"},
	}
	p2 := object.TaskPayload{
		Code:       "def run(x): return x + 1",
		CodeFormat: "qall v1",
		Environment: object.TaskEnvironment{
			Image:        "python:3.12-slim",
			Requirements: []string{"numpy==2.1.0", "scipy"},
		},
		Runtime:  map[string]any{"qall_version": "0.4.2"},
		Metadata: map[string]any{"author": "werner"},
	}

	b1, err := p1.ToBlock(nil)
	if err != nil {
		t.Fatalf("p1.ToBlock failed: %v", err)
	}
	b2, err := p2.ToBlock(nil)
	if err != nil {
		t.Fatalf("p2.ToBlock failed: %v", err)
	}

	if b1.Hash != b2.Hash || !bytes.Equal(b1.Data, b2.Data) {
		t.Fatalf("expected deterministic encoding across requirement order: %s vs %s", b1.Hash, b2.Hash)
	}
	if !strings.HasPrefix(b1.Hash, "bafyrei") {
		t.Fatalf("expected CIDv1 dag-cbor hash, got %q", b1.Hash)
	}

	decoded, err := object.TaskPayloadFromBlock(b1, nil)
	if err != nil {
		t.Fatalf("TaskPayloadFromBlock failed: %v", err)
	}
	if decoded.Code != p1.Code || decoded.Environment.Image != "python:3.12-slim" {
		t.Fatalf("unexpected decoded payload: %+v", decoded)
	}
	if !slices.Equal(decoded.Environment.Requirements, []string{"numpy==2.1.0", "scipy"}) {
		t.Fatalf("unexpected decoded requirements: %v", decoded.Environment.Requirements)
	}

	reHash, err := decoded.Hash()
	if err != nil || reHash != b1.Hash {
		t.Fatalf("roundtrip hash mismatch: got %q want %q (err=%v)", reHash, b1.Hash, err)
	}

	// Verify qall-builder bridge.
	bp, err := object.PayloadFromBlock(b1, nil)
	if err != nil {
		t.Fatalf("BuildPayloadFromBlock failed: %v", err)
	}
	if bp.Type != object.TypeTaskPayload || bp.Image != "python:3.12-slim" || bp.RuntimeQallVersion != "0.4.2" {
		t.Fatalf("unexpected BuildPayload: %+v", bp)
	}
}

func TestTaskNode_RoundtripAndIsQuantum(t *testing.T) {
	payloadHash, err := (object.TaskPayload{Code: "print(1)", CodeFormat: "qall v1"}).Hash()
	if err != nil {
		t.Fatal(err)
	}

	classical := object.NewClassicalResourceConstraints()
	classical.MinCPU = 4
	classical.MinRAMGB = 8
	emptyQuantum := object.QuantumResourceConstraints{}

	meta := object.NewTaskMetadata()
	meta.Name = "preprocess"
	meta.Entrypoint = true
	meta.Retry = intPtr(2)
	meta.MaxDuration = strPtr("5m")
	meta.Dataloaders = []string{"dataset_a"}

	node := object.TaskNode{
		PayloadHash: payloadHash,
		Resources: object.TaskResource{
			Classical: &classical,
			Quantum:   &emptyQuantum,
		},
		Children: map[string]string{"step_2": "bafyreiexamplechild"},
		Metadata: meta,
	}

	if node.IsQuantum() {
		t.Fatal("expected node with empty quantum constraints not to be quantum")
	}

	b, err := node.ToBlock(nil)
	if err != nil {
		t.Fatalf("node.ToBlock failed: %v", err)
	}

	decoded, err := object.TaskNodeFromBlock(b, nil)
	if err != nil {
		t.Fatalf("TaskNodeFromBlock failed: %v", err)
	}
	if decoded.PayloadHash != payloadHash || decoded.Metadata.Name != "preprocess" || !decoded.Metadata.Entrypoint {
		t.Fatalf("unexpected decoded TaskNode: %+v", decoded)
	}
	if decoded.Resources.Classical == nil || decoded.Resources.Classical.MinCPU != 4 {
		t.Fatalf("unexpected classical resources: %+v", decoded.Resources.Classical)
	}

	reHash, err := decoded.Hash()
	if err != nil || reHash != b.Hash {
		t.Fatalf("TaskNode roundtrip hash mismatch: %s vs %s", reHash, b.Hash)
	}

	qNode := object.NewTaskNode(payloadHash)
	qNode.Resources.Quantum = &object.QuantumResourceConstraints{
		QPUModality:   strPtr("gate_based"),
		QPUProvider:   strPtr("quantinuum"),
		QPUGateset:    []string{"cz", "rz"},
		QPUMCMSupport: true,
		MinQubits:     12,
		MinShots:      1000,
	}
	if !qNode.IsQuantum() {
		t.Fatal("expected quantum node to report IsQuantum() == true")
	}

	qb, err := qNode.ToBlock(nil)
	if err != nil {
		t.Fatal(err)
	}
	qDecoded, err := object.TaskNodeFromBlock(qb, nil)
	if err != nil || !qDecoded.IsQuantum() {
		t.Fatalf("expected decoded quantum node to remain quantum (err=%v)", err)
	}
}

func TestWorkerObjects_RoundtripAndTypeErrors(t *testing.T) {
	env := object.WorkerEnvironment{
		Image:        "python:3.12-slim",
		Requirements: []string{"qiskit", "numpy"},
	}
	envBlock, err := env.ToBlock(nil)
	if err != nil {
		t.Fatal(err)
	}
	decEnv, err := object.WorkerEnvironmentFromBlock(envBlock, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(decEnv.Requirements, []string{"numpy", "qiskit"}) {
		t.Fatalf("unexpected WorkerEnvironment requirements: %v", decEnv.Requirements)
	}

	meta := object.WorkerMetadata{
		Name:        "qpu-worker",
		Provider:    "pasqal",
		InputFormat: "pulser",
	}
	metaBlock, err := meta.ToBlock(nil)
	if err != nil {
		t.Fatal(err)
	}
	decMeta, err := object.WorkerMetadataFromBlock(metaBlock, nil)
	if err != nil || decMeta.Provider != "pasqal" {
		t.Fatalf("unexpected WorkerMetadata: %+v (err=%v)", decMeta, err)
	}

	wp := object.WorkerPayload{
		Code:        "serve()",
		CodeFormat:  "qall v1",
		Environment: env.ToMap(),
		Runtime:     map[string]any{"qall_version": "0.4.2"},
	}
	wpBlock, err := wp.ToBlock(nil)
	if err != nil {
		t.Fatal(err)
	}
	decWP, err := object.WorkerPayloadFromBlock(wpBlock, nil)
	if err != nil {
		t.Fatal(err)
	}
	if h, _ := decWP.Hash(); h != wpBlock.Hash {
		t.Fatalf("WorkerPayload hash mismatch: %s vs %s", h, wpBlock.Hash)
	}

	bp, err := object.PayloadFromBlock(wpBlock, nil)
	if err != nil || bp.Type != object.TypeWorkerPayload || bp.Image != "python:3.12-slim" {
		t.Fatalf("unexpected Worker BuildPayload: %+v (err=%v)", bp, err)
	}

	wn := object.WorkerNode{
		PayloadHash: wpBlock.Hash,
		Metadata:    meta.ToMap(),
	}
	wnBlock, err := wn.ToBlock(nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := object.WorkerNodeFromBlock(wnBlock, nil); err != nil {
		t.Fatalf("WorkerNodeFromBlock failed: %v", err)
	}

	// Wrong type guard.
	if _, err := object.TaskPayloadFromBlock(wpBlock, nil); err == nil {
		t.Fatal("expected TaskPayloadFromBlock to reject worker_payload")
	}
	if _, err := object.WorkerNodeFromBlock(wpBlock, nil); err == nil {
		t.Fatal("expected WorkerNodeFromBlock to reject worker_payload")
	}
}

func TestCrossLanguageParityWithPython(t *testing.T) {
	parityPath := os.Getenv("QALL_PARITY_FILE")
	if parityPath == "" {
		t.Skip("QALL_PARITY_FILE not set")
	}

	rawJSON, err := os.ReadFile(parityPath)
	if err != nil {
		t.Fatalf("read parity file: %v", err)
	}

	var vectors map[string]struct {
		Hash    string `json:"hash"`
		DataHex string `json:"data_hex"`
	}
	if err := json.Unmarshal(rawJSON, &vectors); err != nil {
		t.Fatalf("decode parity vectors: %v", err)
	}

	tp := object.TaskPayload{
		Code:       "def run(x): return x * 2",
		CodeFormat: "qall v1",
		Environment: object.TaskEnvironment{
			Image:        "python:3.12-slim",
			Requirements: []string{"scipy", "numpy==2.1.0"},
		},
		Runtime:  map[string]any{"qall_version": "0.4.2"},
		Metadata: map[string]any{"tag": "parity"},
	}
	tpBlock, err := tp.ToBlock(nil)
	if err != nil {
		t.Fatal(err)
	}

	classical := object.NewClassicalResourceConstraints()
	classical.MinCPU = 2
	classical.MinRAMGB = 4

	meta := object.NewTaskMetadata()
	meta.Name = "parity_task"
	meta.Entrypoint = true
	meta.Retry = intPtr(1)
	meta.MaxDuration = strPtr("10m")
	meta.Dataloaders = []string{"s3_in"}

	tn := object.TaskNode{
		PayloadHash: tpBlock.Hash,
		Resources: object.TaskResource{
			Classical: &classical,
			Quantum: &object.QuantumResourceConstraints{
				QPUModality: strPtr("gate_based"),
				QPUGateset:  []string{"cz", "rz"},
				MinQubits:   8,
			},
		},
		Children: map[string]string{"next": "bafyreihashnext"},
		Metadata: meta,
	}
	tnBlock, err := tn.ToBlock(nil)
	if err != nil {
		t.Fatal(err)
	}

	wp := object.WorkerPayload{
		Code:       "start_worker()",
		CodeFormat: "qall v1",
		Environment: object.WorkerEnvironment{
			Image:        "python:3.12",
			Requirements: []string{"qiskit"},
		}.ToMap(),
		Runtime: map[string]any{"qall_version": "0.4.2"},
	}
	wpBlock, err := wp.ToBlock(nil)
	if err != nil {
		t.Fatal(err)
	}

	wn := object.WorkerNode{
		PayloadHash: wpBlock.Hash,
		Metadata: object.WorkerMetadata{
			Name:        "parity_worker",
			Provider:    "pasqal",
			InputFormat: "json",
		}.ToMap(),
	}
	wnBlock, err := wn.ToBlock(nil)
	if err != nil {
		t.Fatal(err)
	}

	goBlocks := map[string]object.Block{
		"task_payload":   tpBlock,
		"task_node":      tnBlock,
		"worker_payload": wpBlock,
		"worker_node":    wnBlock,
	}

	for name, goBlock := range goBlocks {
		pyVec, ok := vectors[name]
		if !ok {
			t.Fatalf("missing Python vector for %s", name)
		}
		pyBytes, err := hex.DecodeString(pyVec.DataHex)
		if err != nil {
			t.Fatalf("invalid hex for %s: %v", name, err)
		}
		if goBlock.Hash != pyVec.Hash {
			t.Errorf("%s CID mismatch: Go=%s Python=%s", name, goBlock.Hash, pyVec.Hash)
		}
		if !bytes.Equal(goBlock.Data, pyBytes) {
			t.Errorf("%s CBOR bytes mismatch:\nGo:     %x\nPython: %x", name, goBlock.Data, pyBytes)
		}
	}
}
