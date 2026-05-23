package xcode

import (
	"fmt"
	"sort"
	"sync"
)

type registry struct {
	mu      sync.RWMutex
	codes   map[int]XCode
	defined []XCode
}

var defaultReg = &registry{
	codes: make(map[int]XCode),
}
var reservedSealed bool
var initDefinedLen int

var (
	snapshots      = make(map[int]map[int]XCode)
	nextSnapshotID int
	snapshotOrder  []int // 按 Snapshot 调用顺序记录 ID，用于淘汰
)

const maxSnapshots = 64

func sealReserved() {
	reservedSealed = true
	initDefinedLen = len(defaultReg.defined)
}

func define(code int, httpStatus int, message string) XCode {
	c := &xCode{httpStatus: httpStatus, code: code, message: message}
	defaultReg.mu.Lock()
	defer defaultReg.mu.Unlock()
	if existing, ok := defaultReg.codes[code]; ok {
		panic(fmt.Sprintf("xcode: duplicate code %d: already defined as %q, trying to define as %q",
			code, existing.String(), message))
	}
	if reservedSealed && code < 10000 {
		panic(fmt.Sprintf("xcode: code %d is in reserved range (< 10000), business codes should use >= 10000", code))
	}
	defaultReg.codes[code] = c
	defaultReg.defined = append(defaultReg.defined, c)
	return c
}

func find(code int) (XCode, bool) {
	defaultReg.mu.RLock()
	defer defaultReg.mu.RUnlock()
	c, ok := defaultReg.codes[code]
	if !ok {
		return nil, false
	}
	return c, true
}

// Override 覆盖已定义的错误码，仅更新仓库中的运行时值。
// 注意：Override 只影响后续通过注册表查找（如 NewFromRegistry）创建的 XCode，
// 已创建的 XError 和 XCode 变量不受影响。
// Override 仅更新 codes map，不影响 defined 切片，因此 Reset 可恢复为 Define 定义的原始值。
// 对于 init 后 Register 的码，Reset 会将其从注册表中移除（defined 被截断到 initDefinedLen）。
// 如需可撤销的覆盖，请使用 Snapshot/Restore。
// 如果 code 不存在，panic。
func Override(code int, httpStatus int, message string) {
	c := &xCode{httpStatus: httpStatus, code: code, message: message}
	defaultReg.mu.Lock()
	defer defaultReg.mu.Unlock()
	if code == ForbiddenCode {
		panic(fmt.Sprintf("xcode: cannot override code %d, is forbidden", code))
	}
	if _, ok := defaultReg.codes[code]; !ok {
		panic(fmt.Sprintf("xcode: cannot override code %d: not defined", code))
	}
	defaultReg.codes[code] = c
}

// Register 合并自定义 XCode（不存在则添加）。
// 禁止操作系统保留错误码（< 10000），覆盖保留码请使用 Override。
// 如果码已存在，panic。
func Register(codes ...XCode) {
	defaultReg.mu.Lock()
	defer defaultReg.mu.Unlock()
	for _, code := range codes {
		if code.Code() == ForbiddenCode {
			panic(fmt.Sprintf("xcode: cannot register code %d, is forbidden", code))
		}
		if MinReservedCode <= code.Code() && code.Code() <= MaxReservedCode {
			panic(fmt.Sprintf("xcode: cannot register code %d: system reserved range (-1000 ~ 9999), use Override instead", code.Code()))
		}
		if _, exists := defaultReg.codes[code.Code()]; exists {
			panic(fmt.Sprintf("xcode: cannot register code %d: already registered", code.Code()))
		}
		defaultReg.codes[code.Code()] = code
	}
}

// Reset 重置为 init 阶段 define 定义的状态，清除所有后续 define/Override/Register 的变更
func Reset() {
	defaultReg.mu.Lock()
	defer defaultReg.mu.Unlock()
	for k := range defaultReg.codes {
		delete(defaultReg.codes, k)
	}
	defaultReg.defined = defaultReg.defined[:initDefinedLen]
	for _, c := range defaultReg.defined {
		defaultReg.codes[c.Code()] = c
	}
	// 清理快照
	for k := range snapshots {
		delete(snapshots, k)
	}
	snapshotOrder = snapshotOrder[:0]
	nextSnapshotID = 0
}

// AllCodes 返回注册表中所有已注册的错误码（含系统保留码和业务码）。
// 返回的切片按 Code 升序排列，是注册表的副本，修改不影响注册表。
func AllCodes() []XCode {
	defaultReg.mu.RLock()
	defer defaultReg.mu.RUnlock()
	result := make([]XCode, 0, len(defaultReg.codes))
	for _, c := range defaultReg.codes {
		result = append(result, c)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Code() < result[j].Code()
	})
	return result
}

// Snapshot 保存当前注册表状态的快照，返回快照 ID。
// 配合 Restore 使用，可在 Override/Register 后恢复到快照时的状态。
// 典型用途：测试隔离，每个测试开头 Snapshot，结尾 Restore。
// 最多保留 64 个快照，超过时自动淘汰最旧的未恢复快照。
func Snapshot() int {
	defaultReg.mu.Lock()
	defer defaultReg.mu.Unlock()
	snapshot := make(map[int]XCode, len(defaultReg.codes))
	for k, v := range defaultReg.codes {
		snapshot[k] = v
	}
	snapID := nextSnapshotID
	nextSnapshotID++
	snapshots[snapID] = snapshot
	snapshotOrder = append(snapshotOrder, snapID)
	// 淘汰超限的旧快照
	for len(snapshots) > maxSnapshots && len(snapshotOrder) > 0 {
		oldest := snapshotOrder[0]
		snapshotOrder = snapshotOrder[1:]
		delete(snapshots, oldest)
	}
	return snapID
}

// Restore 恢复到指定快照的状态。快照使用后自动删除。
// 传入不存在的快照 ID 不产生任何效果。
func Restore(snapID int) {
	defaultReg.mu.Lock()
	defer defaultReg.mu.Unlock()
	snapshot, ok := snapshots[snapID]
	if !ok {
		return
	}
	defaultReg.codes = make(map[int]XCode, len(snapshot))
	for k, v := range snapshot {
		defaultReg.codes[k] = v
	}
	delete(snapshots, snapID)
	// 从顺序记录中移除（不保证顺序，但用于淘汰判满）
	for i, id := range snapshotOrder {
		if id == snapID {
			snapshotOrder = append(snapshotOrder[:i], snapshotOrder[i+1:]...)
			break
		}
	}
}
