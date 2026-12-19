# UUYP CS2 SDK

悠悠有品（UUYP）非官方 CS2 饰品交易 SDK，支持行情、库存、出租、改价、求购和账单查询。基于 [OpenAPI 3.0.3](openapi.yaml) 生成 Go 和 TypeScript 客户端。

## 快速开始

在项目根目录执行，首次安装需要联网。

```sh
make setup   # 安装开发依赖
make go ts   # 生成 SDK 到 generated/
make test    # 运行本地模拟测试
```

运行 `make help` 查看全部命令。

## 接口文档

[API 接口目录](docs/API.md) 按业务分类列出各接口及用途。调用时需自行提供登录会话。写入操作仅通过本地模拟测试。

SDK 默认连接生产环境。使用真实会话时请关闭 Go 客户端的 `Debug`，避免日志记录授权头和完整报文。

修改 [openapi.yaml](openapi.yaml) 时，请同步更新 [docs/API.md](docs/API.md)。

## Go 接入

Go 源码随仓库提交。导入 `github.com/CsJsss/cs2-uuyp-sdk/generated/go` 即可使用客户端。已有 HTTP 传输层的项目可以用 `OpGetUserInfo()` 等函数获取请求方法、路径及写入标记，继续使用自己的限流和重试策略。

更新契约后运行 `make go`，将 `generated/go/*.go` 一同提交。`make test` 会校验生成结果与仓库中的 Go 源码一致。
