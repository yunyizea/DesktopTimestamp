package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

const (
	firstTransparencyCommand = 100
	firstFontCommand          = 200
)

var (
	transparencyOptions = [...]int32{0, 20, 40, 60, 80, 100}
	fontOptions         = [...]int32{14, 17, 21, 25, 30, 36, 42}
)

func (clock *clockWindow) showSettings(window uintptr, position point) {
	menu, _, _ := createPopupMenu.Call()
	if menu == 0 {
		return
	}
	defer destroyMenu.Call(menu)
	addSettingsMenu(menu, "背景透明度", transparencyOptions[:], clock.transparency,
		firstTransparencyCommand, "%d%%")
	addSettingsMenu(menu, "字体大小", fontOptions[:], clock.fontSize, firstFontCommand, "%d px")

	setForegroundWindow.Call(window)
	command, _, _ := trackPopupMenu.Call(menu, tpmRightButton|tpmNoNotify|tpmReturnCmd,
		uintptr(position.x), uintptr(position.y), window, 0)
	switch {
	case command >= firstTransparencyCommand && command < firstTransparencyCommand+uintptr(len(transparencyOptions)):
		clock.transparency = transparencyOptions[command-firstTransparencyCommand]
	case command >= firstFontCommand && command < firstFontCommand+uintptr(len(fontOptions)):
		size := fontOptions[command-firstFontCommand]
		if size == clock.fontSize {
			return
		}
		if err := clock.setFonts(size); err != nil {
			return
		}
		clock.fitWindow(window)
	default:
		return
	}
	clock.render(window)
}

func addSettingsMenu(parent uintptr, name string, values []int32, selected int32, first uintptr, format string) {
	menu, _, _ := createPopupMenu.Call()
	if menu == 0 {
		return
	}
	for i, value := range values {
		var flags uintptr
		if value == selected {
			flags = mfChecked
		}
		label := syscall.StringToUTF16Ptr(fmt.Sprintf(format, value))
		appendMenu.Call(menu, flags, first+uintptr(i), uintptr(unsafe.Pointer(label)))
	}
	label := syscall.StringToUTF16Ptr(name)
	if ok, _, _ := appendMenu.Call(parent, mfPopup, menu, uintptr(unsafe.Pointer(label))); ok == 0 {
		destroyMenu.Call(menu)
	}
}

func (clock *clockWindow) fitWindow(window uintptr) {
	var bounds rect
	if ok, _, _ := getWindowRect.Call(window, uintptr(unsafe.Pointer(&bounds))); ok == 0 {
		return
	}
	width, height := bounds.right-bounds.left, bounds.bottom-bounds.top
	newWidth, newHeight := maxInt32(width, clock.minWidth()), maxInt32(height, clock.minHeight())
	if newWidth == width && newHeight == height {
		return
	}

	x, y := bounds.left, bounds.top
	monitor, _, _ := monitorFromWindow.Call(window, monitorDefaultNear)
	info := monitorInfo{size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if ok, _, _ := getMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok != 0 {
		x = maxInt32(info.work.left, minInt32(x, info.work.right-newWidth))
		y = maxInt32(info.work.top, minInt32(y, info.work.bottom-newHeight))
	}
	setWindowPos.Call(window, 0, uintptr(x), uintptr(y), uintptr(newWidth), uintptr(newHeight),
		swpNoZOrder|swpNoActivate)
}

func (clock *clockWindow) setFonts(size int32) error {
	date := makeFont("Microsoft YaHei UI", clock.scale(size), 500)
	stamp := makeFont("Consolas", clock.scale(stampSize(size)), 700)
	if date == 0 || stamp == 0 {
		if date != 0 {
			deleteObject.Call(date)
		}
		if stamp != 0 {
			deleteObject.Call(stamp)
		}
		return fmt.Errorf("无法创建时钟字体")
	}

	clock.releaseFonts()
	clock.dateFont, clock.stampFont = date, stamp
	clock.fontSize = size
	clock.dateWidth = textWidth(clock.surface.dc, date, "8888-88-88 88:88:88.888 星期日")
	clock.stampWidth = textWidth(clock.surface.dc, stamp, "8888888888888")
	clock.surface.dirty = true
	return nil
}

func (clock *clockWindow) releaseFonts() {
	if clock.dateFont != 0 {
		deleteObject.Call(clock.dateFont)
	}
	if clock.stampFont != 0 {
		deleteObject.Call(clock.stampFont)
	}
}

func stampSize(dateSize int32) int32 {
	return (dateSize*33 + defaultFontSize/2) / defaultFontSize
}

func makeFont(face string, pixelHeight, weight int32) uintptr {
	name := syscall.StringToUTF16Ptr(face)
	font, _, _ := createFont.Call(uintptr(-pixelHeight), 0, 0, 0, uintptr(weight), 0, 0, 0,
		1, 0, 0, antialiased, 0, uintptr(unsafe.Pointer(name)))
	return font
}

func textWidth(dc, font uintptr, sample string) int32 {
	previous, _, _ := selectObject.Call(dc, font)
	defer selectObject.Call(dc, previous)
	text := syscall.StringToUTF16(sample)
	var size point
	getTextExtent.Call(dc, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)-1),
		uintptr(unsafe.Pointer(&size)))
	return size.x
}
