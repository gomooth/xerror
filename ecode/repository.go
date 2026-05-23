package ecode

type Repository interface {
	// FindByCode 查询指定错误码的所有客户端消息。
	// 约定：
	//   - 码存在时返回 ([]Entity, nil)，切片可能为空
	//   - 码不存在时返回空切片 ([]Entity{}, nil) 而非 nil
	//   - 仓库查询失败时返回 (nil, error)
	FindByCode(code int) ([]Entity, error)
}

// FindMessage 查询指定错误码的客户端消息。
// 优先级：指定客户端消息 > 默认消息 > fallback。
// repo 为 nil 时直接返回 fallback。
func FindMessage(repo Repository, code int, client Client, fallback string) (string, error) {
	if repo == nil {
		return fallback, nil
	}

	entities, err := repo.FindByCode(code)
	if err != nil {
		return fallback, err
	}

	var defaultMsg, clientMsg string
	for _, e := range entities {
		if e.GetClient() == ClientDefault && len(e.GetMessage()) > 0 {
			defaultMsg = e.GetMessage()
		}
		if e.GetClient() == client && len(e.GetMessage()) > 0 {
			clientMsg = e.GetMessage()
		}
	}

	if len(clientMsg) > 0 {
		return clientMsg, nil
	}
	if len(defaultMsg) > 0 {
		return defaultMsg, nil
	}
	return fallback, nil
}
