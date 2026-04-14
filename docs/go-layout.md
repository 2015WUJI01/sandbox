# Go 项目布局说明

这份模板从“经典四层 DDD 目录”调整为更 Go 化的项目组织方式。

调整依据主要来自 Go 官方的两条长期稳定指导：

- 服务型仓库通常把命令入口放在 `cmd/`，把内部实现放在 `internal/`
- 包名应该短、清晰、按真实职责命名，避免先造大而泛的抽象包

对应官方资料：

- https://go.dev/doc/modules/layout
- https://go.dev/blog/package-names

## 1. 当前推荐结构

```text
.
├─ cmd/
│  └─ server/
│     └─ main.go
├─ docs/
│  └─ go-layout.md
├─ internal/
│  ├─ app/
│  │  └─ app.go
│  ├─ config/
│  └─ server/
└─ go.mod
```

### `cmd/server`

放程序入口。

职责：

- 初始化程序
- 调用启动逻辑
- 保持足够薄

### `internal/app`

放应用启动和装配逻辑。

职责：

- 读取配置
- 初始化依赖
- 装配业务模块
- 启动 HTTP / gRPC / worker

### `internal/config`

放配置读取与配置结构定义。

职责：

- 环境变量
- 配置文件
- 默认值

### `internal/server`

放服务端适配层。

职责：

- HTTP 路由
- 中间件
- gRPC 注册
- handler 入口

这里是“接入点”，不是业务规则本体。

## 2. 为什么不再保留四层顶级目录

经典 DDD 四层在 Java 世界里常见，但在 Go 里很容易演化成：

- 包名过泛
- 目录过深
- 很多目录长期空置
- `entity/service/factory/assembler/dto/query/command` 这些概念先行，真实业务反而被稀释

而 Go 官方更强调“先按包组织代码，再随着复杂度自然分化”。

对一个服务项目来说，最先稳定下来的通常不是四层，而是：

- 入口在哪里
- 内部代码边界在哪里
- 包怎么命名才不会越来越泛

## 3. 现在如何承载 DDD

DDD 仍然可以保留，但建议落在业务包内部，而不是先铺成顶层目录。

例如订单模块更推荐这样长出来：

```text
internal/order/
  service.go
  model.go
  repository.go
```

如果后面复杂度提高，再继续细分：

```text
internal/order/
  service.go
  entity.go
  repository.go
  events.go
```

而不是一开始就建：

```text
internal/domain/entity
internal/application/service
internal/interfaces/http
internal/infrastructure/repository
```

后者在空项目或中小型 Go 服务中通常过重。

## 4. 新结构与旧四层的对应关系

如果你仍然希望保留 DDD 视角，可以按下面理解映射关系：

- 旧的 `interfaces` -> 新的 `internal/server`
- 旧的 `application` -> 进入 `internal/<feature>/service.go`
- 旧的 `domain` -> 进入 `internal/<feature>/model.go`、`entity.go`
- 旧的 `infrastructure` -> 放到 `internal/config` 或按需新增技术包

也就是说，新结构并不是反对 DDD，而是反对“先把 DDD 目录固定死”。

## 5. 推荐依赖方向

```text
cmd/server -> internal/app
internal/app -> internal/config
internal/app -> internal/server
internal/app -> internal/<feature>
internal/server -> internal/<feature>
```

补充原则：

- 业务包尽量少依赖外部细节
- 技术实现按需引入，不先占坑
- 包名优先表达业务或职责，不表达教科书概念

## 6. 后续扩展建议

当业务真正出现时，再直接新增业务包，例如：

```text
internal/user/
internal/order/
internal/billing/
```

如果以后出现多个二进制入口，再扩展：

```text
cmd/server/
cmd/worker/
cmd/migrate/
```

这套结构更符合当前 Go 社区对服务项目的主流习惯：先简单、后演进，按包组织，而不是先按层级铺满目录。
