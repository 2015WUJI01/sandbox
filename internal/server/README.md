# server

`internal/server` 放服务端接入层。

例如：

- HTTP 路由和 handler
- gRPC 注册
- middleware

这里负责接收请求和转发调用，不负责沉淀核心业务规则。
