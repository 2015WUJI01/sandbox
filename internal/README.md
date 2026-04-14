# internal

`internal` 放服务内部实现。

对于 Go 服务项目，这是最常见也最稳妥的代码边界。

后续业务建议直接按 feature 增长，例如：

```text
internal/user
internal/order
internal/billing
```

不要在项目一开始就预建大量空的 `application/domain/interfaces/infrastructure` 目录。
