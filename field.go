package xerror

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
)

// Field 结构化上下文字段
type Field struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

// F 创建一个 Field 的快捷构造器
func F(key string, value any) Field {
	return Field{Key: key, Value: value}
}

// appendFields 追加 fields 到 errorBase，返回新的 errorBase（不修改原始）
func appendFields(base errorBase, fields ...Field) errorBase {
	if len(base.fields) == 0 {
		newFields := make([]Field, len(fields))
		copy(newFields, fields)
		base.fields = newFields
		return base
	}
	n := len(base.fields) + len(fields)
	newFields := make([]Field, n)
	copy(newFields, base.fields)
	copy(newFields[len(base.fields):], fields)
	base.fields = newFields
	return base
}

// WithFieldsMap 从 map 批量创建 Field 列表，便于从已有 map 直接构造 fields。
// 按 key 字母序排列，保证输出确定性。
func WithFieldsMap(m map[string]any) []Field {
	if len(m) == 0 {
		return nil
	}
	if len(m) == 1 {
		for k, v := range m {
			return []Field{{Key: k, Value: v}}
		}
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fields := make([]Field, len(m))
	for i, k := range keys {
		fields[i] = Field{Key: k, Value: m[k]}
	}
	return fields
}

// fieldsToMap 将 Field 列表序列化为 map（后者覆盖前者，适用于 JSON 输出）
func fieldsToMap(fields []Field) map[string]any {
	m := make(map[string]any, len(fields))
	for _, f := range fields {
		m[f.Key] = f.Value
	}
	return m
}

// marshalFields 序列化 fields：无重复 key 时输出 map，有重复 key 时输出数组。
// 无重复 key 时直接编码为 map JSON，避免中间 map 分配。
func marshalFields(fields []Field) ([]byte, error) {
	if hasDuplicateKey(fields) {
		return json.Marshal(fields)
	}
	// 直接编码为 {"k1":v1,"k2":v2}，无需中间 map
	var buf []byte
	buf = append(buf, '{')
	for i, f := range fields {
		if i > 0 {
			buf = append(buf, ',')
		}
		key, err := json.Marshal(f.Key)
		if err != nil {
			return nil, err
		}
		buf = append(buf, key...)
		buf = append(buf, ':')
		val, err := json.Marshal(f.Value)
		if err != nil {
			return nil, err
		}
		buf = append(buf, val...)
	}
	buf = append(buf, '}')
	return buf, nil
}

// marshalFieldsJSON 序列化 fields 为 json.RawMessage，空时返回 nil。
func marshalFieldsJSON(fields []Field) (json.RawMessage, error) {
	if len(fields) == 0 {
		return nil, nil
	}
	return marshalFields(fields)
}

// writeFieldsToFormatState 将 fields 格式化输出到 fmt.State（用于 %+v）。
func writeFieldsToFormatState(s fmt.State, fields []Field) {
	if len(fields) == 0 {
		return
	}
	if bs, err := marshalFields(fields); err == nil {
		_, _ = fmt.Fprintf(s, "\nfields: %s\n", string(bs))
	} else {
		_, _ = fmt.Fprintf(s, "\nfields: [marshal error: %v]\n", err)
	}
}

// hasDuplicateKey 检测 fields 中是否存在重复 key
func hasDuplicateKey(fields []Field) bool {
	if len(fields) <= 5 {
		for i := 1; i < len(fields); i++ {
			for j := 0; j < i; j++ {
				if fields[i].Key == fields[j].Key {
					return true
				}
			}
		}
		return false
	}
	seen := make(map[string]struct{}, len(fields))
	for _, f := range fields {
		if _, exists := seen[f.Key]; exists {
			return true
		}
		seen[f.Key] = struct{}{}
	}
	return false
}

// baseSlogAttrs 构建 slog 属性的公共部分，供 xError/xJoinedError 的 LogValue 复用。
func baseSlogAttrs(code int, httpStatus int, message string, st *stack, fields []Field) []slog.Attr {
	stackStr := ""
	if st != nil {
		stackStr = st.String()
	}
	attrs := []slog.Attr{
		slog.Int("code", code),
		slog.Int("httpStatus", httpStatus),
		slog.String("message", message),
		slog.String("stack", stackStr),
	}
	for _, f := range fields {
		attrs = append(attrs, slog.Any(f.Key, f.Value))
	}
	return attrs
}

const maxCollectDepth = 64

// CollectFields 递归收集错误链中所有 fields（包含子错误的 fields）。
// 对于 JoinXErrors/JoinErrors 的结果，遍历所有子错误；
// 对于 XError，包含其 fields 并沿 Unwrap 链继续收集。
// 深度超过 64 层时停止递归，防止循环 Unwrap 导致无限递归。
func CollectFields(err error) []Field {
	if err == nil {
		return nil
	}
	var all []Field
	collectFieldsRecursive(err, &all, 0)
	return all
}

func collectFieldsRecursive(err error, out *[]Field, depth int) {
	if depth > maxCollectDepth || err == nil {
		return
	}
	// 收集当前层的 fields
	switch e := err.(type) {
	case *xError:
		if len(e.fields) > 0 {
			*out = append(*out, e.fields...)
		}
	case *xJoinedError:
		if len(e.fields) > 0 {
			*out = append(*out, e.fields...)
		}
	}
	// 统一遍历子错误
	walkErrorChildren(err, func(child error) {
		collectFieldsRecursive(child, out, depth+1)
	})
}
