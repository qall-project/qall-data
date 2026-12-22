package object

type ClassicalResourceConstraints struct {
	MinCPU           int
	MinGPU           int
	MinRAMGB         int
	MinBandwidthMbps int
	MinVRAMGB        int
}

func NewClassicalResourceConstraints() ClassicalResourceConstraints {
	return ClassicalResourceConstraints{
		MinRAMGB:         1,
		MinBandwidthMbps: 1,
	}
}

func (c ClassicalResourceConstraints) ToMap() map[string]any {
	return map[string]any{
		"min_cpu":            c.MinCPU,
		"min_gpu":            c.MinGPU,
		"min_ram_gb":         c.MinRAMGB,
		"min_bandwidth_mbps": c.MinBandwidthMbps,
		"min_vram_gb":        c.MinVRAMGB,
	}
}

func classicalFromMap(m map[string]any) ClassicalResourceConstraints {
	return ClassicalResourceConstraints{
		MinCPU:           getInt(m, "min_cpu", 0),
		MinGPU:           getInt(m, "min_gpu", 0),
		MinRAMGB:         getInt(m, "min_ram_gb", 1),
		MinBandwidthMbps: getInt(m, "min_bandwidth_mbps", 1),
		MinVRAMGB:        getInt(m, "min_vram_gb", 0),
	}
}

type QuantumResourceConstraints struct {
	QPUModality     *string
	QPUProvider     *string
	QPUTechnology   *string
	QPUGateset      []string // nil encodes as CBOR null (matching Python None)
	QPUMCMSupport   bool
	QPUResetSupport bool
	QPUTopology     *string
	MinQubits       int
	MinOps          int
	MinShots        int
}

func (q QuantumResourceConstraints) ToMap() map[string]any {
	return map[string]any{
		"min_qubits":        q.MinQubits,
		"min_shots":         q.MinShots,
		"min_ops":           q.MinOps,
		"qpu_modality":      q.QPUModality,
		"qpu_provider":      q.QPUProvider,
		"qpu_technology":    q.QPUTechnology,
		"qpu_gateset":       q.QPUGateset,
		"qpu_mcm_support":   q.QPUMCMSupport,
		"qpu_reset_support": q.QPUResetSupport,
		"qpu_topology":      q.QPUTopology,
	}
}

func quantumFromMap(m map[string]any) QuantumResourceConstraints {
	return QuantumResourceConstraints{
		QPUModality:     getOptionalString(m, "qpu_modality"),
		QPUProvider:     getOptionalString(m, "qpu_provider"),
		QPUTechnology:   getOptionalString(m, "qpu_technology"),
		QPUGateset:      getOptionalStringSlice(m, "qpu_gateset"),
		QPUMCMSupport:   getBool(m, "qpu_mcm_support", false),
		QPUResetSupport: getBool(m, "qpu_reset_support", false),
		QPUTopology:     getOptionalString(m, "qpu_topology"),
		MinQubits:       getInt(m, "min_qubits", 0),
		MinOps:          getInt(m, "min_ops", 0),
		MinShots:        getInt(m, "min_shots", 0),
	}
}
