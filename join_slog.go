package xerror

import "log/slog"

func (je *xJoinedError) LogValue() slog.Value {
	attrs := baseSlogAttrs(je.ErrorCode(), je.HttpStatus(), je.Message(), je.stack, je.fields)
	attrs = append(attrs, slog.Int("errorCount", len(je.errs)))
	return slog.GroupValue(attrs...)
}
