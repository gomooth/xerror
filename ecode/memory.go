package ecode

import "sync"

// MemoryRepository 是基于内存的 Repository 实现，适用于开发/测试环境
type MemoryRepository struct {
	mu      sync.RWMutex
	entries map[int][]Entity
}

// NewMemoryRepository 创建空的内存仓库
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{entries: make(map[int][]Entity)}
}

// addLocked 在已持有写锁时添加条目（内部使用）
func (r *MemoryRepository) addLocked(code int, client Client, message string) {
	entities := r.entries[code]
	for i, e := range entities {
		if e.GetClient() == client {
			r.entries[code][i] = &SimpleEntity{
				Code:    code,
				Client:  client,
				Message: message,
			}
			return
		}
	}
	r.entries[code] = append(entities, &SimpleEntity{
		Code:    code,
		Client:  client,
		Message: message,
	})
}

// Add 添加一个错误码的客户端消息，同一 code+client 后添加的覆盖先添加的
func (r *MemoryRepository) Add(code int, client Client, message string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.addLocked(code, client, message)
}

// AddFromMap 批量加载：map[int]map[Client]string => code -> client -> message。
// 注意：map 遍历顺序不确定，同一 code+client 多次出现时最终值不确定。
func (r *MemoryRepository) AddFromMap(data map[int]map[Client]string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for code, clients := range data {
		for client, msg := range clients {
			r.addLocked(code, client, msg)
		}
	}
}

// FindByCode 实现 Repository 接口。
// 码不存在时返回空切片 ([]Entity{}, nil)，码存在时返回非空切片 ([]Entity, nil)。
func (r *MemoryRepository) FindByCode(code int) ([]Entity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	entities, ok := r.entries[code]
	if !ok {
		return []Entity{}, nil
	}
	result := make([]Entity, len(entities))
	copy(result, entities)
	return result, nil
}
