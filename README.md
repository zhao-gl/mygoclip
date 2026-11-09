# mygoclip

用 **MyGo 原生 UI**（纯 Go 绘制，无 HTML / 无 WebView）写的剪贴板历史面板：372×552 常驻小窗 + 396×514 设置窗，最小化收进系统托盘，历史全部存在本机一个 bbolt 文件里。

| 查看页 | 设置页 | 快捷键弹层 |
| --- | --- | --- |
| ![panel](docs/preview-panel-dark.png) | ![settings](docs/preview-settings-dark.png) | ![shortcuts](docs/preview-shortcut-dark.png) |

浅色主题：![light](docs/preview-panel-light.png)

## 下载

在 [Releases](https://gitee.com/zhaogl17/mygoclip/releases) 里取对应平台的压缩包：

| 平台 | 文件 | 用法 |
| --- | --- | --- |
| Windows 10/11 x64 | `mygoclip-1.0.0-windows-amd64.zip` | 解压双击 `mygoclip.exe`，单文件、无控制台 |
| macOS 11+（Apple 芯片） | `mygoclip-1.0.0-macos-arm64.zip` | 解压得到 `mygoclip.app`，拖进「应用程序」 |
| macOS 11+（Intel） | `mygoclip-1.0.0-macos-amd64.zip` | 同上 |

> macOS 包没有签名和公证。首次打开请**右键 → 打开**，或执行
> `xattr -dr com.apple.quarantine /Applications/mygoclip.app`。

## 功能

- **唤出**：`Ctrl + Shift + V`（macOS 为 `Cmd + Shift + V`）在任意应用里开关面板，组合键可在设置里重录。
- **搜索与筛选**：边输入边过滤；全部 / 文本 / 链接 / 图片 / 文件 五段切换。
- **双击即粘贴**：先写剪贴板、收起面板，确认原窗口重新拿到焦点后再发 Ctrl+V（Windows）；拿不到焦点就只复制并提示，不会打错窗口。
- **复制即置顶**：用过的记录刷新时间、跳到最前；可固定、删除，右键菜单「复制 / 删除」。
- **托盘常驻**：左键单击开面板，右键「显示面板 / 设置 / 退出」；登录自启时直接停在托盘。
- **单实例**：再次启动只是把已在运行的面板唤到前面，不会开第二个窗口。
- **设置**：开机自启、最大历史、忽略重复、主题（跟随系统 / 浅色 / 深色）、紧凑行高、暂停记录、清除历史。

## 快捷键

| 按键 | 作用 |
| --- | --- |
| `Ctrl/Cmd + Shift + V` | 全局唤出 / 收起面板（可改） |
| 直接输入 | 搜索（打开面板即可输入） |
| `Ctrl/Cmd + F` | 聚焦搜索框（可改） |
| `↑` `↓` | 上下选择 |
| 双击某行 | 复制并粘贴回原窗口（原窗口还能拿到焦点时） |
| `Del` | 删除选中项 |
| `Esc` | 收起面板 |

## 存储

**[bbolt](https://github.com/etcd-io/bbolt) 单文件 + 元数据/正文分离**：`items` 只放元数据、`blobs` 放正文、`hashes` 放 SHA-256 前缀做去重、`meta` 放设置。列表只读元数据（几千条几毫秒），正文在真正复制某一项时才读，所以历史里躺着几十 MB 图片也不拖慢列表；搜索直接扫内存里的摘要（5000 条约 33 µs），不建索引。超过上限时从最旧的非固定条目开始修剪，固定项永不自动清理。

| 平台 | 数据文件 |
| --- | --- |
| Windows | `%AppData%\mygoclip\history.db` |
| macOS | `~/Library/Application Support/mygoclip/history.db` |
| Linux | `~/.config/mygoclip/history.db` |

## 构建

需要 Go 1.27+，不需要 Node、cgo、WebView2。

```bash
go run .                              # 跑起来（带控制台窗口）
build.bat                             # Windows 发布版：无控制台、去符号
./build.sh                            # macOS / Linux
go test ./...                         # 存储层 + 界面层测试
python3 tools/make-release.py 1.0.0   # 三个平台的发布包，产物在 dist/
```

`-H windowsgui` 把 PE 子系统标成 GUI，双击不弹黑框；代价是没有 stderr，所以日志写到 `%AppData%\mygoclip\mygoclip.log`，启动失败会弹一个系统消息框。

界面测试用 `ui.Tester` 无窗口渲染，还能直接输出 PNG 快照：

```bash
MYGOCLIP_SNAPSHOT=/tmp/shots go test ./internal/views -run TestSnapshots
```

## 结构

```
main.go                    应用装配：数据目录、窗口、托盘与菜单、全局快捷键、剪贴板轮询
internal/store/            bbolt：分桶、去重、修剪、设置
internal/clip/             剪贴板轮询（文本 / 文件 / 图片），序列号没变就不读内容
internal/single/           单实例：命名互斥量 + 唤出事件（Windows）/ flock
internal/paste/            粘回原窗口：取前台窗口、校验焦点、发 Ctrl+V
internal/source/           前台应用名（Windows）
internal/views/            查看页、设置页、设计 token、图标、快捷键组合
assets/ + rsrc_*.syso      内嵌图标（go:embed）与 exe 的图标资源
tools/                     图标生成、发布打包、发布脚本
```

图标源是 `assets/icon-source.png`，`tools/make-icon.py` 负责裁方块、去白底、压平底部泛白并生成各尺寸（含多尺寸 `.ico` / `.icns`）；exe 自身的图标由 `rsrc` 生成 `rsrc_windows_amd64.syso` 编进 PE 资源，所以任务管理器、资源管理器里也是它。

## 已知限制

- **自动粘贴只在 Windows 生效**；macOS / Linux 退化为「复制到剪贴板 + 提示」。「再次启动唤出面板」同样只在 Windows 生效，其他平台第二个实例直接退出。
- **来源应用**只在 Windows 识别，其他平台显示「剪贴板」。
- **内存约 58 MB**：其中 ~50 MB 是 MyGo 的 D3D11 + DirectComposition 渲染栈（框架在 Windows 没有软件渲染兜底），应用自身只占 ~5 MB，Go 堆存活 1.5 MB。

设计稿来源：[mygoclip-ui](https://www.workbuddy.cn/space/d/7E5aW34APs18SzeDlSJ4zl)
