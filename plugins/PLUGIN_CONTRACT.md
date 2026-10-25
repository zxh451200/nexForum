# NexForum 插件契约（基于框架 plugin 机制核实）

> 本文档记录**实际验证过的**插件能力与边界，避免与框架文档冲突。
> 依据：`core/plugin/*`、`plugins/plugins.go`、`docs/plugin-development.md`、示例插件 `plugins/hello/`。

## 1. 模型：源码插件，重启生效

- 插件以**源码包**交付（非 `.so` 动态库），安装 = 拷贝目录 + 在 `plugins/plugins.go` 标记区追加空导入 + 重新编译。
- **不支持运行时热加载代码**；框架支持授权文件的定期校验（`Manager.watch`），但不重新编译。
- 插件运行在**同一进程**内，无进程隔离；因此只应安装可信插件（与规范 §11.3 的"不可信插件需隔离"存在差距，见第 7 节）。

## 2. 目录与安装布局

源包（zip）结构：

```
<id>/
├── plugin.yaml
├── backend/plugin.go + 业务代码 + migrations/<engine>/*.sql
└── web/route.tsx + 页面 + locales/<lang>.json + mock
```

安装后：

```
plugins/<id>/plugin.go, plugin.yaml, migrations/<engine>/
web/src/plugins/<id>/
plugins/plugins.go  ← 自动追加 `_ "<module>/plugins/<id>"`
```

CLI：`go run ./cmd/nexadmin plugin install|remove|list|keygen|sign`（见 AGENTS.md）。

## 3. 注册契约（后端）

```go
func init() {
    plugin.Register(plugin.Plugin{
        ID: "cron", Name: "定时任务", Version: "1.0.0",
        Edition: plugin.Free, // 或 plugin.Pro（需 ed25519 授权文件）
        Module:  &module{},
    })
}

type module struct{}
func (*module) Name() string { return "cron" } // 全局唯一

func (*module) Register(r *gin.RouterGroup, d *core.Deps) {
    g := r.Group("/plugins/cron")            // 强制前缀 /api/v1/plugins/<id>
    g.GET("/jobs", core.Perm("cron:list"), handler)
}
```

- `r` 已要求登录；匿名用 `d.Public`，超管用 `d.Admin`。
- 可选 `plugin.Starter`：`Start(ctx, d)` 在挂载后调用一次，必须快速返回；常驻任务自行起 goroutine 并监听 ctx。
- 可用依赖：`d.DB / d.Cache / d.Auth / d.Log / d.Config`；**只能依赖 `core/` 与 `pkg/`**，不得 import 内置模块或其他插件。

## 4. 清单 `plugin.yaml`

已核实字段（`Manifest.Validate`，`KnownFields(true)`，多余字段会报错）：

| 字段 | 说明 |
|---|---|
| `id` | 小写字母/数字/连字符，全局唯一，≤48 |
| `name` / `version` / `description` / `author` | 基本信息 |
| `edition` | `free` 不校验授权；`pro` 需要 ed25519 授权文件 |
| `requires_nexadmin` | 兼容版本范围（安装时校验格式） |
| `menus[]` | `parent / type(dir|menu|button) / title(i18n key) / path / component / perm / icon / sort` |

约束：所有权限码必须以 `<id>:` 开头；菜单标题必须是 i18n key（`plugin_<id>.*`），文案放前端 locales。

## 5. 数据与迁移

- 表前缀：`plg_<id>_`；租户表必须带 `tenant_id` 且查询显式过滤。
- 迁移：`plugins/<id>/migrations/{mysql,mariadb,postgres}/NNN_*.sql`，三引擎齐全、只增不改；框架按版本记录、不重复执行。
- 主键用 `pkg/idgen` 雪花 ID，接口序列化为字符串。

## 6. 授权（pro 插件）

- ed25519 签名；公钥来自项目根（`PublicKeys(root)`），授权文件位于插件目录，`Manager.watch` 定期校验。
- `free` 插件不校验授权。签名工具：`nexadmin plugin keygen|sign`。

## 7. 与规范 §11 的差距（明确记录）

| 规范要求 | 现状 |
|---|---|
| 显式权限声明 + 安装/升级/停用/卸载可审计 | 🟡 权限前缀强校验；安装/卸载走 CLI，但没有独立的插件操作审计表 |
| 插件迁移验证与备份 | 🟡 框架执行迁移；无自动备份/回滚演练 |
| 不允许无条件加载任意 Go 动态库 | ✅ 源码插件，无 `.so` 加载 |
| 不可信插件进程隔离/受控 RPC | ❌ 同进程运行（本期不做） |
| 插件不能绕过授权层 | ✅ 路由走 `core.Perm`；但插件可直连 DB，需信任审查 |
| 插件 API 版本策略与弃用流程 | ❌ 仅有 `requires_nexadmin` 版本范围，无 API 弃用机制 |
| 兼容性自动检测 | 🟡 安装时校验版本范围格式，未做运行时兼容矩阵 |

## 8. 最小示例

`plugins/hello/`：`edition: free`、无菜单、无迁移；提供：
- `GET /api/v1/plugins/hello/public`（匿名）
- `GET /api/v1/plugins/hello/ping`（权限 `hello:ping`）

示例用于验证注册/挂载/权限链路，可按需删除。
