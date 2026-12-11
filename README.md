# 桌面时间戳

Windows 桌面悬浮时钟，使用 Go 标准库和 Win32 API。

- 第一行显示 Windows 本地日期、时间、三位毫秒和中文星期，第二行只显示 Unix 毫秒时间戳。
- 窗口默认在屏幕右上角并保持置顶。按住窗口内部可移动，拖动边缘或右下角可调整宽度和高度。
- 右键单击窗口，选择「背景透明度」或「字体大小」。透明度只影响背景，两行文字的实心部分保持不透明。两行字号按比例变化，窗口会按需增大以容纳文字。
- 点右上角 × 关闭。调整在当前运行期间生效。

## 从源码构建

在 Windows 10/11 上安装 [Go](https://go.dev/dl/) 后解压源码包，在当前目录打开 PowerShell 并运行：

```powershell
.\build.cmd
```

双击生成的 `DesktopTimestamp.exe` 即可打开悬浮窗。可执行文件可独立运行。

## belike
<img width="271" height="74" alt="image" src="https://github.com/user-attachments/assets/e8b7e602-0b27-4f75-982c-dba3c54fc6a1" />
