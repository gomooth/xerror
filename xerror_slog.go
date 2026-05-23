package xerror

import "log/slog"

func (e *xError) LogValue() slog.Value {
	attrs := baseSlogAttrs(e.ErrorCode(), e.HttpStatus(), e.Message(), e.stack, e.fields)
	return slog.GroupValue(attrs...)
}
