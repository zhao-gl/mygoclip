# mygoclip 1.0.0

用 **MyGo 原生 UI**（纯 Go 绘制，无 HTML / 无 WebView）写的剪贴板历史面板。一个 372×552 的常驻小窗，搜索、类型筛选、固定、删除，历史全部留在本机的一个 bbolt 文件里。

## 下载

| 平台 | 文件 | 说明 |
| --- | --- | --- |
| Windows 10/11 x64 | `mygoclip-1.0.0-windows-amd64.zip` | 解压后双击 `mygoclip.exe`，单文件、无控制台窗口 |
| macOS 11+ Apple 芯片 | `mygoclip-1.0.0-macos-arm64.zip` | 解压得到 `mygoclip.app`，拖进「应用程序」 |
| macOS 11+ Intel | `mygoclip-1.0.0-macos-amd64.zip` | 同上 |

> macOS 包没有签名和公证（没有 Apple 开发者证书）。首次打开请**右键 → 打开**，或先执行
> `xattr -dr com.apple.quarantine /Applications/mygoclip.app`，否则会被 Gatekeeper 拦下。

## 功能

- **查看页**：搜索、全部/文本/链接/图片/文件 五段筛选、固定置顶、删除、右键「复制 / 删除」、相对时间、来源应用
- **双击即粘贴**：先写剪贴板，收起面板，确认原来的窗口重新拿到焦点之后再发 Ctrl+V（Windows）；拿不到焦点就只复制并提示
- **复制即置顶**：用过的记录时间刷新、跳到最前
- **设置页**：开机自启、最大历史、忽略重复、主题（跟随系统/浅色/深色）、紧凑行高、暂停记录、清除历史、打开数据目录
- **快捷键录制**：唤出面板与聚焦搜索都能自己录，冲突或被系统占用会提示并回滚
- **系统托盘**：左键单击开面板，右键「显示面板 / 设置 / 退出」；登录自启时直接停在托盘
- **单实例**：再次启动不会开第二个窗口，而是把已在运行的面板唤到前面

## 存储

单文件 bbolt：`items` 只放元数据、`blobs` 放正文、`hashes` 放 SHA-256 前缀做 O(1) 去重、`meta` 放设置。列表只读元数据，正文在真正复制时才读。Windows 上用剪贴板序列号判断有没有变化，没变就不读内容。

数据目录：Windows `%AppData%\mygoclip`，macOS `~/Library/Application Support/mygoclip`。

## 已知限制

- 自动粘贴（双击后直接粘进原窗口）只在 Windows 上生效；macOS/Linux 退化为「复制到剪贴板 + 提示」。
- 「再次启动唤出已有窗口」依赖 Windows 的命名事件；macOS/Linux 上第二个实例仍然会直接退出，只是不会把窗口调出来。
- 来源应用识别只在 Windows 上实现，其他平台显示「剪贴板」。

## 从源码构建

```bash
go run .                     # 跑起来（带控制台窗口）
build.bat                    # Windows 发布版：无控制台、去符号
./build.sh                   # macOS / Linux
python3 tools/make-release.py 1.0.0   # 三个平台的发布包，产物在 dist/
```
