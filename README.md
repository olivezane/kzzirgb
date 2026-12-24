# KZZI RGB

用 Go 和 [MyGo](https://mygo.run/) native UI 重写的 KZZI RGB 键盘驱动。

## 功能

- 自动识别、连接键盘，多配置方案（导入、导出、复制、恢复默认）
- 灯光效果：亮度、速度、方向、颜色/混彩
- 自定义灯光：逐键涂色，按区域快速选择
- 实时灯效、音乐律动（系统声音采集，频谱显示）
- 按键设置：默认层、FN1/FN2、Tap 层；组合键、多媒体、鼠标、宏、快捷方式、灯光、系统功能、网址
- 宏录制与编辑（按键、鼠标、延时）
- 键盘设置：防抖、休眠、Tap 层、旋钮、自动识别系统；固件更新检查、恢复出厂设置
- 托盘、开机启动、深色/浅色主题、中文/英文

## 构建

```powershell
go build -ldflags "-H windowsgui" -o build\kzzirgb.exe .
```

或用 `mygo build` 打包（配置见 `mygo.json`）。

GitHub Actions（`.github/workflows/build.yml`）在推送到 main 和提交 PR 时检查、测试，并交叉编译 Windows / macOS / Linux 的 amd64 与 arm64 版本，结果在运行页面的 Artifacts 里下载；推送 `v*` 标签时自动发布 Release。

## 平台

- Windows：已在 Kzzi-K75V2（PID 0253）上测试
- macOS / Linux：能编译，未实际运行。音乐律动在 macOS 需要 ffmpeg + BlackHole，在 Linux 需要 `parec` 或 `pw-record`
- Linux 上普通用户需要安装 udev 规则才能读写键盘，无需 `sudo`：

```bash
sudo cp resources/70-kzzirgb.rules /etc/udev/rules.d/
sudo udevadm control --reload-rules && sudo udevadm trigger --subsystem-match=hidraw
```

## 说明

- `assets/` 中的键盘图片、型号配置和文字来自官方驱动。
- 旧协议（RK 系列）键盘、Mac 层、带屏幕型号（PID 0160）的屏幕功能尚未测试或不支持。
