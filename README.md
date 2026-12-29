# IPTV Player

基于 [MyGo](https://mygo.run/zh)（v1.0.0-beta.18）原生 UI 的 IPTV 播放器，使用 Go 重写，支持桌面端（macOS / Windows / Linux）与移动端（Android / iOS）。
旧的 Flutter/Dart 实现完整归档在 [`legacy/flutter/`](./legacy/flutter/)，仅作参考，不参与当前构建。

## 功能

- 多源播放列表：M3U 网络 URL、本地 M3U 文件、Xtream Codes API，以及单条直播地址（Direct Link）
- 频道浏览：分组筛选、大小写不敏感搜索、收藏过滤、列表/网格视图切换
- 收藏与浏览历史（SQLite 持久化），历史支持一键清空
- 多选频道并导出为 M3U（保存到文件，同时复制到剪贴板）
- 播放看门狗：首次连接 15 秒超时；播放中连续缓冲 15 秒自动重连（最多 3 次，每次间隔 3 秒）；错误界面提供 `Retry Playback` 与 `Back to List`
- 自定义播放请求头：`User-Agent`（默认 `VLC/3.0.12 LibVLC/3.0.12`）、`Referer`、`Cookie`，可在侧栏 `Playback headers` 中修改并持久化；通过本机回环中继附带在全部播放请求上（含 HLS 子清单、分片、密钥与初始化段）
- SQLite schema 启动自愈/迁移：补列、重命名旧列，并把历史遗留的 `browse_history` 行迁移到 `history`
- 大批量频道（5 万+）在后台 goroutine 解析并写入缓存，不阻塞 UI 线程，列表虚拟化渲染
- 主题：跟随系统 / 浅色 / 深色 / Soft dark，偏好存入 SQLite `settings` 表；UI 复刻旧版 Alma 视觉风格（配色、圆角、字号、卡片与侧栏），底层使用 MyGo 原生控件
- 播放期间通过 `mygo.Power.KeepAwake` 阻止熄屏，离开播放页、进入致命错误或退出应用时释放
- 配置管理：新增、编辑、删除（带确认）、上移/下移排序、刷新、清除缓存

## 技术栈

- 语言：Go（`go.mod` 声明 1.27.3）
- 桌面框架：MyGo v1.0.0-beta.18（原生 UI：`ui.NewSignal` / `ui.For` / `ui.List` / `ui.GridView` / `ui.Video` 等）
- 视频播放：桌面端 MyGo `ui.Video` + `ui/video.OpenURL`；Android / iOS 使用 MyGo `plugins/videoplayer`（系统 MediaPlayer / AVPlayer）并通过 `ui.WebView` 嵌入
- 播放请求头：本机回环中继（`internal/relay`），为播放请求附加自定义 `User-Agent`、`Referer`、`Cookie` 与固定 `Accept: */*`
- 存储：MyGo 内置 SQLite 插件（`plugins/sqlite`）
- 网络：标准库 `net/http` + 公共重试策略（最多 3 次重试，间隔 2 秒）

## 运行与构建

```bash
# 运行桌面应用
go run .

# 编译二进制
go build -o iptvplayer .

# 运行全部单元测试
go test ./...

# 静态检查
go vet ./...
```

应用元数据在 [`mygo.json`](./mygo.json)（应用名、Bundle ID、版本 2.1.0、图标、输出目录）。
MyGo CLI 通过 `go.mod` 的 `tool github.com/egoist/mygo/cmd/mygo` 固定版本，用 `go tool mygo` 调用，不需要单独安装或 Bun。

### 本地打包

```bash
# 查看 CLI 版本
go tool mygo version

# 构建本机平台的安装包
go tool mygo build

# 指定目标平台（逗号分隔可构建多个）
go tool mygo build -platform darwin/arm64

# Android（任意系统，需要 Android SDK + NDK + JDK 17+）
go tool mygo build -platform android

# iOS 未签名 IPA（需要 macOS + Xcode）
go tool mygo build -platform ios
```

产物输出到 `build/<os>-<arch>/`（Android 在 `build/android/`，iOS 在 `build/ios-arm64/`）：

- macOS：`IPTV Player.app` 与 `iptv-player-<version>-<arch>.dmg`
- Windows：`iptv-player-setup-<version>-<arch>.exe`
- Linux：`iptv-player-<version>-linux-<arch>.tar.gz`、`*.deb`、`*.rpm`
- Android：`iptv-player-<version>.apk` 与 `iptv-player-<version>.aab`（未配置 `android.keystore` 时使用 debug 密钥签名）
- iOS：`iptv-player-<version>.ipa`（`mygo.json` 中 `ios.distribution` 为 `unsigned`，不带签名与描述文件）

移动端播放使用 `plugins/videoplayer`：Android 上播放器通过本机回环中继访问 `http://127.0.0.1`，因此 `mygo.json` 开启了 `android.cleartextLocalhost`；iOS 在 `ios.infoPlist` 中开启 `NSAllowsLocalNetworking` 以允许 AVPlayer 访问回环中继。上游 `http://` 流由 Go 中继拉取，不依赖系统明文 HTTP 策略。

### GitHub Actions 与发布

- 推送到 `main`、面向 `main` 的 PR、以及 `workflow_dispatch` 手动触发：只运行 `go build ./...`、`go vet ./...`、`go test ./...`，不打包，也不创建或更新 Release。
- 只有推送 `v*` 标签才会打包与发布：先校验标签与 `mygo.json` 中的 `version` 一致，再按矩阵（macOS / iOS 用 `macos-latest`，Windows / Linux / Android 用 `ubuntu-latest`）执行 `go tool mygo build`，各平台产物上传为 workflow artifact，最后由 `release` job 创建或更新对应 GitHub Release，附带产物与自动生成的 release notes。
- Android 发布签名在 CI 中从 `KEYSTORE_FILE`（base64 PKCS12）、`KEYSTORE_PASSWORD`、`KEY_ALIAS` 三个 secrets 注入临时 `mygo.json` 与 `MYGO_ANDROID_KEYSTORE_PASSWORD` / `MYGO_ANDROID_KEY_PASSWORD` 环境变量；未配置这些 secrets 时退回 debug 签名并在日志中给出警告（该 APK 不能用于 Google Play 正式分发）。
- 发版步骤：更新 `mygo.json` 的 `version` 并提交，创建并推送 `v<version>` 标签即可触发打包与 Release。

### 签名与公证限制

- 本仓库未配置 Apple Developer ID 证书（`macos.signingIdentity`）和 Apple 公证凭据。CI 构建的 macOS 应用使用 ad-hoc 临时签名且未公证，只能在构建它的 Mac 上直接运行；分发到其他 Mac 会被 Gatekeeper 拦截。如需正式分发，需配置 Developer ID 签名与公证，参见 MyGo 文档「给 macOS 应用签名和公证」。
- iOS 产物为未签名 `.ipa`（`ios.distribution: "unsigned"`，无 Apple 证书与 provisioning profile）：不能直接安装到 iPhone/iPad，需通过 AltStore、Sideloadly 等侧载工具自行签名安装；上架 App Store / TestFlight 需配置 Apple Developer 证书与描述文件。
- Android CI 产物优先使用仓库的 `KEYSTORE_FILE` 等 secrets 做 release 签名；本地构建未配置 `android.keystore` 时使用 Android debug 密钥签名，仅用于测试安装，不能上传 Google Play。新版的 applicationId 为 `com.iptv.iptvPlayer`，与旧 Flutter 版（`com.iptv.iptv_player`）不同，属于另一个应用包名。
- Windows 产物未配置代码签名证书，首次运行时可能触发 SmartScreen 警告。
- 仓库未配置 `updates.github` 和 `MYGO_UPDATER_PRIVATE_KEY`，因此构建不带 `-upload`，也不会生成或发布自动更新包与签名清单。

## 播放实现选择：原生 `ui.Video` 与移动端 `plugins/videoplayer`

本项目桌面端直接使用 MyGo 原生 `ui.Video`，没有采用 Web 前端 + HLS.js 的原因：

- MyGo 的 `video.OpenURL` 使用系统媒体框架（macOS AVFoundation、Windows Media Foundation、Linux GStreamer），原生支持 HLS（`.m3u8`）；
- 不受浏览器 CORS 限制，Xtream Codes 与多数 M3U 源可直接播放；
- 播放画面与 `ZStack` 覆盖层（连接中、重连中、致命错误、缓冲指示）可以原生组合，无需 WebView 与 JS 桥接。

移动端（Android / iOS）的 `ui/video` 不提供手机播放路径（Android 返回 `ErrUnsupported`），因此通过 `internal/app/playback_mobile.go` 改用 MyGo 官方移动插件 `plugins/videoplayer`：iOS 用 AVPlayer，Android 用 MediaPlayer，支持 HLS，由 `ui.WebView` 嵌入原生 UI 视图树，并复用同一套播放看门狗（通过 `Ready`/`Playing`/`Error` 与位置停滞检测映射为缓冲状态）。播放地址同样先经过 `internal/relay` 回环中继，因此移动端也保留自定义 `User-Agent` / `Referer` / `Cookie` 请求头。

### 自定义播放请求头（User-Agent / Referer / Cookie）的实现

MyGo `video.OpenURL` 不接受自定义 HTTP 请求头，因此播放地址会先交给 `internal/relay`：

- 中继只监听 `127.0.0.1` 的临时端口（带随机路径令牌），`ui.Video` 打开的是中继 URL；
- 中继向上游发起请求时附加配置的 `User-Agent`（默认 `VLC/3.0.12 LibVLC/3.0.12`）与 `Accept: */*`；`Referer`、`Cookie` 为可选，留空则不发送对应请求头；同时透传 `Range` / `If-Range` 与 302 重定向后的请求头；
- 普通媒体流、HLS 分片、密钥与初始化段直接透传（流式复制并刷新）；
- HLS 清单会被重写：相对路径、根路径和绝对 URL 都会解析并改写为经中继的 URL，覆盖变体清单行、分片行以及 `#EXT-X-KEY` / `#EXT-X-MAP` / `#EXT-X-MEDIA` 等标签的 `URI="..."` 属性；
- 清单重定向后，相对地址以最终响应 URL 为基准解析；`data:` 与 `skd:` URI 不改写；
- 设置保存在 SQLite `settings` 表的 `user_agent`、`referer`、`cookie` 键，修改后对后续播放立即生效；侧栏 `Playback headers` 弹窗可编辑三项并重置为默认值；
- 校验规则：`User-Agent` 必填、最多 512 字符；`Referer` 可选、必须是 `http://` 或 `https://` URL、最多 2048 字符；`Cookie` 可选、最多 8192 字符；三项均禁止换行与控制字符。

相应的取舍（相对旧 Flutter 版本）：

- 仅支持自定义 `User-Agent`、`Referer`、`Cookie`（附带固定 `Accept: */*`）；不支持其它任意请求头（如 `Origin`、`Authorization`）；自定义请求头只作用于播放流量，M3U / Xtream 元数据拉取仍使用 Go 默认请求头；
- 播放流量会经过本机中继多一跳（回环网络开销，通常可忽略），上游若校验客户端 IP/连接特征，表现为来自本机而非播放器进程；
- HLS 在 macOS / Windows 上由系统解码；Linux 依赖 GStreamer 1.x 及基础插件；
- 纯音频流、原始 `.ts` 非 HLS 地址的可靠性取决于系统媒体框架，未做额外兼容；
- 无自定义倍速/清晰度切换、无画中画与字幕轨道选择（旧版也未提供）。

## 数据与迁移

- 数据库位于 MyGo 用户数据目录下的 `iptv_player.db`（`mygo.App.Path(mygo.PathUserData)`）。
- 启动时由 `internal/store` 自动建表并执行 schema 自愈：为 `configurations` 补齐新增列；把旧版 `favorites.created_at` 重命名为 `added_at`；兼容旧版 `history` 列的差异；若检测到幽灵表 `browse_history`，会把其中的频道与观看时间复制到 `history`（`INSERT OR IGNORE`），但不删除旧表。
- 表结构与旧 Flutter 版本兼容；如需沿用旧数据，把旧版的 `iptv_player.db` 复制到上述用户数据目录即可。应用不会自动扫描旧版在系统"文档"目录下的数据库文件。

## 与旧版的已知差异

- 主题保留旧版四档：跟随系统（默认 Soft dark）/ 浅色 / 深色 / Soft dark，并写入 SQLite 持久化（旧版存在 SharedPreferences，且默认 Soft dark）。
- 播放成功后会把 `lastRefreshed`、套餐到期时间与账户状态写回配置（旧版从未写入，卡片总是显示 "Not loaded yet"）。
- 收藏切换后立即刷新收藏列表与星标状态（修复旧版需手动刷新的问题）。
- 连接超时、重试耗尽（致命错误）、离开播放页和退出应用时都会释放防熄屏锁。
- 加载失败时保留旧频道列表，并在顶部显示可重试的错误条。
- 多选导出优先弹出系统保存对话框；取消保存时退回"复制到剪贴板"。
- 播放 `User-Agent` / `Referer` / `Cookie` 可在侧栏 `Playback headers` 中修改并持久化（`User-Agent` 默认值与旧版一致：`VLC/3.0.12 LibVLC/3.0.12`）。

## 测试源

以下公开测试源均已验证可访问，可在 **My Playlists → `+` → Type** 中添加：

| 名称 | 类型 | 地址 | 说明 |
|---|---|---|---|
| CN 频道 | URL | `https://iptv-org.github.io/iptv/countries/cn.m3u` | 约 34 KB，加载快，适合验证浏览/搜索/收藏/播放 |
| 全球频道 | URL | `https://iptv-org.github.io/iptv/index.m3u` | 约 2.5 MB，大量分组与 Logo，验证虚列表与分类胶囊 |
| News | URL | `https://iptv-org.github.io/iptv/categories/news.m3u` | 约 250 KB |
| Test Stream | Direct | `https://test-streams.mux.dev/x36xhzz/x36xhzz.m3u8` | HLS 直连测试流 |
| 无效地址 | Direct | `http://127.0.0.1:9/dead.m3u8` | 验证看门狗重试与 `Playback Error` 界面 |

部分公开电视台流可能因地区限制或防盗链无法播放，换一个频道即可。

## 文档

- [架构说明](./ARCHITECTURE.md)
- [开发笔记与历史故障记录](./DEV_NOTES.md)
- 旧版 Flutter 代码：[`legacy/flutter/`](./legacy/flutter/)
