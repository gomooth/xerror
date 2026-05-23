package xerror

import "encoding/json"

// Field 结构化上下文字段
type Field struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
}

// F 创建一个 Field 的快捷构造器
func F(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}

// fieldsToMap 将 Field 列表序列化为 map（后者覆盖前者，适用于 JSON 输出）
func fieldsToMap(fields []Field) map[string]interface{} {
	m := make(map[string]interface{}, len(fields))
	for _, f := range fields {
		m[f.Key] = f.Value
	}
	return m
}

// marshalFields 序列化 fields：无重复 key 时输出 map，有重复 key 时输出数组
func marshalFields(fields []Field) ([]byte, error) {
	seen := make(map[string]bool, len(fields))
	hasDup := false
	for _, f := range fields {
		if seen[f.Key] {
			hasDup = true
			break
		}
		seen[f.Key] = true
	}

	if hasDup {
		return json.Marshal(fields)
	}
	return json.Marshal(fieldsToMap(fields))
}
