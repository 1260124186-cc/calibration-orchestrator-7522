package domain

import "time"

// Clock 抽象时间来源，便于在测试中注入受控时钟。
type Clock interface {
	Now() time.Time
}

// SystemClock 使用系统真实时间，是生产环境的默认实现。
type SystemClock struct{}

// Now 返回当前本地时间。
func (SystemClock) Now() time.Time { return time.Now() }

// FixedClock 返回固定时间，仅用于测试。
type FixedClock struct{ T time.Time }

// Now 始终返回构造时设定的时间。
func (c FixedClock) Now() time.Time { return c.T }
