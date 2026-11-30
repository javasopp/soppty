# soppty

**简体中文** | [English](README.en.md)

桌面 SSH 客户端：终端、SFTP、端口转发、远程桌面，一个窗口里全有。

![soppty](assets/lockup-dark.png)

soppty 是 [Motty](https://github.com/t8y2/motty) 的个人衍生版本。本项目独立维护，
与 Motty 官方没有隶属关系，也不使用 Motty 的名称与图标。功能上目前与 Motty 一致，
差异见下面的「本分支改了什么」。

## 它是什么

一个窗口装下一次会话的全部界面：

- **终端** —— SSH、telnet、串口和 Mosh，支持分屏与标签页，滚动历史在重连之后还在。
- **文件** —— 终端旁边的 SFTP 与 SCP，带传输队列和文件预览。
- **端口转发** —— 本地、远程、SOCKS5 和 HTTP CONNECT，规则按主机保存。
- **远程桌面** —— VNC 与 RDP；服务器只监听回环地址时，可以搭在 SSH 主机上过去。
- **主机管理** —— 分组、标签、颜色和图标，可从 OpenSSH config、PuTTY、MobaXterm
  等导入；密码存放在 AES-256-GCM 保险库中，密钥交给系统密钥存储保管。
- **AI 助手** —— 读同一个终端的助手面板。

soppty（以及它衍生自的 Motty）用 Go 写在 [Viva](https://github.com/vivaui/viva) 之上，
通过 Metal、Direct3D、Vulkan 直接绘制：没有 Electron 运行时，没有内嵌浏览器，
没有 JavaScript 层，窗口不被操作时不会重绘。

## 本分支改了什么

- **一个快捷键支持多个按键。** 一行快捷键保存的是一组按键：Copy 可以同时是
  `Ctrl+C` 和 `Alt+C`，Windows 上想保留 Mac 手感的用户正需要这个。捕获弹窗把每个键
  显示成一枚胶囊，`+` 追加一个，胶囊上的 × 单独移除；设置页那一行显示前两个，
  其余折叠成 `+N`（例如 `Ctrl+C / Alt+C +3`）。绑定会保存，重启后恢复，冲突仍会被拒绝。
- 名称、图标、bundle id、数据目录和更新源都是 soppty 自己的，见 `viva.toml`。

其余功能与 fork 时的上游 Motty 一致（提交 `e67d5464`）。

## 构建

需要 Go 1.26 或更高版本。界面框架要从同级目录构建：

```sh
git clone https://github.com/vivaui/viva.git ../viva
go build -o build/soppty ./cmd/soppty
```

开发版多一个组件画廊，并使用独立的数据目录：

```sh
go build -tags dev -o build/soppty-dev ./cmd/soppty
```

数据目录：Windows 为 `%APPDATA%\soppty`，macOS 为 `~/Library/Application Support/soppty`，
Linux 为 `~/.config/soppty`；`SOPPTY_DATA_DIR` 可以覆盖。开发版使用旁边的 `soppty-dev`。

## 许可

[Apache License 2.0](LICENSE)。版权、fork 声明与第三方声明见 [NOTICE](NOTICE)。

soppty 的名称与图标归本项目作者所有。Motty 及其名称、图标归 Motty 项目所有，
本项目不使用。
