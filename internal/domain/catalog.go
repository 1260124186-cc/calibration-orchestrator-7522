package domain

// Catalog 提供常用的校准协议模板，便于快速创建运行。
// 模板的能力标签已归一化，可直接与设备能力匹配。
type Catalog struct {
	protocols map[string]Protocol
}

// DefaultCatalog 返回内置协议目录，覆盖常见校准能力。
func DefaultCatalog() *Catalog {
	c := &Catalog{protocols: make(map[string]Protocol, 4)}
	c.register(makeProtocol("thermal-zero-span", "thermal", "°C",
		[]phaseSpec{
			{Kind: PhaseZero, Expected: 0, Tolerance: 0.5, Lower: -1, Upper: 1},
			{Kind: PhaseSpan, Expected: 100, Tolerance: 1.0, Lower: 95, Upper: 105},
			{Kind: PhaseRecheck, Expected: 0, Tolerance: 0.5, Lower: -1, Upper: 1},
		}))
	c.register(makeProtocol("optical-linearity", "optical", "nm",
		[]phaseSpec{
			{Kind: PhaseZero, Expected: 0, Tolerance: 0.2, Lower: -0.5, Upper: 0.5},
			{Kind: PhaseSpan, Expected: 500, Tolerance: 2.0, Lower: 490, Upper: 510},
			{Kind: PhaseLinearity, Expected: 250, Tolerance: 1.0, Lower: 245, Upper: 255},
		}))
	c.register(makeProtocol("pressure-span", "pressure", "kPa",
		[]phaseSpec{
			{Kind: PhaseZero, Expected: 0, Tolerance: 0.1, Lower: -0.2, Upper: 0.2},
			{Kind: PhaseSpan, Expected: 200, Tolerance: 2.0, Lower: 195, Upper: 205},
		}))
	c.register(makeProtocol("electrical-zero", "electrical", "V",
		[]phaseSpec{
			{Kind: PhaseZero, Expected: 0, Tolerance: 0.01, Lower: -0.05, Upper: 0.05},
			{Kind: PhaseSpan, Expected: 10, Tolerance: 0.1, Lower: 9.8, Upper: 10.2},
			{Kind: PhaseRecheck, Expected: 0, Tolerance: 0.01, Lower: -0.05, Upper: 0.05},
		}))
	return c
}

type phaseSpec struct {
	Kind      PhaseKind
	Expected  float64
	Tolerance float64
	Lower     float64
	Upper     float64
}

func makeProtocol(name, capability, unit string, specs []phaseSpec) Protocol {
	phases := make([]Phase, len(specs))
	for i, s := range specs {
		phases[i] = Phase{
			Index:     i,
			Kind:      s.Kind,
			Expected:  s.Expected,
			Tolerance: s.Tolerance,
			Lower:     s.Lower,
			Upper:     s.Upper,
			Unit:      unit,
		}
	}
	return Protocol{
		Name:       name,
		Capability: NormalizeCapability(capability),
		Unit:       unit,
		Phases:     phases,
	}
}

func (c *Catalog) register(p Protocol) { c.protocols[p.Name] = p }

// Get 按名称获取协议模板，未找到时返回 ok=false。
func (c *Catalog) Get(name string) (Protocol, bool) {
	p, ok := c.protocols[name]
	return p, ok
}

// ForCapability 返回首个匹配指定能力的协议模板。
// 当传入的能力未在目录中时返回 ok=false。
func (c *Catalog) ForCapability(capability string) (Protocol, bool) {
	target := NormalizeCapability(capability)
	for _, p := range c.protocols {
		if p.Capability == target {
			return p, true
		}
	}
	return Protocol{}, false
}

// All 返回目录中所有协议的副本。
func (c *Catalog) All() []Protocol {
	out := make([]Protocol, 0, len(c.protocols))
	for _, p := range c.protocols {
		out = append(out, p)
	}
	return out
}
