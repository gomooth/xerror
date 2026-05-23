package xcode

import "sync"

// XLoadCodes 错误码仓库接口
type XLoadCodes interface {
	// Find 查找指定错误码
	Find(code int) (XCode, bool)
	// LoadCodes 加载自定义 code（可覆写系统预置错误码）
	LoadCodes(codes ...XCode)
	// AppendCodes 追加自定义 code（已存在则跳过）
	AppendCodes(codes ...XCode)
}

var _repo *repository
var once sync.Once

type repository struct {
	mu    sync.RWMutex
	codes *sync.Map
}

func Repository() XLoadCodes {
	once.Do(func() {
		_repo = &repository{codes: &sync.Map{}}
		for _, code := range allCode {
			_repo.codes.Store(code.Code(), code)
		}
	})

	return _repo
}

func (r *repository) Find(code int) (XCode, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	val, ok := r.codes.Load(code)
	if !ok {
		return nil, false
	}
	return val.(XCode), true
}

func (r *repository) LoadCodes(codes ...XCode) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, code := range codes {
		r.codes.Store(code.Code(), code)
	}
}

func (r *repository) AppendCodes(codes ...XCode) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, code := range codes {
		if _, ok := r.codes.Load(code.Code()); !ok {
			r.codes.Store(code.Code(), code)
		}
	}
}

func ResetCodes() {
	if _repo == nil {
		return
	}
	_repo.mu.Lock()
	defer _repo.mu.Unlock()
	newCodes := &sync.Map{}
	for _, code := range allCode {
		newCodes.Store(code.Code(), code)
	}
	_repo.codes = newCodes
}
