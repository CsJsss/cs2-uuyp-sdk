# CS2 UUYP SDK

悠悠有品（UUYP）非官方 Go SDK，支持 CS2 饰品行情、库存、出租、改价、求购和账单查询。

## 使用

导入 `github.com/CsJsss/cs2-uuyp-sdk`，每个账号复用一个客户端。提供已有登录令牌，SDK 负责设备注册、公共请求头和余额查询所需的 UK 缓存与刷新。

```go
client, err := uuyp.New(uuyp.WithToken(token))
if err != nil {
    return err
}
user, _, err := client.AccountAPI.GetUserInfo(ctx).Execute()
if err != nil {
    return err
}
return uuyp.CheckCode(int(user.Code))
```

可用 `WithDeviceID` 指定设备、`WithHTTPClient` 注入 HTTP 客户端。请求体中的 `Sessionid` 可填 `client.DeviceID()`。已有传输层可单独使用 `NewSession` 和 `generated/go` 中的操作定义。

SDK 默认连接生产环境。写入操作仅通过本地模拟测试，需逐件核对回执。真实会话请保持调试日志关闭。

## 开发

Go 源码随仓库提交。修改 [OpenAPI 契约](openapi.yaml) 时，请同步更新 [接口目录](docs/API.md)，运行 `make go` 并提交生成的 Go 源码。

```sh
make setup   # 首次安装开发工具和 Git hooks
make test    # 检查生成代码并运行本地测试
```

提交前自动执行 `make fmt`，推送前执行 `make test`。提交标题遵循 [Conventional Commits](https://www.conventionalcommits.org/zh-hans/v1.0.0/)，例如 `fix(session): 修复缓存过期判断`。

运行 `make help` 查看全部命令。
