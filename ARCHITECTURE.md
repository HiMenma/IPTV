# IPTV Player 技术架构（Go + MyGo 版本）

本文档描述重写后的 Go 桌面应用结构、核心数据流与关键行为。
旧版 Flutter 架构说明不再适用；其代码与资源归档在 `legacy/flutter/`。

---

## 1. 目录结构

```text
.
├── main.go                     # 进程入口：调用 internal/app.Run()
├── mygo.json                   # MyGo 应用元数据（名称、标识、版本、图标）
├── icon/                       # 应用图标（mygo.json 引用 icon/tv.png）
├── internal/
│   ├── model/                  # 配置/频道/凭据模型、校验、时间格式与相对时间
│   ├── idutil/                 # UUID v4/v5（纯标准库）
│   ├── redact/                 # 日志与错误消息中的 URL 脱敏
│   ├── m3u/                    # 纯函数 M3U 解析与导出
│   ├── xtream/                 # Xtream Codes HTTP 客户端
│   ├── source/                 # 统一多源加载器与重试策略
│   ├── store/                  # SQLite 持久化与 schema 自愈
│   ├── player/                 # 播放看门狗纯 Go 状态机
│   ├── relay/                  # 本机回环 HTTP 中继：播放请求注入自定义 User-Agent/Referer/Cookie，重写 HLS 清单
│   └── app/                    # MyGo 原生 UI、信号状态、播放适配器
├── legacy/flutter/             # 归档的旧 Flutter 工程（不参与构建）
├── ARCHITECTURE.md             # [当前文档]
├── DEV_NOTES.md                # 历史开发与故障排查记录
└── README.md
```

---

## 2. 分层与包职责

| 包 | 职责 |
|---|---|
| `internal/model` | `Configuration`、`Credentials`、`Channel`、`Favorite`、`HistoryEntry`；凭据 JSON 编码/解码与校验；时间戳与相对时间格式化。校验文案与旧版逐字一致。 |
| `internal/idutil` | UUID v4/v5 生成与校验。M3U 频道 ID 使用 DNS 命名空间（`6ba7b810-9dad-11d1-80b4-00c04fd430c8`）的 UUIDv5；配置 ID 使用 UUIDv4。 |
| `internal/redact` | 移植旧版脱敏规则：敏感查询参数值替换为 `***`，`live/movie/series` 路径中的用户名/密码替换为 `***`，URL userinfo 替换为 `***@`；导出 `URL()` 与 `Text()`。 |
| `internal/m3u` | 纯函数 `Parse(content, configID)` 与 `Export(channels)`。按行解析 `#EXTINF`、`tvg-logo`、`group-title`，保持原始顺序、不去重。 |
| `internal/xtream` | `player_api.php` 客户端：账户信息、直播分类、直播流列表；错误分类（超时/连接/认证/权限/404/5xx/非法响应/取频道失败）与重试策略；URL 构造。 |
| `internal/source` | `Loader.Fetch(ctx, cfg)` 按配置类型分派：本地 M3U、网络 M3U（带重试）、Direct Link（单频道）、Xtream（账户 + 频道）。返回频道及 `LastRefreshed` / `ExpirationDate` / `AccountStatus`。 |
| `internal/store` | SQLite 封装：打开数据库、建表、schema 自愈、配置 CRUD 与排序、频道缓存、收藏、历史、设置。 |
| `internal/player` | 与 UI 无关的播放看门狗状态机，可注入时钟；输出 `Effect{Close, Open}` 由 UI 适配器执行。 |
| `internal/relay` | 本机回环（`127.0.0.1` 临时端口 + 随机路径令牌）HTTP 中继：为播放请求附加可配置的 `User-Agent`、可选 `Referer`/`Cookie` 与固定 `Accept: */*`，透传 `Range`/`If-Range` 与重定向；识别 HLS 清单并重写其中的子清单、分片、密钥与初始化段 URI。 |
| `internal/app` | MyGo 窗口与视图、全部 UI 信号、后台加载与主线程回投、主题切换、对话框、播放页与防熄屏。 |

---

## 3. 线程模型

- **主线程（UI）**：唯一可以读写 `ui.Signal`、操作 `ui.VideoPlayer`、调用 `KeepAwake` 与文件/保存对话框结果处理的地方。
- **后台 goroutine**：加载播放列表（HTTP / 本地文件解析）、SQLite 读写、原生文件选择器与消息确认框。
- **回投**：后台结果通过 `ui.Context.Post(fn)` 投递回主线程；加载请求用递增的 `loadSeq` 标记，过期的结果直接丢弃。
- **取消**：应用根 `context.Context` 在窗口关闭时取消，停止在途网络请求与后台任务；数据库在关闭时异步关闭。

---

## 4. 启动流程

1. `main()` 调用 `app.Run()`，设置应用名并注册 `WhenReady` 回调。
2. `App.start()`：
   - 取得 `mygo.PathUserData` 目录，创建 `iptv_player.db`；
   - `store.Open()` 建表并执行 schema 自愈（见第 7 节）；
   - 读取 `settings.theme`（`system` / `light` / `dark` / `soft_dark`，默认 `system`）并应用到 `mygo.Theme` 与窗口 `ui.Theme`；
   - 加载配置列表、收藏频道、收藏 ID 集合、浏览历史；失败不阻塞启动。
3. 创建主窗口（默认 1360×820，最小 1080×640，`StateKey: "main"` 记忆窗口位置），注册关闭清理。
4. 首帧渲染后 10ms 调度 `boot()`：若有配置，自动选中第一个并开始加载频道。

启动阶段若数据库打开失败或用户数据目录不可用，窗口显示可读的错误页，而不是崩溃。

---

## 5. UI 结构与状态

### 5.1 主壳（`view.go`）

- 根容器监听 `page` 信号：`pageHome` 显示主壳，`pagePlayer` 显示独立播放页。
- 视觉风格复刻旧版 Alma 设计系统（`theme.go` 内置 `almaLight` / `almaDark` / `almaSoftDark` 三套调色板）：
  - 配色、字号（13px 基准、11.5px 次要文字、13px Medium 标题）、圆角（7px 控件、12px 卡片）与旧版一致；
  - 通过 `ui.Context.SetThemes` / `SetTheme` 把 Alma 主题映射到 MyGo 的 `ui.Theme`（内置控件跟随 `style.Palette.*`），自有组件用 `a.pal()` 取调色板颜色；
  - 主题四档：跟随系统（浅色用 Light 调色板，深色用 Soft dark 调色板，与旧版默认一致）/ Light mode / Dark mode / Soft dark，持久化到 SQLite `settings.theme`。
- 侧边栏（宽 196，与旧版一致）：
  - 品牌行（主色 TV 图标方块 + `IPTV`）与 `LIBRARY` 小标题；
  - `Playlists`、`Favorites`、`History` 三个图标导航项（选中态为带细边框的卡片色圆角块）；
  - 底部 `Playback headers` 入口（编辑播放用的 User-Agent / Referer / Cookie）。
- 主内容区按 `tab` 显示三个视图之一；页面顶部是 52px 高的标题栏（`My Playlists`、`Favorites`、`History` 或当前播放列表名称），底部 1px 分隔线。

### 5.2 播放列表与频道浏览（`configs.go`、`channels.go`）

- **Playlists 标签页**有两种状态：
  - 未选中配置：显示 `My Playlists` 配置管理列表（右上角 `Theme` 主题菜单与新建图标按钮；卡片含类型图标、名称、`Updated ...` / `Not loaded yet`、Xtream 账户状态与到期日期，以及 `More options` 菜单：Edit / Refresh / Clear cache / Move up / Move down / Delete）；卡片居中限宽 860。
  - 已选中配置：显示频道面板，左上角返回箭头（标签 `All playlists`）返回配置管理，右上角提供列表/网格切换（`List View` / `Grid View`）与刷新（`Reload channels`）。
- **新增/编辑对话框**：名称 + 分段按钮类型选择（URL / File / Xtream / Direct）动态字段；本地 M3U 可调用原生文件选择器（在 goroutine 中调用 `mygo.Dialog.Open`，避免阻塞 UI 线程）。
- **删除确认**：`ui.AlertDialog`，文案 `Are you sure you want to delete "<name>"?`。
- **频道筛选区**：`Search channels...` 搜索框、`N channels` / `N of M channels` 计数、`Favorites` 胶囊过滤、横向可滚动的分类胶囊（`All` + 去重排序分类）。
- **派生过滤**：`ui.WatchFunc(computeFiltered, apply, slices.Equal)` 把 `channels + query + category + favOnly + favSet` 映射到 `filtered` 信号；列表/网格直接绑定 `filtered`。
- **列表渲染**：`ui.List` / `ui.GridView` 虚拟化渲染，仅挂载可见行；行内显示 Logo（`netimage`，缺失时显示 TV 图标占位）、名称、分类与心形收藏按钮；多选时显示勾选框。
- **多选导出**：筛选区 `Select` 胶囊进入多选模式（与卡片长按等效），此时标题栏显示 `N Selected`、`Select all` 与 `Export to M3U` 图标按钮；生成 M3U 后弹出 `mygo.Dialog.Save` 保存并同步写入剪贴板；取消保存则仅复制到剪贴板。
- **Favorites 标签页**：`store.ListFavoriteChannels` 返回按配置顺序 + 缓存顺序排列的频道列表（卡片限宽 960）；点击播放，心形按钮取消收藏。
- **History 标签页**：`store.ListHistory` 按 `watched_at DESC` 返回（并跳过已不在缓存中的频道），显示相对观看时间与右侧播放图标；清空历史经系统确认框后执行。

### 5.3 配置加载流程

```text
selectConfig(cfg, force)
  └─ loadChannels(cfg, force)  (loadSeq++)
       ├─ !force: 后台读取 channel_cache
       │     └─ 命中 → Post 回主线程 setChannels(cached)
       └─ 未命中或 force: 后台 loader.Fetch(cfg)
             ├─ 失败 → Post: loadError = "Failed to load channels: <脱敏>"，保留旧列表
             └─ 成功 → SaveChannels(事务替换缓存)
                       UpdateConfigurationMetadata(lastRefreshed, expirationDate, accountStatus)
                       Post: setChannels(res.Channels)、更新内存中的配置元数据、reloadDerived()
```

- 切换播放列表时清空旧频道、搜索词、分类、收藏过滤与多选状态。
- 后台加载结果若 `seq` 已过期则丢弃，避免快速切换造成的竞态覆盖。
- `reloadDerived()` 重新查询收藏与历史（它们 JOIN `channel_cache`，缓存替换后内容可能变化）。
- 编辑当前播放列表后会强制重新拉取并在一个事务中替换缓存。

---

## 6. 播放与看门狗

### 6.1 状态机（`internal/player`）

状态：`Idle` → `Preparing` → `Playing` ⇄ `Retrying` → `Fatal` / `Stopped`。

- **连接超时**：进入 `Preparing` 后 15 秒内未收到首个画面则直接进入 `Fatal`（`Connection timed out. Check the source and try again.`），**不自动重试**；错误界面提供 `Retry Playback` 与 `Back to List`。
- **停顿看门狗**：进入 `Playing` 后，若解码器持续报告 buffering 达到 15 秒，触发自动重连并记录 `Playback stalled`。
- **错误重试**：播放错误或重试尝试超时进入重试流程：关闭当前播放器，等待 3 秒后重新打开流；最多自动重试 3 次，消息为 `Connection error. Retrying (N/3)...`。
- **成功后重置**：收到播放画面（`OnPlaying`）会清零重试计数、缓冲计时与错误；已在 `Playing` 时重复调用不会重置停顿计时。
- **重试耗尽**：进入 `Fatal`，显示 `Playback Error`、脱敏后的最后错误、`Retry Playback` 与 `Back to List`。
- **手动重试**：`ManualRetry` 重置重试计数并重新打开流。
- **状态机只返回副作用**：`EffectOpen{URL}` / `EffectClose`，不在内部调用任何 MyGo API，便于单测注入时钟。

### 6.2 UI 适配器（`internal/app/player.go`）

- 每 250ms 在主线程轮询一次（`ui.Context.After` 链，带 `playGen` 代号防止旧循环残留）：
  - 读取 `p.Err()` → `machine.OnError`；
  - `p.Ready() && p.Playing()` → `machine.OnPlaying()`；
  - `p.Buffering()` → `machine.SetBuffering()`；
  - `machine.Tick()` → 执行返回的 `Open` / `Close` 副作用。
- `EffectOpen`：先经 `relay.Wrap(url)` 包成中继地址（`relay` 未启动或非 http/https URL 时直连），再 `video.OpenURL(url)` → `SetVolume(1)` → `Play()` → 写入 `player` 信号；打开失败则把错误交给 `OnError` 进入重试流程。
- 播放页布局：
  - 顶部返回栏位于 `ZStack` 之外，永远可点击；
  - `ZStack` 内通过 `DynamicOnFunc` 绑定当前 `*ui.VideoPlayer` 显示 `ui.Video(p).Fit(ui.Contain)`；
  - 覆盖层：`Preparing`（`Connecting to <name>...` + Cancel）、`Retrying`（错误/重试消息）、`Playing` 且缓冲中（小 Spinner）、`Fatal`（错误信息 + Retry + Back）；
  - 底部栏：`Pause` / `Play` 切换与分类文本。
- 首次播放成功时调用 `RecordWatched` 更新历史（每次播放会话只写一次；手动重试成功后再次更新）。
- 错误与提示中的文本统一经过 `redact.Text` 脱敏。

### 6.3 播放中继与自定义请求头（`internal/relay`）

- 原因：MyGo `video.OpenURL` 不支持自定义 HTTP 请求头，而旧版播放器发送 `User-Agent: VLC/3.0.12 LibVLC/3.0.12` 与 `Accept: */*`；部分源还需要 `Referer` 或 `Cookie`。
- 生命周期：`app.start()` 读取 SQLite `settings` 的 `user_agent`、`referer`、`cookie`（`user_agent` 缺失/非法回退 `relay.DefaultUserAgent`，`referer`/`cookie` 缺失/非法视为空）后调用 `relay.NewWithHeaders` 启动；启动失败只记录日志并降级为直连；`app.shutdown()` 关闭中继。
- 入口：`relay.Wrap(raw)` 仅包装 `http`/`https` 且带 Host 的 URL（幂等），格式为 `http://127.0.0.1:<port>/r/<token>/<base64url(目标URL)>`；其它 scheme 原样返回。
- 请求处理：
  - 仅接受 `GET`/`HEAD`；解码目标 URL 并校验 scheme/host；
  - 上游固定用 `GET`，附加当前 `User-Agent` 与 `Accept: */*`，`Referer`/`Cookie` 非空时附加、为空时不发送，透传 `Range`、`If-Range`；重定向（最多 10 跳）逐跳重新附加全部请求头；
  - 响应嗅探：前 64 字节以 `#EXTM3U` 开头、`Content-Type` 含 `mpegurl` 或路径以 `.m3u8`/`.m3u` 结尾视为 HLS 清单；
  - 清单：读取（上限 16 MiB）后重写，所有相对/根/绝对引用解析为绝对 URL（重定向后以最终 URL 为基准）再包成中继地址；覆盖普通行与 `#EXT-X-KEY`/`#EXT-X-MAP`/`#EXT-X-MEDIA` 等 `URI="..."` 属性，跳过 `data:`/`skd:`；删除 `Content-Encoding`/`ETag` 并重设 `Content-Length`；
  - 非清单（分片、密钥、初始化段、普通流）：透传头（去掉 hop-by-hop），64 KiB 循环复制并逐块 `Flush`，低延迟转发直播流；上游失败且请求未取消时返回 `502 Bad Gateway`。
- 设置 UI：侧栏 `Playback headers` 按钮打开对话框，含 `User-Agent`（必填，最多 512 字符）、`Referer`（可选，`http://`/`https://` URL，最多 2048 字符）、`Cookie`（可选，最多 8192 字符），均禁止换行与控制字符；保存后一次性调用 `relay.SetHeaders`（加锁整体替换，避免跨 goroutine 读取 UI 信号与部分更新）并异步写入 `settings` 的三个键；`Reset to default` 将 `User-Agent` 填回默认值并清空 `Referer`/`Cookie`，需再点 Save 生效；侧栏 tooltip 仅显示 Cookie 是否已设置，不回显 Cookie 内容。
- 范围：仅播放流量使用自定义请求头；`internal/source` 拉取 M3U/Xtream 元数据仍用 Go 默认请求头；不支持 `Origin`、`Authorization` 等其它自定义头。

### 6.4 防熄屏

- 条件：当前页面为播放页且状态机 `ShouldKeepAwake()` 为真（`Preparing` / `Playing` / `Retrying`）。
- 通过 `mygo.Power.KeepAwake("Playing video in IPTV Player", true)` 持有，窗口关闭、离开播放页、进入 `Fatal` 或 `Stopped` 时调用 release。

---

## 7. SQLite 存储与 schema 自愈

数据库表：

- `configurations(id PK, name, type, credentials, created_at, updated_at, order_index DEFAULT 0, last_refreshed, expiration_date, account_status)`
- `favorites(channel_id PK, added_at NOT NULL)`
- `history(channel_id PK, watched_at NOT NULL)`
- `channel_cache(config_id, channel_id, name, stream_url, logo_url, category, cached_at, PRIMARY KEY(config_id, channel_id))`
- `settings(key PK, value NOT NULL)`
- 索引：`idx_favorites_id`、`idx_history_id`、`idx_channel_cache_id`

启动自愈（`store.Open` → `ensureSchema`）：

1. 所有表使用 `CREATE TABLE IF NOT EXISTS` 创建；
2. `PRAGMA table_info(configurations)` 检查并 `ALTER TABLE ADD COLUMN` 补齐 `order_index`、`last_refreshed`、`expiration_date`、`account_status`；
3. `favorites` 缺少 `added_at` 时：若存在旧列 `created_at` 则 `RENAME COLUMN created_at TO added_at`，否则新增可空 `added_at`；
4. `history` 同样兼容旧列 `watched_at` 的缺失/重命名；
5. 若存在旧版幽灵表 `browse_history` 且含 `channel_id`：以 `INSERT OR IGNORE` 将其行复制到 `history`（优先 `watched_at`，否则 `created_at`），失败不影响启动，**不删除旧表**。

行为约定：

- `SaveChannels` 在单事务内先删该配置的旧缓存再逐条 `INSERT OR REPLACE`，适配 5 万+ 频道；`LoadChannels` 按 `rowid` 保持原始顺序。
- `DeleteConfiguration` 在事务内删除配置与 `channel_cache`；收藏与历史记录保留（无外键），由于列表查询 JOIN `channel_cache`，被删配置的频道不再显示。
- 收藏/历史查询 JOIN `channel_cache` 与 `configurations` 以展示频道信息；历史按 `watched_at DESC` 排序。
- 配置列表按 `order_index ASC, created_at DESC` 排序；`UpdateConfigurationOrder` 在事务中逐条更新序号。

---

## 8. 测试

- `internal/idutil`：UUID v5 RFC 4122 测试向量与版本位。
- `internal/model`：凭据编码/裁剪、校验文案、相对时间、时间戳解析往返。
- `internal/redact`：URL 查询参数/userinfo/路径脱敏、幂等性、文本内多 URL、保留大小写。
- `internal/m3u`：缺失 `#EXTM3U`、空行/注释行、属性匹配、重复频道、5 万条解析与导出转义。
- `internal/xtream`：鉴权失败、数字/字符串到期时间、错误分类与重试次数、频道字段与 URL/ID、非数组响应。
- `internal/source`：本地/网络 M3U、重试与不重试、Direct Link、Xtream 全流程、上下文取消。
- `internal/store`：配置 CRUD/排序/元数据、缓存/收藏/历史顺序、设置、旧库自愈（`favorites.created_at` 重命名、`browse_history` 迁移、缺失时间列）、5000 条频道保存读取。
- `internal/player`：连接超时、手动重试、连续/非连续缓冲、错误重试耗尽、重试期间超时、`Stop`/`Idle` 边界。
- `internal/relay`：`Range` 透传与 UA/Accept/Referer/Cookie 注入（含空值省略）、HLS 主清单/变体/密钥/初始化段 URI 重写、重定向后的相对地址基准与逐跳请求头、请求头规范化与热更新、非 http(s) URL 直连、上游失败 502。
- `internal/app`：无窗口 `ui.NewTester` 烟雾测试，覆盖主壳初始渲染、新增播放列表表单校验与远程 M3U 拉取、频道筛选、收藏即时刷新、标签切换与导航、致命错误覆盖层的脱敏与返回入口、`Playback headers` 对话框校验/保存持久化（同步到中继）/重置。

运行：`go test ./...`。

---

## 9. 与旧 Flutter 版本的架构取舍

- **播放器**：以 MyGo 原生 `ui.Video` 取代 `video_player + chewie`；以本机回环中继补回旧版的自定义 `User-Agent`（默认 `VLC/3.0.12 LibVLC/3.0.12`）并支持可选 `Referer`/`Cookie`（可在侧栏修改并持久化，覆盖 HLS 清单与分片），但不支持 `Origin`/`Authorization` 等其它自定义头；换取无 WebView、无 CORS、原生覆盖层组合。
- **状态管理**：以 MyGo 细粒度信号（`ui.Signal`、`ui.WatchFunc`、`ui.List` 绑定）取代 Provider + 手写 ViewModel。
- **看门狗**：从 `PlayerService` + `PlayerViewModel` 中的 Impeller 回调和计时器，抽离为纯 Go 可测试状态机 + UI 轮询适配器；重试次数、间隔与提示文案保持旧版语义。
- **主题**：保留旧版四档（system / light / dark / soft_dark），复刻 Alma 三套调色板并持久化到 SQLite `settings.theme`。
- **元数据持久化**：加载成功后写回 `last_refreshed` / `expiration_date` / `account_status`，修复旧版从不更新的问题。
- **收藏**：切换后立即刷新收藏列表，修复旧版 UI 延迟问题。
- **文件对话框**：原生 `mygo.Dialog.Open/Save/Message` 替代 `file_picker` 与临时文件方案。

---

**Last Updated**: 2026-12-29
