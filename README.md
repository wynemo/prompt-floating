# prompt-floating

一个 Windows 悬浮窗小工具：把常用 prompt 存成按钮，点一下直接填进（或发到）你正在用的 agent 窗口。

基于 [egoist/mygo](https://github.com/egoist/mygo) 开发。

## 功能

- 内置两条 prompt：「那你做啊」「提交所需代码 push」
- Prompt 的新增、编辑、删除、复制
- 每条 prompt 支持名称、完整内容和可选图标
- 点击按钮向目标窗口发送完整 prompt
- 两种发送模式：「仅填入输入框」和「直接发送」
- 全局快捷键 `Alt+Space` 唤出面板
- 窗口始终置顶
- 配置自动保存到 JSON

## 发送目标

没有窗口关键字配置。程序在后台持续记录**最近一个不是自己的前台窗口**，点击按钮时发到那个窗口——也就是你切到悬浮窗之前正在用的 agent。

实现上必须这样做：一旦点了悬浮窗，前台窗口就变成悬浮窗自己，那时再查 `GetForegroundWindow` 只会拿到自己。所以目标在失去焦点前就已经记下了。

发送步骤：写剪贴板 → 激活目标窗口 → `Ctrl+V`（直接发送模式再加一次回车）。

## 构建

需要 Go。

```bat
build.bat
```

产出 `prompt-floating.exe`。构建时带 `-H=windowsgui`，所以双击运行不会弹出控制台窗口。

## GitHub Actions

推送到 `main`、提交 PR 或手动运行 CI 时，工作流会检查格式、依赖和工作流语法，在 Windows 上运行静态检查和竞态测试，并构建 x64（amd64）和 ARM64 两个 EXE。可在运行页面下载 `windows` 构件，保留 14 天。

手动运行 Release 只生成构件。推送 `v1.0.0` 这样的标签会在 CI 通过后发布 GitHub Release，附带两个 EXE 和 `SHA256SUMS`。`v1.0.0-beta.1` 这样的标签会发布为预发布版本。

## 配置

配置文件位于 `%APPDATA%\prompt-floating\config.json`，结构：

```json
{
  "settings": { "mode": "fill" },
  "prompts": [
    { "id": "p1", "name": "那你做啊", "icon": "💢", "content": "那你做啊" }
  ]
}
```

`mode` 为 `fill`（仅填入）或 `send`（直接发送）。

## 已知限制

- 仅支持 Windows（依赖 Win32 API 枚举/激活窗口、模拟按键）
- 发送依赖剪贴板，会覆盖剪贴板里原有的内容
- 拖拽排序、导入导出尚未实现
