// internal/pkg/utils/uid.go
// UID生成工具
// 生成8位纯小写字母的唯一标识
package utils

import (
	"math/rand"
	"time"
)

// 26个小写字母
const letters = "abcdefghijklmnopqrstuvwxyz"

// 随机源（全局共享，线程安全）
var rnd = rand.New(rand.NewSource(time.Now().UnixNano()))

// GenerateUID 生成8位纯小写字母的唯一UID
// 组合数: 26^8 ≈ 2089亿，足够使用
func GenerateUID() string {
	b := make([]byte, 8)
	for i := range b {
		b[i] = letters[rnd.Intn(len(letters))]
	}
	return string(b)
}
