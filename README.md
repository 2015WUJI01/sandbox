# Go Service Scaffold

这个版本不再沿用 Java 风格的 DDD 四层目录铺法，而是改成更常见的 Go 服务项目组织方式：

- `cmd/` 放可执行程序入口
- `internal/` 放服务内部代码
- 业务代码后续按 `feature` 或职责直接落到 `internal/<name>`
- 只在真正需要时再拆出更细的技术包

当前推荐目录：

```text
.
├─ cmd/
│  └─ server/
│     └─ main.go
├─ docs/
│  └─ go-layout.md
├─ internal/
│  ├─ app/
│  │  ├─ app.go
│  │  └─ README.md
│  ├─ config/
│  │  └─ README.md
│  ├─ server/
│  │  └─ README.md
│  └─ README.md
├─ .gitignore
└─ go.mod
```

## 为什么改成这样

Go 服务项目更强调：

- 少目录、少抽象、少预拆分
- 先按包边界组织，而不是先按 OO 分层命名
- 业务长出来以后，再按 feature 演进

也就是说，Go 里更常见的不是先建：

- `application`
- `domain`
- `interfaces`
- `infrastructure`

而是先保留一个很薄的启动骨架，然后把真实业务逐步加到 `internal/order`、`internal/user`、`internal/billing` 这类包里。

## DDD 在 Go 里的落点

不是不用 DDD，而是不把 DDD 的概念先硬编码成目录层级。

常见做法是：

- 接口适配放到 `internal/server` 或未来的 `internal/web`、`internal/grpc`
- 用例编排和领域规则，优先收敛在同一个 feature package 中
- 仓储接口和实现，只有在复杂度真的出现时再拆开
- 配置、启动、依赖装配留在 `internal/app`、`internal/config`

更详细说明见 [docs/go-layout.md](./docs/go-layout.md)。
