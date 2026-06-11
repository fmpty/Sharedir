# Shardir

轻量级本地文件共享工具。运行后通过浏览器访问当前目录（或指定目录）下的文件，支持局域网内其他设备下载。

## 功能

- 启动即用，默认共享当前工作目录
- 端口写在可执行文件名中，例如 `Shardir[8080].exe` 监听 8080
- 启动时打印可直接复制的访问地址（含 IP 和端口）
- 目录浏览与文件下载
- 文件名搜索（仅限共享目录内）
- 禁止访问共享根目录以外的路径
- 支持 URL 编码，路径含 `#`、空格等特殊字符也可正常下载

## 快速开始

```bash
# 编译
go build -o "Shardir[8080]" .

# 运行（共享当前目录）
./Shardir[8080]

# 指定共享目录
./Shardir[8080] /path/to/share
```

Windows:

```powershell
go build -o "Shardir[8080].exe" .
.\Shardir[8080].exe
```

## 跨平台编译

```powershell
# Windows - 编译所有平台
.vscode\build.bat all

# 或直接调用
.vscode\build.ps1 -Port 8080
```

```bash
# Linux / macOS
.vscode/build.sh 8080
```

## RemoteDev 快捷键

| 按键 | 功能 | 脚本 |
|------|------|------|
| F5 | 远程运行 | `.vscode/F5_shell.sh` |
| F6 | 本地运行 | `.vscode/F6_cmd.cmd` |
| F7 | 编译所有平台 | `.vscode/F7_cmd.cmd` |

本地脚本也可手动调用：

```powershell
.vscode\build.bat build   # 仅编译当前平台
.vscode\build.bat run     # 本地 go run
.vscode\build.bat all     # 跨平台编译
```

产物输出到 `dist/` 目录。

## 许可证

MIT License
