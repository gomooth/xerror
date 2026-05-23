// Package ecode 提供错误码的客户端消息本地化支持。
//
// 通过 Repository 接口从外部存储（数据库、配置中心等）加载错误码的
// 多客户端消息，配合 XError.ToMessage() 实现按端口返回不同消息。
package ecode
