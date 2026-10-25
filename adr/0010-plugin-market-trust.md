# ADR-0010：插件市场的信任边界

- 状态：已采纳（2026-10-25）
- 背景：NexAdmin 插件是编译进二进制的 Go 源码包（`plugins/<id>` + `plugin.yaml` + `plugins.go` 空导入），运行时不加载任意代码。市场若宣称“一键安装生效”会制造错误预期与供应链风险。
- 决策：
  - 市场只做三件事：读取 HTTPS 目录、按目录固定 sha256 校验下载、给出官方 CLI 安装命令。
  - 服务端不解压、不执行下载包；`downloadUrl` 只在服务端解析，不下发前端。
  - 仅超管可用（`Claims.Super`），下载接口按用户限流；目录与包大小设上限。
  - 默认拒绝 http、回环、私网、链路本地地址，重定向逐跳复检（防 SSRF）；本地联调显式开 `NEXFORUM_PLUGIN_MARKET_INSECURE=1`。
  - 安装仍需 `go run ./cmd/nexadmin plugin install <zip>` + 重新编译重启。
- 后果：市场可审计、可离线；不支持第三方代码热加载。主题资源同样编译进二进制，未提供运行时主题市场。
