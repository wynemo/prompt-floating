@echo off
rem -H=windowsgui 让程序以 GUI 方式链接，双击运行时不弹出控制台窗口
cd /d %~dp0prompt-floating
go build -ldflags "-H=windowsgui" -o ..\prompt-floating.exe .
if %errorlevel%==0 (
  echo BUILD OK: C:\Users\dbzhang\Documents\work\simple-prompts\prompt-floating.exe
) else (
  echo BUILD FAILED
)
