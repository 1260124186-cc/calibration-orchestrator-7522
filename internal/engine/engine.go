package engine

import (
	"time"

	"example.com/calibration-orchestrator/internal/domain"
	"example.com/calibration-orchestrator/internal/store"
)

// Engine 是跨实体编排的统一入口，协调设备、运行、测量与复核。
// 它持有共享存储、时钟与协议目录，保证业务规则在单一处落地。
type Engine struct {
	store   *store.Store
	clock   domain.Clock
	catalog *domain.Catalog
}

// New 构造引擎，默认使用系统时钟与内置协议目录。
func New(s *store.Store, clock domain.Clock, catalog *domain.Catalog) *Engine {
	if clock == nil {
		clock = domain.SystemClock{}
	}
	if catalog == nil {
		catalog = domain.DefaultCatalog()
	}
	return &Engine{
		store:   s,
		clock:   clock,
		catalog: catalog,
	}
}

// Store 暴露底层存储，便于 HTTP 层进行只读查询。
func (e *Engine) Store() *store.Store { return e.store }

// Clock 返回引擎所用时钟。
func (e *Engine) Clock() domain.Clock { return e.clock }

// Catalog 返回引擎所用协议目录。
func (e *Engine) Catalog() *domain.Catalog { return e.catalog }

// now 返回当前时间，集中调用时钟避免散落。
func (e *Engine) now() time.Time { return e.clock.Now() }

// recordEvent 追加一条时间线事件，失败时静默丢弃以不影响主流程。
func (e *Engine) recordEvent(kind domain.EventKind, runID, deviceID, detail string) {
	e.store.Timeline().Append(domain.NewEvent(
		domain.NewID("evt"),
		kind,
		runID,
		deviceID,
		detail,
		e.now(),
	))
}
