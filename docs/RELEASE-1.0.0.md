# mygoclip 1.0.0

用 **MyGo 原生 UI**（纯 Go 绘制，无 HTML / 无 WebView）写的剪贴板历史面板：372×552 常驻小窗 + 设置窗，最小化收进系统托盘，历史存在本机一个 bbolt 文件里。

## 下载

| 平台 | 文件 | 用法 |
| --- | --- | --- |
| Windows 10/11 x64 | `mygoclip-1.0.0-windows-amd64.zip` | 解压双击 `mygoclip.exe`，单文件、无控制台 |
| macOS 11+（Apple 芯片） | `mygoclip-1.0.0-macos-arm64.zip` | 解压得到 `mygoclip.app`，拖进「应用程序」 |
| macOS 11+（Intel） | `mygoclip-1.0.0-macos-amd64.zip` | 同上 |

> macOS 包没有签名和公证。首次打开请**右键 → 打开**，或执行
> `xattr -dr com.apple.quarantine /Applications/mygoclip.app`。

## 这个版本有什么

- `Ctrl + Shift + V`（macOS `Cmd + Shift + V`）在任意应用里开关面板，组合键可重录
- 搜索 + 全部 / 文本 / 链接 / 图片 / 文件 五段筛选
- **双击即粘贴**：写剪贴板 → 收起面板 → 确认原窗口拿回焦点再发 Ctrl+V（Windows）
- 复制即置顶、固定、删除，右键菜单「复制 / 删除」
- 托盘常驻：左键开面板，右键「显示面板 / 设置 / 退出」；登录自启直接停在托盘
- 单实例：再次启动只把已运行的面板唤到前面
- 设置：开机自启、最大历史、忽略重复、主题、紧凑行高、暂停记录、清除历史

## 已知限制

- 自动粘贴、来源应用识别、单实例唤出都依赖 Windows API；macOS / Linux 退化为「复制到剪贴板 + 提示」。
- macOS 包未签名 / 未公证，首次打开需右键 → 打开。
- 内存约 58 MB，其中 ~50 MB 是 MyGo 的 D3D11 + DirectComposition 渲染栈，应用自身约 5 MB。

## 数据位置

Windows `%AppData%\mygoclip\history.db`，macOS `~/Library/Application Support/mygoclip/history.db`。

## 从源码构建

```bash
go run .                              # 跑起来
build.bat                             # Windows 发布版（无控制台）
./build.sh                            # macOS / Linux
python3 tools/make-release.py 1.0.0   # 打三个平台的发布包
```

需要 Go 1.27+，不需要 Node、cgo、WebView2。
