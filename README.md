# mygoclip

一个用 **MyGo 原生 UI**（纯 Go 绘制，无 HTML / 无 WebView）写的剪贴板历史面板：372×552 的常驻小窗，搜索、类型筛选、固定、删除，配套 396×514 的设置窗和快捷键录制弹层。最小化后收进系统托盘，托盘右键可打开面板、打开设置或退出。历史全部存在本机，一个 bbolt 文件搞定。

| 查看页（深色） | 设置页（深色） | 快捷键弹层 |
| --- | --- | --- |
| ![panel](docs/preview-panel-dark.png) | ![settings](docs/preview-settings-dark.png) | ![shortcuts](docs/preview-shortcut-dark.png) |

查看页（浅色）：![light](docs/preview-panel-light.png)

图标是深色圆角方块 + 薄荷绿字形：`assets/icon-source.png` 经 `tools/make-icon.py` 裁到方块、抠掉白底、把圆角边缘「去白」、**压平底部那层泛白**（原稿从近黑渐变到浅灰蓝，放在深色桌面上像一块发白的污渍；脚本按行测量底色、用饱和度把薄荷笔画和白色字样单独保住，再把底色压回 9→27 的窄渐变），最后生成各个尺寸。exe 自身的图标（**任务管理器、资源管理器看到的那个**）由 `rsrc_windows_amd64.syso` 编进 PE 资源：![icon](docs/icon-check.png)

尺寸规则很简单：**字节说了算**。窗口图标、托盘（32）、标题栏（64，实际画 20px）都用「去掉 mygoclip 字样」的版本，因为 Windows 在这些地方都只画 16–48px，那行字会糊成一团灰；只有 `.ico` 里的 256/128/64 和文档图保留完整字样。

| 文件 | 尺寸 | 字样 | 用在哪 |
| --- | --- | --- | --- |
| `icon.png` | 512 | 无 | 两个窗口的图标（Alt+Tab / 任务栏缩略图） |
| `icon-256.png` | 256 | 有 | 文档、`.ico` 的大尺寸源 |
| `icon.ico` | 16–256 | 64 以上有 | exe 资源（任务管理器、资源管理器、快捷方式） |
| `tray.png` | 32 | 无 | 系统托盘 |
| `logo.png` | 64 | 无 | 标题栏（显示为 20px） |

## 下载

在 [Releases](https://gitee.com/zhaogl17/mygoclip/releases) 里取对应平台的压缩包：

| 平台 | 包 | 说明 |
| --- | --- | --- |
| Windows 10/11 x64 | `mygoclip-1.0.0-windows-amd64.zip` | 解压直接双击 `mygoclip.exe`，单文件、无控制台窗口 |
| macOS 11+（Apple 芯片） | `mygoclip-1.0.0-macos-arm64.zip` | 解压得到 `mygoclip.app`，拖进「应用程序」 |
| macOS 11+（Intel） | `mygoclip-1.0.0-macos-amd64.zip` | 同上 |

> macOS 包没有签名/公证（没有 Apple 开发者证书）。首次打开请**右键 → 打开**，或执行
> `xattr -dr com.apple.quarantine /Applications/mygoclip.app`，否则会被 Gatekeeper 拦下。

## 快速开始

需要 Go 1.27+（MyGo 原生 UI 只依赖 Go，不需要 Node、cgo、WebView2）。

```bash
go run .                                  # 直接跑（会带一个控制台窗口）
build.bat                                 # Windows 发布版：无控制台、去符号，12 MB
go test ./...                             # 存储层 + 界面层的测试
```

`build.bat` 等价于 `go build -trimpath -ldflags "-s -w -H windowsgui"`，并在 `rsrc` 可用时顺手重建图标资源。macOS 上直接 `./build.sh` 即可（`go build -trimpath -ldflags "-s -w"`）。

要打发布包（Windows zip + macOS arm64/amd64 的 `.app`）用：

```bash
python3 tools/make-release.py 1.0.0     # 产物在 dist/，每个包附带 README
```最后那个 `-H windowsgui` 是关掉终端黑窗口的关键：它把 PE 子系统标成 GUI（否则 Go 默认按控制台程序链接，双击就弹一个黑框）。代价是没有 stderr 可看，所以运行日志写到 `%AppData%\mygoclip\mygoclip.log`，启动失败会弹一个系统消息框。

启动后按 **Ctrl + Shift + V**（macOS 为 Cmd + Shift + V）在任意应用里唤出面板；这个组合和「聚焦搜索」的组合都能在设置里点「快捷键」重新录制。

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

## 界面

- **标题栏**：无边框窗口自绘，整条可拖动窗口；图标、最小化到托盘、隐藏到托盘。
- **托盘**：通知区常驻同一个剪贴板图标，**左键单击直接打开面板**，右键出菜单「显示面板 / 设置 / 退出」（无分隔线、标签取短，菜单更紧凑）；登录自启时直接以托盘启动，不打断桌面。
- **搜索**：边输入边过滤，只扫内存里的元数据，不碰磁盘正文。
- **复制即粘贴**：召唤面板时会记下当时的前台窗口；双击一条记录后先写剪贴板，收起面板，再确认那个窗口重新拿到了焦点，才发 Ctrl+V。焦点没回来就按兵不动——内容留在剪贴板，面板里提示「已复制到剪贴板」，不会把内容打到错误的窗口里。
- **只复制**：`Ctrl/Cmd + C` 与右键菜单的「复制」只写剪贴板并提示，不尝试粘贴。
- **复制即置顶**：每次复制（双击或菜单）都会刷新这条记录的「时间」并把它挪到列表最前，相当于重新复制了一次；固定项仍在最上面那一组里。
- **类型切换**：全部 / 文本 / 链接 / 图片 / 文件，分段控件按设计稿的 token 自绘。
- **列表**：虚拟滚动（只构建可见行），每行是「类型图标 + 摘要 + 类型·来源 + 相对时间 + 固定按钮」，选中行只靠一层淡蓝底色表示，固定项置顶；**右键**任意一行可「复制 / 删除」。行的边框与固定按钮的位置恒占空间，鼠标移入移出不会重排。
- **状态栏**：键位提示、条数、设置入口。
- **设置窗**：开机自启、最大历史、忽略重复、快捷键入口、主题（跟随系统/浅色/深色）、紧凑行高、暂停记录、清除历史；底部一行小字是版本与「N 条记录 · 占用 · 打开数据目录」。标题栏右侧是最小化/关闭，和面板同一套自绘按钮，不出现系统按钮。
- **窗口不再互相遮挡**：设置页贴着面板右侧打开（右边放不下就放左侧），打开期间面板自动取消置顶；关掉设置页后恢复置顶。齿轮是开关，再点一次就关掉设置页。
- **快捷键弹层**：点「唤出面板」或「聚焦搜索」进入录制态，按住 Ctrl / Alt / Shift 再按一个键即可；无修饰键、与其他项冲突、被系统占用都会在底部提示（红字），Esc 取消、完成/点击遮罩关闭。

深色 / 浅色两套 token 都按设计稿取值（`#18181b` / `#27272a` / `#3f3f46` / `#3b82f6` …），主题切换时两个窗口与窗口底色一起变。

## 存储方案：单文件 bbolt + 元数据/正文分离

选型目标：**轻量**（不引入 CGO、不起服务、单文件、可随应用拷走）＋**性能**（列表秒开，翻页不等磁盘）。

- **[bbolt](https://github.com/etcd-io/bbolt) v1.5**：纯 Go 的 B+ 树单文件 KV，mmap 读、写事务原子、无需 cgo（SQLite 的纯 Go 驱动体积大一个量级，且剪贴板历史不需要 SQL/FTS）。一个文件 `history.db`，默认大小 32 KB～。
- **分桶存放**，让列表只读元数据：

  | bucket | key | value |
  | --- | --- | --- |
  | `items` | uint64 ID | JSON 元数据：类型、单行摘要、来源应用、字节数、哈希、固定位、时间 |
  | `blobs` | uint64 ID | 正文：文本原文 / PNG / 文件路径列表 |
  | `hashes` | 12 字节 SHA-256 前缀 | ID（去重索引） |
  | `meta` | `seq` / `settings` | 自增序号、设置 JSON |

  打开面板只遍历 `items`（几千条元数据几毫秒），**正文在真正复制某一项时才读**（`Content(id)`），所以历史里躺着 50 MB 图片也不影响列表速度。

- **去重 O(1)**：每次写入算 payload 的 SHA-256 前缀，命中 `hashes` 就把旧条目提到最前（保留固定位），不新增记录；内存里同时维护同构的 `map[hash]id`，轮询器判断“这条我见过”时连读事务都不用开。
- **搜索在内存**：加载时把「摘要 + 来源」小写后挂到 `Item.Haystack`（不落盘），输入即 `strings.Contains` 全量扫。本机实测 5000 条全量过滤 ≈ **33 µs**，所以没有必要上倒排索引或 FTS，省下一个索引的写放大。
- **修剪**：超过「最大历史」时从最旧的非固定条目开始删（元数据、正文、哈希索引一起删）；固定项永不自动清理，「清除全部历史」也保留固定项。
- **写入节流**：剪贴板 500 ms 轮询一次，内容哈希不变就不写；图片解码成 PNG 比较贵，因此图片分支最多每 2 秒尝试一次。
- **设置同库**：偏好（历史上限、去重、主题、快捷键、暂停）和 `seq` 一起存在 `meta` 桶，不需要第二个配置文件；开机自启是系统状态，不重复存。
- **来源应用**：Windows 下用 `user32!GetForegroundWindow` + `QueryFullProcessImageNameW` 取前台进程名（四次系统调用，无进程枚举），映射成 Chrome / VS Code / 飞书 / 企业微信 等友好名；其他平台留空显示“剪贴板”。

数据文件位置：

| 平台 | 路径 |
| --- | --- |
| Windows | `%AppData%\mygoclip\history.db` |
| macOS | `~/Library/Application Support/mygoclip/history.db` |
| Linux | `~/.config/mygoclip/history.db` |

## 只跑一个实例

历史存在一个 bbolt 文件里，而 bbolt 对文件加**排他锁**：第二个实例打开同一个 `history.db` 会一直等到两秒超时，然后报一句 `timeout`，看起来像 bug。所以实例判定放在打开数据库**之前**：

- `single.Acquire("mygoclip")` 先抢一个命名互斥量 `Local\mygoclip-instance`（Windows）或临时目录里的 `mygoclip.lock`（flock）；
- 抢到 → 正常启动，同时创建一个自动复位事件 `Local\mygoclip-show`；
- 没抢到 → 说明已有实例在跑：`SetEvent` 通知它「出来一下」，然后本进程直接退出（退出码 0，不弹窗、不写日志）。

第一个实例有个 goroutine 常驻 `WaitForSingleObject` 等这个事件，收到就 `window.Update(app.ShowPanel)`（窗口方法自己会切到 UI 线程）。所以**再次双击图标 = 把面板唤到前面**，而不是又开一个。

两个细节：

- 事件在抢到互斥量时立刻创建，所以「第一个还在启动中、第二个就来了」也能接住；
- 万一真的撞上被占用（比如用户还开着没退干净的旧版本），`store.Open` 会把 bbolt 的 `timeout` 翻译成「数据库被占用（路径），可能已有一个 mygoclip 在运行」，而不是只丢一个 `timeout` 给用户。

## 内存

任务管理器里有两个数：**内存（活动的专用工作集）≈ 60 MB**、**提交大小 ≈ 72–78 MB**。它们几乎都不是剪贴板数据，而是「MyGo 用 D3D11 + DirectComposition 把每个像素画出来」这笔固定开销。

实测拆解（本机，Release 构建，剪贴板里是文字）：

| 配置 | 提交大小 | 工作集 |
| --- | --- | --- |
| 纯 Go 程序，无界面 | 12.9 MB | 11.3 MB |
| MyGo `App.Run()`，还没建窗口 | 46.5 MB | 14.3 MB |
| MyGo 空窗口（372×552） | 66.9 MB | 51.6 MB |
| **mygoclip 本体**（面板 + 列表 + 数据库） | **71.9 MB** | **58.2 MB** |

逐行看：

- 第一行是 Go 运行时本身。虚拟地址 5 GB 是运行时预留的地址空间（不是内存），任务管理器里的「提交大小」才是真正记账的那部分。
- 第二行：`App.Run()` 一进来就建 D3D11 设备 + DXGI + DirectComposition，显卡的用户态驱动一起被拉起来（这台机器是 AMD，`atidxx64.dll` 镜像 31 MB），提交量从 12.9 直接跳到 46.5。
- 第三行：一个窗口要一套交换链、字形图集和图层纹理，再加 ~20 MB。
- 第四行：**应用自己只占最后 ~5 MB**；Go 堆的存活对象只有 **1.5 MB**（`heapSys` 7.7 MB，runtime 全部 `Sys` 12.2 MB）。

也就是说，60 MB 里约 50 MB 是框架的 GPU 栈。MyGo 在 Windows 上没有 GDI/软件渲染兜底（`internal/windows` 只有 `d3d11.NewComposed`），这块钱不是改应用代码能省掉的。

真正能控的三处已经控住了：

- **剪贴板序列号**：`GetClipboardSequenceNumber()` 每 500 ms 读一次（一次系统调用），没变化就直接返回。否则每轮都要把剪贴板里的图片整张解码成 PNG 再算哈希，一张 4K 截图就是几十 MB 的反复分配。
- **`GOGC=50`**：常驻程序本来就闲，早点回收换更低峰值。
- **大图及时归还**：写入超过 256 KB 的图片后调用 `debug.FreeOSMemory()`（20 秒最多一次），把解码用的页还给系统。

## 代码结构

```
main.go                    应用装配：数据目录、窗口、托盘与菜单、全局快捷键、剪贴板轮询
assets/                    内嵌图标（go:embed）：窗口、托盘、标题栏、ico
rsrc_windows_amd64.syso    exe 自己的图标资源（任务管理器 / 资源管理器显示的就是它）
tools/make-icon.py         从原始稿生成各尺寸图标（Pillow；含多尺寸 ico 写入）
internal/store/store.go    bbolt 存储：分桶、去重、修剪、设置、统计
internal/clip/watch.go     剪贴板轮询器（文本 / 文件 / 图片），写库后通知 UI
internal/clipboard/        剪贴板序列号（Windows），没变化就不读内容
internal/single/           单实例：命名互斥量 + 唤出事件（Windows）/ flock（其他平台）
internal/paste/            把条目粘回原窗口：取前台窗口、校验焦点、发 Ctrl+V
internal/source/           前台应用名（Windows 实现 + 其他平台空实现）
internal/views/app.go      应用状态、过滤排序、复制/删除/固定、两个窗口的生命周期
internal/views/panel.go    查看页视图（标题栏、搜索、分段、列表行、状态栏）
internal/views/settings.go 设置页视图
internal/views/theme.go    设计 token 与 MyGo Theme 的映射
internal/views/icons.go    内联 SVG 图标
internal/views/keys.go     快捷键组合：展示、解析、录制键表、加速器
```

## 测试

```bash
go test ./...          # 存储层：去重、修剪、清空保留固定项、类型判定
                       # 界面层：用 ui.Tester 无窗口渲染，验证行渲染、点击选中、搜索过滤、Del 删除、固定置顶、
                       #        快捷键录音（合法/缺修饰键/冲突）与弹层渲染
```

界面快照（无需显示器，直接把视图渲染成 PNG）：

```bash
mkdir -p /tmp/shots
MYGOCLIP_SNAPSHOT=/tmp/shots go test ./internal/views -run TestSnapshots
```

## 已知边界

- **自动粘贴只在 Windows 上生效**：用 `GetForegroundWindow` + `keybd_event` 实现，且只在目标窗口真的拿回焦点时才按键；其他平台退化为「复制到剪贴板 + 提示」，不会误按键。
- **图片**始终记录（每 2 秒最多读一次），只存 PNG 快照，不生成缩略图（列表里用设计稿的渐变占位块），避免为每张图解码、上传纹理。
- **开机自启**走 MyGo 的登录项（Windows 是用户 Run 项 + `--mygo-opened-at-login` 参数，Linux 是 XDG autostart，macOS 是登录项）；由系统登录启动时直接停在托盘，不弹面板。
- **来源应用**目前只在 Windows 上识别；其他平台显示“剪贴板”。
- **单实例**：靠命名互斥量（Windows）或 flock 锁文件守护，重复启动不会再开第二个窗口或第二个托盘图标；后启动的那个会把已在运行的面板唤到前面，然后自己退出（见下文「只跑一个实例」）。
- **托盘图标**是 32px PNG（已去掉字样），系统按 DPI 缩放；16px 时薄荷字形仍认得出，但方块下部的渐变会压成一条浅灰。
- **快捷键占用**：录制时先尝试注册全局键，被其他应用占用则回滚并提示；「聚焦搜索」是窗口内快捷键，不经过系统。
- **排版细节**：设置页的开关沿用系统控件的尺寸（32×18 是设计稿的尺寸，MyGo 原生 Switch 略大），其余尺寸、圆角、间距按设计稿。

设计稿来源：[mygoclip-ui](https://www.workbuddy.cn/space/d/7E5aW34APs18SzeDlSJ4zl)
