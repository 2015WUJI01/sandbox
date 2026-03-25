推荐 cobra 项目结构
```
mycli/
├── main.go               # Minimal entry point: strictly calls cmd.Execute()
├── cmd/                  # The Cobra routing layer
│   ├── root.go           # Base command, global flags, and Viper setup
│   ├── serve.go          # The 'serve' subcommand
│   └── build.go          # The 'build' subcommand
├── engine/               # Core business logic (name based on your domain)
│   ├── server.go
│   └── compiler.go
├── go.mod
└── go.sum
```

viper 优先级
1. 通过viper.Set函数显示设置的配置
2. 命令行参数
3. 环境变量
4. 配置文件
5. Key/Value存储
6. 默认值