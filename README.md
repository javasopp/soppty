# soppty

**简体中文** | [English](README.en.md)

桌面 SSH 客户端：终端、SFTP、端口转发、远程桌面，一个窗口里全有。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/readme-dark.png">
  <source media="(prefers-color-scheme: light)" srcset="assets/readme-light.png">
  <img alt="soppty" src="assets/readme-light.png" width="276">
</picture>

soppty 是 [Motty](https://github.com/t8y2/motty) 的个人衍生版本。本项目独立维护，
与 Motty 官方没有隶属关系，也不使用 Motty 的名称与图标。功能上目前与 Motty 一致，
差异见下面的「本分支改了什么」。

## 它是什么

一个窗口装下一次会话的全部界面：

- **终端** —— SSH、telnet、串口和 Mosh，支持分屏与标签页，滚动历史在重连之后还在。
- **文件** —— 终端旁边的 SFTP 与 SCP，带传输队列和文件预览。
- **端口转发** —— 本地、远程、SOCKS5 和 HTTP CONNECT，规则按主机保存。
- **远程桌面** —— VNC 与 RDP；服务器只监听回环地址时，可以搭在 SSH 主机上过去。
- **主机管理** —— 分组、标签、颜色和图标，可从 OpenSSH config、PuTTY、MobaXterm、
  Xterminal、Xshell、FinalShell、SecureCRT、Tabby、WinSCP 等导入；密码存放在
  AES-256-GCM 保险库中，密钥交给系统密钥存储保管。
- **AI 助手** —— 读同一个终端的助手面板。

soppty（以及它衍生自的 Motty）用 Go 写在 [Viva](https://github.com/vivaui/viva) 之上，
通过 Metal、Direct3D、Vulkan 直接绘制：没有 Electron 运行时，没有内嵌浏览器，
没有 JavaScript 层，窗口不被操作时不会重绘。

## 下载

[最新版本](https://github.com/javasopp/soppty/releases/latest)提供一键安装程序和绿色版：

- **一键安装程序（推荐）**：下载 `soppty-<版本>-windows-amd64-setup.exe`。它使用
  与 Motty 相同的 NSIS/MUI2 安装流程：欢迎 → 选择安装目录 → 安装 → 完成。
  **如果电脑有 D 盘，默认目录是 `D:\soppty`**；否则默认
  `%LOCALAPPDATA%\Programs\Soppty`。完成页可以勾选“运行 Soppty”和
  “创建桌面快捷方式”；安装窗口关闭后主程序才启动。不需要证书，也没有 MSIX。
- **绿色版 zip**：解压到任意目录，运行 `soppty.exe`，不需要安装，删除目录即卸载。

安装程序是普通 Windows 程序，没有终端窗口。因为目前没有商业代码签名证书，Windows
SmartScreen 可能提示“未知发布者”，选择“更多信息 → 仍要运行”即可。macOS 与 Linux
请按下面的「构建」自行编译。

## 自动更新

从 0.3.0 起，应用会读取 GitHub Release 里的 `latest.json`，校验每个包的
minisign 签名和 SHA-256，然后：

- 安装版和绿色版都按绿色版方式更新：退出后替换安装目录里的 exe 并重启。

从 0.2.x 或 0.3.0 MSIX 版升级到 0.4.5 需要手动运行一次新的 `setup.exe`；它会把应用
装到你选择的目录，用户数据仍在 `%APPDATA%\soppty`。之后的版本可以在应用内完成。

## 界面

![监视面板：三台主机的 CPU、内存、网络和磁盘](assets/readme-dashboard.png)

![传输中心：上传、下载、暂停和失败的记录](assets/readme-transfers.png)

## 导入

主机列表右上角的 **Import/Export** 打开导入对话框，支持 OpenSSH config、PuTTY、
MobaXterm、Xterminal、Xshell、FinalShell、SecureCRT、Tabby 和 WinSCP。Xterminal
的 JSON 导出直接选文件即可；分组层级、端口和登录名都保留，明文口令会先询问是否存入
保险库。`local-store.db` 也可以选，程序按文件内容而不是扩展名判断格式。

## 本分支改了什么

- **一个快捷键支持多个按键。** 一行快捷键保存的是一组按键：Copy 可以同时是
  `Ctrl+C` 和 `Alt+C`，Windows 上想保留 Mac 手感的用户正需要这个。捕获弹窗把每个键
  显示成一枚胶囊，`+` 追加一个，胶囊上的 × 单独移除；设置页那一行显示前两个，
  其余折叠成 `+N`（例如 `Ctrl+C / Alt+C +3`）。绑定会保存，重启后恢复，冲突仍会被拒绝。
- **分组可以有自己的颜色。** 分组右键菜单里的「分组颜色」给出十种色板和一个取色器；
  选中后分组的文件夹图标和名称一起变色，主机列表、分组栏和会话管理器三处同步。
  显示时会按当前主题调整明暗，浅色和深色主题下都看得清；颜色本身随配置保存，也随
  主机目录导出到另一台机器。
- **可以直接导入 Xterminal 的 JSON 导出。** 导入菜单里选 Xterminal 再选那个 `.json`
  文件：分组层级（`123/333`）会变成同样的分组树，明文口令会作为候选，在保存前询问
  是否存入保险库；RDP、VNC、Telnet 等本程序不支持的记录计为跳过，私钥只计数、不读取。
- **与 Motty 相同的 NSIS/MUI2 安装向导和无终端启动。** 安装程序默认选
  `D:\soppty`（没有 D 盘时用用户目录），完成页可创建桌面快捷方式并在关闭安装器
  后启动；Windows 版按 GUI 子系统构建，运行时不会弹出终端。更新源 `latest.json` 的每个文件都带 minisign 签名，安装版和
  绿色版都能在应用内替换。
- **复制连接不再询问位置。** 主机工具栏和右键菜单的「复制」都直接在当前文件夹
  生成副本，不再只写入内部剪贴板，也不再弹出位置选择；要换位置，拖动副本即可。
- **可以批量拖动连接。** 在主机列表勾选多个连接后，拖动其中任意一个到文件夹，
  所有勾选连接会一起移动。
- **文件自动保存且正常保存不弹窗。** 编辑文件停止输入约 0.7 秒后自动保存，默认开启；
  可在「设置 → 文件 → 公共设置」关闭，关闭后用 Ctrl+S 手动保存。正常保存直接写入，
  不弹确认框；保存期间仍可继续输入，不会锁住编辑器。如果旧编码无法表示新内容，
  自动保存会停止并提示，手动保存时可确认按 UTF-8 保存。远程文件会写回服务器。
- **Ctrl+A 全选终端内容。** 选中当前终端的全部滚动内容，随后用 Ctrl+C 或
  Ctrl+Shift+C 复制，方便一次贴给 AI。终端内 Ctrl+A 不再发送 shell 的行首控制符。
- **没有分组的连接默认最下面。** 新建时不选分组，连接显示在主机树所有分组之后；
  分组选择器提供“不分组（根目录）”。从分组右键新建主机仍会预填该分组。
- **Alt+W 关闭标签页。** Ctrl+W / Command+W 仍是主快捷键，Alt+W 是附加绑定；
  升级时旧配置会一次性补上 Alt+W。终端里 Ctrl+W 仍属于 shell，关闭当前标签页请用
  Alt+W。
- **名称、图标、bundle id、数据目录和更新源都是 soppty 自己的**，见 `viva.toml`。

其余功能与 fork 时的上游 Motty 一致（提交 `e67d5464`）。

## 构建

需要 Go 1.26 或更高版本。界面框架要从同级目录构建：

```sh
# 本 fork 使用下面的 Viva 提交；上游 main 已移除这里仍在用的 ui.C，
# 在适配新 API 之前请固定这个提交。
git clone https://github.com/vivaui/viva.git ../viva
git -C ../viva checkout 5a1195377235b6dbcfc451bceb871c1998a21b4f

# Windows（GUI 子系统，不弹终端）
go build -ldflags "-H=windowsgui" -o build/soppty.exe ./cmd/soppty

# macOS / Linux
go build -o build/soppty ./cmd/soppty
```

开发版多一个组件画廊，并使用独立的数据目录：

```sh
go build -tags dev -o build/soppty-dev ./cmd/soppty
```

数据目录：Windows 为 `%APPDATA%\soppty`，macOS 为 `~/Library/Application Support/soppty`，
Linux 为 `~/.config/soppty`；`SOPPTY_DATA_DIR` 可以覆盖。开发版使用旁边的 `soppty-dev`。

图标由 `assets/icon.png` 一套母版派生：侧栏与关于页的字标、Windows 可执行文件的资源
都由 `assets/make-lockups.py` 生成，换图标时重跑一次即可。

## 许可

[Apache License 2.0](LICENSE)。版权、fork 声明与第三方声明见 [NOTICE](NOTICE)。

soppty 的名称与图标归本项目作者所有。Motty 及其名称、图标归 Motty 项目所有，
本项目不使用。
