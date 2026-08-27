package domain

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
)

// IDPrefix 是实体标识符使用的前缀，便于在日志和调试中区分来源。
const IDPrefix = "cal"

// NewID 生成一个带固定前缀的随机十六进制标识符。
// 使用 crypto/rand 保证在并发注册场景下标识符几乎不可能碰撞。
func NewID(prefix string) string {
	var buf [10]byte
	if _, err := rand.Read(buf[:]); err != nil {
		// 仅在系统熵池异常时发生，此时直接使用固定回退值以保证函数可返回。
		return prefix + "_0000000000"
	}
	var out strings.Builder
	out.Grow(len(prefix) + 1 + hex.EncodedLen(len(buf)))
	out.WriteString(prefix)
	out.WriteByte('_')
	hex.NewEncoder(&out).Write(buf[:])
	return out.String()
}

// 短前缀常量，集中维护避免散落在各文件中。
const (
	DeviceIDPrefix      = "dev"
	RunIDPrefix         = "run"
	MeasurementIDPrefix = "mea"
	ReviewIDPrefix      = "rev"
)
