# xerror 设计文档

## 概述

xerror 是一个 Go 错误处理库，在标准 `error` 接口基础上引入**业务错误码（XCode）**和 **HTTP 状态码**双层体系，并提供自动调用栈捕获、不可变字段附加、多客户端消息适配等能力。

核心设计目标：让错误同时携带**业务语义**（错误码）和**传输语义**（HTTP 状态码），且两者独立演进。

---


## 核心概念

### 1. 双层编码体系

xerror 最核心的设计是 **HTTP 状态码** 与 **业务错误码** 分离：

| 层级 | 字段 | 用途 | 示例 |
|------|------|------|------|
| HTTP 层 | `httpStatus` | 决定 HTTP 响应状态码 | 400, 401, 500 |
| 业务层 | `code` | 标识具体业务错误 | 1001, 1002, 2001 |

一个 HTTP 400 可以对应多个业务错误码（参数错误 1005、重复数据 1006…），前端根据 `code` 精确处理，根据 `httpStatus` 返回正确 HTTP 状态。

```
httpStatus=400  ─┬─ code=400  → 请求参数错误
                 ├─ code=1005 → 数据库操作请求参数错误
                 └─ code=1006 → 数据库存在重复数据

httpStatus=500  ─┬─ code=500  → 内部服务错误
                 ├─ code=1001 → 数据库操作失败
                 └─ code=2001 → GRPC 服务错误
```

**CodeNone（0）**：表示"无特定业务错误码"。`New("消息")` 创建的错误 `code=0, httpStatus=500`——HTTP 层仍是服务端错误，只是没有细分的业务码。

### 2. XCode 接口

```go
type XCode interface {
    Code() int       // 业务错误码
    HttpStatus() int // HTTP 状态码
    String() string  // 消息
}
```

`XCode` 是一个值对象——纯数据，无行为。它只回答"这个错误码是什么"，不关心错误从哪来、怎么包装。

### 3. XError 接口

```go
type XError interface {
    Message() string                        // 业务消息（面向用户/API）
    String() string                         // 等同 Message()（fmt.Stringer 兼容）
    Error() string                          // error 链消息（面向日志/调试）
    Unwrap() error                          // 解包下层错误
    HttpStatus() int                        // HTTP 状态码
    ErrorCode() int                         // 业务错误码
    XCode() xcode.XCode                     // 原始 XCode 对象
    ToMessage(config *ecode.Config) string  // 多客户端消息适配
    WithFields(fields ...Field) XError       // 附加上下文字段（不可变）
    GetFields() []Field                      // 获取上下文字段
    Is(target error) bool                   // 判断是否与目标错误相等
}
```

**三层输出模型**：

| 方法 | 用途 | 单层错误 | 包装后 |
|------|------|---------|--------|
| `Message()` | 用户/API 消息 | `"数据库错误"` | `"包装错误"` |
| `String()` | 同 Message() | `"数据库错误"` | `"包装错误"` |
| `Error()` | 日志/链式消息 | `"数据库错误"` | `"包装错误: 数据库错误"` |

约定：对外输出用 `Message()`，日志调试用 `Error()` 或 `%+v`。

`XError` 是 `XCode` + `error` 的组合体：

```
xError
├── code: xcode.XCode   ← 业务语义（code + httpStatus + message）
├── error: withStack    ← 错误链 + 调用栈
└── fields: []Field     ← 附加上下文
```

### 4. 调用栈

每次创建或包装错误时，自动捕获调用栈（最多 32 帧）：

```
newWithStack(message)  → 新建标准 error + 栈
wrapWithStack(err, msg) → fmt.Errorf("%s: %w", msg, err) + 栈
```

`%+v` 触发栈输出，`%v`/`%s` 只输出消息。

### 5. Fields 机制

通过 `WithFields` 附加任意上下文数据，不可变——每次调用返回新实例：

```go
err := xerror.WithCode(1001, "数据库错误").
    WithFields(xerror.F("table", "users")).
    WithFields(xerror.F("id", 42))
```

Fields 在 JSON 序列化和 `FormatMsg` 中输出，在 Wrap 时自动继承。

### 6. 多客户端消息适配

`ToMessage(config)` 支持根据客户端类型返回不同消息：

```
错误码 1001
├── ClientDefault          → "数据库操作失败"     （默认消息）
├── ClientWechatPublicAccount → "系统繁忙，请稍后"  （微信端消息）
└── ClientIOS              → "数据库操作失败"     （回退到默认）
```

查找优先级：客户端消息 > 默认消息 > XCode.String() > Error()

---

## 数据流

### 创建

```
New("消息")
  → xError{code: NewMessage("消息"), error: newWithStack("消息")}
  → code=0, httpStatus=500

WithCode(1001, "消息")
  → xError{code: NewWithMessage(1001, "消息"), error: newWithStack("消息")}
  → code=1001, httpStatus=500

WithXCode(xcode.DBFailed)
  → xError{code: DBFailed, error: newWithStack("数据库操作失败")}
  → code=1001, httpStatus=500
```

### 包装

```
Wrap(err, "新消息")
  → 保留原始 code + httpStatus，替换消息
  → error 链: withStack{fmt.Errorf("新消息: %w", err), stack}

WrapWithXCode(err, xcode.DBFailed)
  → 替换 code + httpStatus + 消息
  → error 链: withStack{fmt.Errorf("数据库操作失败: %w", err), stack}

WrapWithXCodeStatus(err, xcode.RequestParamError)
  → 替换 httpStatus，保留原始消息
  → error 链: err 原样保留（不附加新栈帧）
```

### 比较

```
Is()          → XError 间比较
                 CodeNone+CodeNone → 比较消息
                 有业务码 → 只比较 code

IsXCode()     → 沿 Unwrap 链查找匹配 XCode.Code()

IsErrorCode() → 沿 Unwrap 链查找匹配 ErrorCode()
```

### 输出

```
Message() → XCode.String()    （业务消息，面向用户/API）
String()  → Message()         （fmt.Stringer 兼容）
Error()   → error.Error()     （链式消息: "外层: 内层: 原始"，面向日志）

%v        → String()          （与 Go 惯例一致）
%s        → String()
%+v       → fields + 栈       （调试用）

JSON      → {code, httpStatus, message, fields?}
```

---

## 预定义错误码

| 范围 | 用途 | 示例 |
|------|------|------|
| 100 | 系统级 | `ErrorCodeFailed(100)` — 错误码定义错误 |
| 400-505 | HTTP 语义 | `RequestParamError(400)`, `Unauthorized(401)`, `InternalServerError(500)` |
| 1001-1006 | 数据库 | `DBFailed(1001)`, `DBRecordNotFound(1003)`, `DBDuplicateEntry(1006)` |
| 2001-2006 | GRPC | `GRPCFailed(2001)`, `GRPCTimeout(2006)` |

保留范围：`[-1000, 2999]`，业务自定义错误码应从 3000 起。

---

## 仓库机制

`xcode.Repository()` 是全局单例，管理预定义和自定义错误码：

```go
// 加载（可覆写已存在的码）
xcode.Repository().LoadCodes(customCode)

// 追加（已存在则跳过）
xcode.Repository().AppendCodes(customCode)

// 查找
xcode.Repository().Find(1001)  // → (DBFailed, true)

// 重置为默认
xcode.ResetCodes()
```

`NewWithMessage` 和 `NewWithHTTPStatus` 会先查仓库，如果找到已注册的码，保留其 httpStatus 并替换消息。这允许业务覆写系统预置码的 HTTP 状态。

---

## 兼容层

`func_compatible.go` 提供 `pkg/errors` 风格函数，但行为有差异：

| 函数 | pkg/errors 行为 | xerror 行为 |
|------|-----------------|-------------|
| `Errorf` | 支持 `%w` | 不支持 `%w`，用 `Wrap` 替代 |
| `WithMessage` | 不附加栈 | 附加调用栈 |
| `WithMessagef` | 不附加栈 | 附加调用栈 |
| 返回值 | `error` | `XError` |

---

## 设计分析

### 优点

**1. 业务错误码与 HTTP 状态码解耦**

这是 xerror 最大的价值。实际业务中，一个 HTTP 400 下面可能有十几种参数校验错误，纯 HTTP 状态码无法区分。双层编码让 API 网关/负载均衡器只看 `httpStatus`，业务前端只看 `code`，各取所需。

**2. 不可变设计**

`WithFields` 返回新实例，不修改原错误。这在并发场景和错误复用场景下安全——同一个基础错误可以安全地被多个 goroutine 分别附加不同字段。

**3. 调用栈自动捕获**

对标 `pkg/errors` 的核心能力，但与 XCode 体系整合。`%+v` 一键查看完整调用链，对排错效率提升明显。

**4. 多客户端消息适配**

`ToMessage` + `ecode.Config` 的设计解决了实际痛点：同一个错误码，微信端显示"系统繁忙"、APP 端显示"网络异常"、Web 端显示"数据库操作失败"。这比在每个 handler 里 if/switch 更干净。

**5. 仓库模式支持覆写**

`LoadCodes` 允许业务项目覆盖系统预置码的 httpStatus 或消息，不需要修改库源码。这对多项目复用很重要。

**6. 接口驱动**

`XError`、`XCode`、`XLoadCodes`、`XFields` 都是接口，外部可以 mock 和扩展。`Repository()` 返回 `XLoadCodes` 接口而非具体类型，符合 Go 的"返回接口"习惯。

### 缺点与风险

**1. ~~String() vs Error() 的双消息语义~~（已通过 Message() 缓解）**

引入 `Message()` 作为主推方法，建立三层输出模型：

| 方法 | 用途 | 调用场景 |
|------|------|---------|
| `Message()` | 业务消息 | API 响应、用户显示 |
| `String()` | 同 Message() | fmt.Stringer 兼容 |
| `Error()` | 链式消息 | 日志、调试 |

`Message()` 自文档化——名字直接表达"面向用户的消息"，无需记忆约定。`Error()` 保持 Go 标准语义（完整链），日志中不丢失上下文。

**残余风险**：低。`String()` 和 `Message()` 等价，三个返回字符串的方法仍在，但 `Message()` 的命名消除了最主要的混淆源。

**2. Wrap 的 code 保留行为可能不直觉**

```go
err := xerror.WithCode(1001, "数据库错误")
werr := xerror.Wrap(err, "用户注册失败")
// werr.ErrorCode() == 1001  （保留了原始 code）
// werr.String() == "用户注册失败"  （但消息变了）
```

Wrap 保留了 code 但换了消息，导致"code 1001 的消息是'用户注册失败'"——而 1001 在仓库中的定义是"数据库操作失败"。消息和 code 不再匹配。

**风险等级**：中。如果前端依赖 code 查本地消息表，这不是问题；如果前端直接显示 `String()` 的内容，可能产生误导。

**3. ~~xError 是具体类型暴露~~（已解决）**

所有构造函数和 Wrap 函数现已返回 `XError` 接口。`WithFields`、`GetFields`、`Is` 已纳入 `XError` 接口，调用者完全面向接口编程，不再依赖 `*xError` 具体类型。

`*xError` 仍作为内部实现存在，但对外不可见。`json.Marshaler` 和 `fmt.Formatter` 等非接口方法由 `*xError` 实现，通过反射自动生效。

**4. ~~没有支持 Go 1.13+ 的 errors.Is/As 语义~~（已解决）**

`Is()` 已改为 Go 1.13+ 值相等语义，同时比较 `ErrorCode()` 和 `Message()`：

```go
func (e *xError) Is(target error) bool {
    t, ok := target.(XError)
    if !ok { return false }
    return e.ErrorCode() == t.ErrorCode() && e.Message() == t.Message()
}
```

`errors.Is` 行为现在符合直觉：只有 code 和 message 都相同的错误才判定为相等。业务码比较场景使用 `IsErrorCode()` / `IsXCode()` 替代。

**5. ~~fields 是 `[]interface{}` 弱类型~~（已解决）**

引入 `Field` 结构体和 `F()` 构造函数，替代原来的 `[]interface{}`：

```go
type Field struct {
    Key   string      `json:"key"`
    Value interface{} `json:"value"`
}

func F(key string, value interface{}) Field
```

用法：
```go
err.WithFields(F("table", "users"), F("id", 42))
```

- 编译期类型保障：Key 必须为 string，Value 有明确语义
- JSON 序列化可预测：无重复 key 时输出 `{"table":"users","id":42}`，有重复 key 时退化为数组
- `F()` 构造函数模式对齐 zerolog/zap 等成熟库惯例
- `marshalFields` 内置去重检测：唯一 key 输出 map，重复 key 输出数组（保留全部值）

**残余风险**：极低。Value 仍为 `interface{}`，极端类型（chan/func）仍可能序列化失败，但 F() 构造函数的命名已明确表达"键值对"语义，大幅降低误用可能。

**6. 全局单例仓库的测试隔离问题**

`xcode.Repository()` 是 `sync.Once` 初始化的全局单例。测试中如果某个用例调了 `LoadCodes` 覆写了系统码，后续测试都会受影响。`ResetCodes()` 可以恢复，但需要在每个测试的 cleanup 中手动调用。

**风险等级**：低。单元测试中通过 `ResetCodes()` 可以解决，但并行测试仍有风险。

**7. ecode 包的 Repository 接口每次 ToMessage 都查询**

`ToMessage` 每次调用都执行 `config.Repository.FindByCode(code)`，没有缓存。如果 Repository 的实现涉及数据库查询，高频调用会有性能问题。

**风险等级**：低。通常 ecode.Repository 的实现会查缓存或内存，但接口本身没有暗示这一点。

---

## 设计决策记录

| 决策 | 选择 | 备选 | 理由 |
|------|------|------|------|
| 默认错误码 | CodeNone(0) | 500 | 0 明确表示"未指定"，与 HTTP 500 状态码不混淆 |
| Is() 语义 | ErrorCode + Message 值相等 | 仅比较 ErrorCode | Go 1.13+ 语义；业务码比较用 IsErrorCode/IsXCode |
| CodeNone 的 Is() | 按消息比较 | 返回 false | `New("A").Is(New("A"))` 应为 true，否则违反直觉 |
| Format %v | 等于 String() | `[code] msg` | Go 惯例 `%v` 与 `String()` 一致；`[code] msg` 用 `FormatMsg` |
| Wrap 返回类型 | `XError` 接口 | `*xError` | 接口驱动，WithFields/GetFields/Is 纳入 XError |
| fields 类型 | `Field` 结构体 + `F()` 构造函数 | `[]interface{}` | 编译期类型保障，JSON 输出可预测 |
| fields 去重序列化 | 有重复 key 输出数组，无重复输出 map | 始终输出数组 | map 更紧凑，但重复 key 丢值；数组保全部 |
| 仓库并发安全 | sync.RWMutex + sync.Map | 纯 sync.Map | sync.Map 不保护 Load+Store 组合的原子性 |
| 调用栈深度 | 32 帧 | 动态/无限 | 32 足以覆盖绝大多数场景，避免极端情况内存膨胀 |
| 兼容层 | 保留但加警告 | 删除 | 降低迁移成本，但明确标记行为差异 |
| 双消息语义 | 增加 Message() | 统一 Error()=String() | Message() 自文档化；统一则丢失日志链上下文 |
| 具体类型暴露 | 返回 XError 接口 | 返回 *xError | 接口驱动，WithFields/GetFields/Is 纳入 XError |
| XFields 独立接口 | 合并入 XError | 保留 | 减少 API 表面积，一个接口涵盖全部能力 |
