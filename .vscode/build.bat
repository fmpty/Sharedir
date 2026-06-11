@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion
cd /d "%~dp0.."

set PORT=8080
set OUT=Shardir[%PORT%].exe

if "%~1"=="" goto :usage
if /i "%~1"=="help" goto :usage
if /i "%~1"=="-h" goto :usage
if /i "%~1"=="--help" goto :usage

if /i "%~1"=="build" goto :build
if /i "%~1"=="run" goto :run
if /i "%~1"=="all" goto :all

echo 无效的参数: %~1
goto :usage

:build
echo 正在编译 %OUT% ...
go build -o "%OUT%" .
if errorlevel 1 (
    echo 编译失败!
    exit /b 1
)
echo 编译成功: %CD%\%OUT%
exit /b 0

:run
echo 正在编译并运行 %OUT% ...
go build -o "%OUT%" .
if errorlevel 1 exit /b 1
"%OUT%"
exit /b %errorlevel%

:all
echo 正在跨平台编译...
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0build.ps1" -Port %PORT%
exit /b %errorlevel%

:usage
echo.
echo 用法: %~nx0 ^<命令^>
echo.
echo   build     编译当前平台，输出 %OUT%
echo   run       本地开发运行 ^(go run .^)
echo   all       编译所有平台到 dist\
echo   help      显示本说明
echo.
if not "%~1"=="" if /i not "%~1"=="help" if /i not "%~1"=="-h" if /i not "%~1"=="--help" exit /b 1
