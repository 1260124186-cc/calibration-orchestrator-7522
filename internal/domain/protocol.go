package domain

// PhaseKind 描述测量阶段的类型，例如零点、跨度、复测。
type PhaseKind string

// 协议中常用的阶段类型，覆盖常见校准流程。
const (
	PhaseZero      PhaseKind = "zero"
	PhaseSpan      PhaseKind = "span"
	PhaseRecheck   PhaseKind = "recheck"
	PhaseLinearity PhaseKind = "linearity"
)

// Phase 定义协议中的一个测量阶段及其容差。
type Phase struct {
	Index     int       `json:"index"`
	Kind      PhaseKind `json:"kind"`
	Expected  float64   `json:"expected"`
	Tolerance float64   `json:"tolerance"`
	Lower     float64   `json:"lower"`
	Upper     float64   `json:"upper"`
	Unit      string    `json:"unit"`
}

// Contains 判断读数是否落在该阶段的允许区间内。
// 区间为闭区间 [Lower, Upper]。
func (p Phase) Contains(reading float64) bool {
	return reading >= p.Lower && reading <= p.Upper
}

// Deviation 返回读数与期望值之间的绝对偏差。
func (p Phase) Deviation(reading float64) float64 {
	if reading > p.Expected {
		return reading - p.Expected
	}
	return p.Expected - reading
}

// WithinTolerance 判断读数偏差是否在容差以内。
func (p Phase) WithinTolerance(reading float64) bool {
	return p.Deviation(reading) <= p.Tolerance
}

// Protocol 描述一次校准运行所遵循的规程，由有序阶段组成。
type Protocol struct {
	Name       string  `json:"name"`
	Capability string  `json:"capability"`
	Unit       string  `json:"unit"`
	Phases     []Phase `json:"phases"`
}

// PhaseCount 返回协议包含的阶段数。
func (p Protocol) PhaseCount() int { return len(p.Phases) }

// PhaseAt 返回指定序号的阶段；序号非法时返回 ok=false。
func (p Protocol) PhaseAt(index int) (Phase, bool) {
	if index < 0 || index >= len(p.Phases) {
		return Phase{}, false
	}
	return p.Phases[index], true
}

// PhaseByKind 按阶段类型查找阶段序号；未找到时返回 ok=false。
func (p Protocol) PhaseByKind(kind PhaseKind) (int, bool) {
	for i, ph := range p.Phases {
		if ph.Kind == kind {
			return i, true
		}
	}
	return 0, false
}

// Validate 校验协议阶段是否完整可用。
// 协议至少需要一个阶段，且容差为非负数。
func (p Protocol) Validate() error {
	if len(p.Phases) == 0 {
		return ErrProtocolEmpty
	}
	for i, ph := range p.Phases {
		if ph.Index != i {
			return NewError(CodeValidation, "phase index mismatch")
		}
		if ph.Tolerance < 0 {
			return NewError(CodeValidation, "tolerance must be non-negative")
		}
		if ph.Upper < ph.Lower {
			return NewError(CodeValidation, "phase upper bound below lower bound")
		}
		if ph.Expected < ph.Lower || ph.Expected > ph.Upper {
			return NewError(CodeValidation, "phase expected outside range")
		}
	}
	return nil
}

// NewProtocolInput 用于在创建运行时指定协议参数。
type NewProtocolInput struct {
	Name       string
	Capability string
	Unit       string
	Phases     []Phase
}

// Materialize 根据输入构造并校验协议。
// 调用方需保证传入的阶段已经经过下标编号。
func (in NewProtocolInput) Materialize() (Protocol, error) {
	name := trimSpace(in.Name)
	if name == "" {
		return Protocol{}, NewError(CodeValidation, "protocol name is required")
	}
	capability := NormalizeCapability(in.Capability)
	if capability == "" {
		return Protocol{}, NewError(CodeValidation, "protocol capability is required")
	}
	phases := make([]Phase, len(in.Phases))
	copy(phases, in.Phases)
	for i := range phases {
		phases[i].Index = i
		if phases[i].Unit == "" {
			phases[i].Unit = trimSpace(in.Unit)
		}
	}
	proto := Protocol{
		Name:       name,
		Capability: capability,
		Unit:       trimSpace(in.Unit),
		Phases:     phases,
	}
	if err := proto.Validate(); err != nil {
		return Protocol{}, err
	}
	return proto, nil
}

// trimSpace 是本文件内部的简化包装，避免在多处重复调用 strings.TrimSpace。
func trimSpace(s string) string {
	const ws = " \t\n\r"
	for len(s) > 0 && containsRune(ws, s[0]) {
		s = s[1:]
	}
	for len(s) > 0 && containsRune(ws, s[len(s)-1]) {
		s = s[:len(s)-1]
	}
	return s
}

// containsRune 检查字节是否出现在 ws 中。
func containsRune(set string, b byte) bool {
	for i := 0; i < len(set); i++ {
		if set[i] == b {
			return true
		}
	}
	return false
}
