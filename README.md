# Shardir

<p align="center">
  <strong>轻量级本地文件共享工具</strong><br>
  运行即用，浏览器访问当前目录，局域网内手机/电脑均可下载
</p>

<p align="center">
  <a href="https://github.com/fmpty/Sharedir/releases"><img src="https://img.shields.io/github/v/release/fmpty/Sharedir?label=Release&color=blue" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-green.svg" alt="License"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white" alt="Go"></a>
</p>

---

## 目录

- [预览](#预览)
- [它能做什么](#它能做什么)
- [快速开始](#快速开始)
- [端口配置](#端口配置)
- [使用流程](#使用流程)
- [开发 & 编译](#开发--编译)
- [RemoteDev 快捷键](#remotedev-快捷键)
- [安全说明](#安全说明)
- [许可证](#许可证)

---

## 预览

### Web 界面 — 浏览 & 搜索

启动后在浏览器打开终端里显示的地址，即可看到共享目录：

<p align="center">
  <img src="images/web-home.png" alt="Web 首页：目录浏览与搜索栏" width="800">
  <br><em>▲ 顶部搜索栏 + 文件/文件夹列表（文件夹青色，文件紫色）</em>
</p>

### 终端 — 地址可直接复制

运行后打印所有局域网 IP 和完整 URL，复制到浏览器或发给同事即可访问：

<p align="center">
  <img src="images/terminal.png" alt="终端启动输出与访问日志" width="800">
  <br><em>▲ Monitor Port:8080 · 多网卡地址 · Gin 访问日志</em>
</p>

```
Monitor Port:8080
http://192.168.0.114:8080/
http://10.0.0.3:8080/
Share: E:\Prj\2026\C#\Shardir
```

---

## 它能做什么

| 功能 | 说明 |
|------|------|
| 📂 **目录浏览** | 网页列出文件夹和文件，点击进入子目录 |
| ⬇️ **文件下载** | 点击文件即可下载，支持 `#`、空格等特殊路径 |
| 🔍 **文件名搜索** | 顶部搜索栏，递归搜索共享目录，最多 200 条结果 |
| 🔒 **访问隔离** | 只能访问共享根目录以内，无法逃出上级目录 |
| 🌐 **局域网共享** | 绑定 `0.0.0.0`，同网段设备均可访问 |
| 🖥️ **跨平台** | Windows / Linux / macOS，单文件无依赖 |

---

## 快速开始

### 方式一：下载 Release（推荐）

前往 [Releases](https://github.com/fmpty/Sharedir/releases) 下载对应平台文件：

| 平台 | 文件 |
|------|------|
| Windows 64 位 | `Shardir[8080]-windows-amd64.exe` |
| Linux 64 位 | `Shardir[8080]-linux-amd64` |
| macOS Apple Silicon | `Shardir[8080]-darwin-arm64` |

```powershell
# Windows
.\Shardir[8080]-windows-amd64.exe

# 指定要共享的目录
.\Shardir[8080]-windows-amd64.exe D:\Downloads
```

```bash
# Linux / macOS
chmod +x Shardir[8080]-linux-amd64
./Shardir[8080]-linux-amd64 /path/to/share
```

### 方式二：源码编译

```bash
git clone https://github.com/fmpty/Sharedir.git
cd Sharedir
go build -o "Shardir[8080]" .
./Shardir[8080]
```

Windows:

```powershell
go build -o "Shardir[8080].exe" .
.\Shardir[8080].exe
```

---

## 端口配置

端口优先级（从高到低）：

1. **可执行文件名 `[端口]`** — `Shardir[8080].exe` → 8080
2. **环境变量 `SHARDIR_PORT`** — 开发调试用
3. **默认 8080**

> Linux 上 80 端口需要 root，请使用 8080 或更高端口。

```powershell
$env:SHARDIR_PORT=9090
go run .
```

---

## 使用流程

```mermaid
flowchart LR
    A[运行 Shardir] --> B[终端显示访问地址]
    B --> C[浏览器打开 URL]
    C --> D{需要什么?}
    D -->|浏览| E[点击文件夹进入]
    D -->|下载| F[点击文件下载]
    D -->|搜索| G[顶部搜索栏输入关键词]
    E --> C
    F --> H[浏览器保存文件]
    G --> C
```

```
┌─────────────┐     局域网      ┌─────────────┐
│  你的电脑    │ ◄────────────► │  手机/平板   │
│ Shardir:8080│   HTTP 访问     │  浏览器下载  │
└─────────────┘                 └─────────────┘
```

---

## 开发 & 编译

```powershell
.vscode\build.bat build    # 编译 Shardir[8080].exe
.vscode\build.bat run      # 编译并运行
.vscode\build.bat all      # 全平台编译 → dist/
```

```powershell
.vscode\build.ps1 -Port 8080          # Windows 跨平台
.vscode/build.sh 8080                 # Linux / macOS 跨平台
```

发布 Release：

```powershell
gh auth login
powershell -ExecutionPolicy Bypass -File .vscode\publish.ps1
```

---

## RemoteDev 快捷键

| 按键 | 功能 | 脚本 |
|:----:|------|------|
| **F5** | 远程运行 | `.vscode/F5_shell.sh` |
| **F6** | 本地运行 | `.vscode/F6_cmd.cmd` |
| **F7** | 编译所有平台 | `.vscode/F7_cmd.cmd` |

配置示例：`.vscode/remotedev-hosts.example.json`

---

## 安全说明

- 仅在**可信局域网**内使用，无用户认证
- 共享根目录以外返回 **403**
- 不要在公网暴露

---

## 许可证

[MIT License](LICENSE)
