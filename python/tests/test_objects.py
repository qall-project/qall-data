import json
import os
from pathlib import Path

import pytest

from qall_data.object.block import Block
from qall_data.object.resource_contraint import (
    ClassicalResourceConstraints,
    QuantumResourceConstraints,
)
from qall_data.object.tag import Tag
from qall_data.object.task import (
    TaskDag,
    TaskEnvironment,
    TaskMetadata,
    TaskNode,
    TaskPayload,
    TaskResource,
)
from qall_data.object.worker import (
    WorkerDag,
    WorkerEnvironment,
    WorkerMetadata,
    WorkerNode,
    WorkerPayload,
)


def test_tag_parse_and_uri():
    t1 = Tag.parse("my-wf:v1.2")
    assert t1 == Tag(name="my-wf", version="v1.2")
    assert t1.uri == "my-wf:v1.2"
    assert repr(t1) == "my-wf:v1.2"

    t2 = Tag.parse("  my-wf  ")
    assert t2 == Tag(name="my-wf", version="latest")

    for bad in ("", "   ", ":v1", "wf:", " : "):
        with pytest.raises(ValueError):
            Tag.parse(bad)


def test_task_payload_roundtrip_and_determinism():
    p1 = TaskPayload(
        code="def run(x): return x + 1",
        code_format="qall v1",
        environment=TaskEnvironment(
            image="python:3.12-slim",
            requirements=["scipy", "numpy==2.1.0"],
        ),
        runtime={"qall_version": "0.4.2"},
        metadata={"author": "werner"},
    )
    # Different requirements order must yield identical CID & bytes.
    p2 = TaskPayload(
        code="def run(x): return x + 1",
        code_format="qall v1",
        environment=TaskEnvironment(
            image="python:3.12-slim",
            requirements=["numpy==2.1.0", "scipy"],
        ),
        runtime={"qall_version": "0.4.2"},
        metadata={"author": "werner"},
    )

    b1 = p1.to_block()
    b2 = p2.to_block()
    assert b1.hash == b2.hash
    assert b1.data == b2.data
    assert b1.hash.startswith("bafyrei")

    decoded = TaskPayload.from_block(b1)
    assert decoded.code == p1.code
    assert decoded.code_format == "qall v1"
    assert decoded.environment.image == "python:3.12-slim"
    assert decoded.environment.requirements == ["numpy==2.1.0", "scipy"]
    assert decoded.runtime == {"qall_version": "0.4.2"}
    assert decoded.metadata == {"author": "werner"}
    assert decoded.hash == b1.hash


def test_task_payload_defaults_and_wrong_block_type():
    default_payload = TaskPayload()
    b = default_payload.to_block()
    assert TaskPayload.from_block(b).hash == b.hash

    worker_block = WorkerPayload(code="pass").to_block()
    with pytest.raises(RuntimeError):
        TaskPayload.from_block(worker_block)


def test_task_node_roundtrip_and_is_quantum():
    payload = TaskPayload(code="print('q')", code_format="qall v1")
    classical_node = TaskNode(
        payload_hash=payload.hash,
        resources=TaskResource(
            classical=ClassicalResourceConstraints(min_cpu=4, min_ram_gb=8),
            quantum=QuantumResourceConstraints(),
        ),
        children={"step_2": "bafyreiexamplechild"},
        metadata=TaskMetadata(
            name="preprocess",
            entrypoint=True,
            pure=True,
            retry=2,
            max_duration="5m",
            dataloaders=["dataset_a"],
        ),
    )
    assert not classical_node.is_quantum

    decoded = TaskNode.from_block(classical_node.to_block())
    assert decoded.payload_hash == payload.hash
    assert decoded.children == {"step_2": "bafyreiexamplechild"}
    assert decoded.metadata.name == "preprocess"
    assert decoded.metadata.entrypoint is True
    assert decoded.resources.classical == ClassicalResourceConstraints(
        min_cpu=4, min_ram_gb=8
    )
    assert decoded.hash == classical_node.hash

    quantum_node = TaskNode(
        payload_hash=payload.hash,
        resources=TaskResource(
            quantum=QuantumResourceConstraints(
                qpu_modality="gate_based",
                qpu_provider="quantinuum",
                qpu_gateset=["cz", "rz"],
                qpu_mcm_support=True,
                min_qubits=12,
                min_shots=1000,
            )
        ),
    )
    assert quantum_node.is_quantum
    assert TaskNode.from_block(quantum_node.to_block()).is_quantum


def test_task_dag_find():
    p = TaskPayload(code="x=1", code_format="qall v1")
    n = TaskNode(payload_hash=p.hash)
    dag = TaskDag(nodes=[n], payloads=[p], root_hash=n.hash)

    assert repr(dag) == n.hash
    assert dag.find(n.hash) == n
    assert dag.find(p.hash) == p
    assert dag.find("missing") is None


def test_worker_objects_roundtrip():
    env = WorkerEnvironment(image="python:3.12-slim", requirements=["qiskit", "numpy"])
    env_block = env.to_block()
    assert WorkerEnvironment.from_block(env_block).requirements == ["numpy", "qiskit"]

    meta = WorkerMetadata(name="qpu-worker", provider="pasqal", input_format="pulser")
    meta_block = meta.to_block()
    assert WorkerMetadata.from_block(meta_block) == meta

    wp = WorkerPayload(
        code="serve()",
        code_format="qall v1",
        environment=env.to_dict(),
        runtime={"qall_version": "0.4.2"},
    )
    wp_block = wp.to_block()
    assert WorkerPayload.from_block(wp_block).hash == wp_block.hash

    wn = WorkerNode(payload_hash=wp.hash, metadata=meta.to_dict())
    wn_block = wn.to_block()
    assert WorkerNode.from_block(wn_block).hash == wn_block.hash

    wdag = WorkerDag(nodes=[wn], payloads=[wp], root_hash=wn.hash)
    assert len(wdag.items) == 2
    assert wdag.find(wn.hash) == wn
    assert wdag.find(wp.hash) == wp

    with pytest.raises(RuntimeError):
        WorkerNode.from_block(Block(hash=wp_block.hash, data=wp_block.data))


def test_export_cross_language_parity_vectors():
    """When QALL_PARITY_FILE is set (e.g. in CI), writes canonical Python blocks for Go to verify."""
    parity_path = os.getenv("QALL_PARITY_FILE")
    if not parity_path:
        pytest.skip("QALL_PARITY_FILE not set")

    tp = TaskPayload(
        code="def run(x): return x * 2",
        code_format="qall v1",
        environment=TaskEnvironment(
            image="python:3.12-slim",
            requirements=["scipy", "numpy==2.1.0"],
        ),
        runtime={"qall_version": "0.4.2"},
        metadata={"tag": "parity"},
    )
    tn = TaskNode(
        payload_hash=tp.hash,
        resources=TaskResource(
            classical=ClassicalResourceConstraints(min_cpu=2, min_ram_gb=4),
            quantum=QuantumResourceConstraints(
                qpu_modality="gate_based",
                qpu_gateset=["cz", "rz"],
                min_qubits=8,
            ),
        ),
        children={"next": "bafyreihashnext"},
        metadata=TaskMetadata(
            name="parity_task",
            entrypoint=True,
            pure=True,
            retry=1,
            max_duration="10m",
            dataloaders=["s3_in"],
        ),
    )
    wp = WorkerPayload(
        code="start_worker()",
        code_format="qall v1",
        environment=WorkerEnvironment(
            image="python:3.12",
            requirements=["qiskit"],
        ).to_dict(),
        runtime={"qall_version": "0.4.2"},
    )
    wn = WorkerNode(
        payload_hash=wp.hash,
        metadata=WorkerMetadata(
            name="parity_worker",
            provider="pasqal",
            input_format="json",
        ).to_dict(),
    )

    vectors = {
        "task_payload": {
            "hash": tp.to_block().hash,
            "data_hex": tp.to_block().data.hex(),
        },
        "task_node": {"hash": tn.to_block().hash, "data_hex": tn.to_block().data.hex()},
        "worker_payload": {
            "hash": wp.to_block().hash,
            "data_hex": wp.to_block().data.hex(),
        },
        "worker_node": {
            "hash": wn.to_block().hash,
            "data_hex": wn.to_block().data.hex(),
        },
    }
    Path(parity_path).write_text(json.dumps(vectors, indent=2), encoding="utf-8")
