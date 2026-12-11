package main

import (
	"fmt"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

var weekdays = [...]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}

type clockSurface struct {
	dc, bitmap, originalBitmap uintptr
	size                       point
	pixels                     []uint32
	dirty                      bool
	backgroundAlpha            uint32
	dateColors, stampColors    [256]uint32
}

func (surface *clockSurface) open() error {
	dc, _, err := createCompatibleDC.Call(0)
	if dc == 0 {
		return fmt.Errorf("CreateCompatibleDC: %w", err)
	}
	surface.dc = dc
	setBkMode.Call(dc, transparent)
	setTextColor.Call(dc, 0xFFFFFF)
	return nil
}

func (surface *clockSurface) close() {
	if surface.bitmap != 0 {
		selectObject.Call(surface.dc, surface.originalBitmap)
		deleteObject.Call(surface.bitmap)
	}
	deleteDC.Call(surface.dc)
}

func (surface *clockSurface) resize(size point) error {
	if size == surface.size {
		return nil
	}
	info := bitmapInfo{headerSize: 40, width: size.x, height: -size.y, planes: 1, bitCount: 32}
	var bits unsafe.Pointer
	bitmap, _, err := createDIBSection.Call(surface.dc,
		uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bitmap == 0 {
		return fmt.Errorf("CreateDIBSection: %w", err)
	}
	previous, _, err := selectObject.Call(surface.dc, bitmap)
	if previous == 0 || previous == ^uintptr(0) {
		deleteObject.Call(bitmap)
		return fmt.Errorf("SelectObject: %w", err)
	}
	if surface.bitmap == 0 {
		surface.originalBitmap = previous
	} else {
		deleteObject.Call(surface.bitmap)
	}
	surface.bitmap = bitmap
	surface.size = size
	surface.pixels = unsafe.Slice((*uint32)(bits), int(size.x)*int(size.y))
	surface.dirty = true
	return nil
}

func (clock *clockWindow) render(window uintptr) error {
	size := clientSize(window)
	if clock.rendering || size.x < clock.scale(64) || size.y < clock.scale(50) {
		return nil
	}
	clock.rendering = true
	defer func() { clock.rendering = false }()

	surface := &clock.surface
	if err := surface.resize(size); err != nil {
		return err
	}
	// One alpha level keeps the window draggable at 100% background transparency.
	alpha := uint32(maxInt32(1, ((100-clock.transparency)*255+50)/100))
	if surface.dirty || surface.backgroundAlpha != alpha {
		surface.resetColors(alpha, clock.scale(3))
	}

	dateHeight, stampHeight := clock.rowHeights()
	top := maxInt32(clock.scale(7), (size.y-dateHeight-stampHeight)/2)
	left := clock.scale(16)
	dateArea := rect{
		left, top,
		minInt32(size.x-clock.scale(44), left+clock.dateWidth+clock.scale(4)),
		minInt32(size.y, top+dateHeight),
	}
	stampArea := rect{
		left, dateArea.bottom,
		minInt32(size.x-clock.scale(12), left+clock.stampWidth+clock.scale(4)),
		minInt32(size.y, dateArea.bottom+stampHeight),
	}

	now := time.Now()
	date := now.Format("2006-01-02 15:04:05.000") + " " + weekdays[now.Weekday()]
	stamp := strconv.FormatInt(now.UnixMilli(), 10)
	surface.drawTextMask(date, dateArea, clock.dateFont)
	surface.drawTextMask(stamp, stampArea, clock.stampFont)
	gdiFlush.Call()
	surface.colorText(dateArea, &surface.dateColors)
	surface.colorText(stampArea, &surface.stampColors)
	clock.drawControls(size)

	source := point{}
	blend := blendFunction{constantAlpha: 255, alphaFormat: acSrcAlpha}
	ok, _, err := updateLayeredWindow.Call(window, 0, 0, uintptr(unsafe.Pointer(&size)),
		surface.dc, uintptr(unsafe.Pointer(&source)), 0, uintptr(unsafe.Pointer(&blend)), ulwAlpha)
	if ok == 0 {
		return fmt.Errorf("UpdateLayeredWindow: %w", err)
	}
	return nil
}

func (surface *clockSurface) resetColors(alpha uint32, accentHeight int32) {
	surface.backgroundAlpha = alpha
	surface.dirty = false
	for coverage := uint32(0); coverage < 256; coverage++ {
		surface.dateColors[coverage] = blendText(235, 242, 248, alpha, coverage)
		surface.stampColors[coverage] = blendText(107, 234, 205, alpha, coverage)
	}
	for i := range surface.pixels {
		surface.pixels[i] = surface.dateColors[0]
	}
	surface.fill(rect{0, 0, surface.size.x, accentHeight}, premultiply(107, 234, 205, alpha))
}

func (surface *clockSurface) drawTextMask(value string, area rect, font uintptr) {
	if area.left >= area.right || area.top >= area.bottom {
		return
	}
	patBlt.Call(surface.dc, uintptr(area.left), uintptr(area.top),
		uintptr(area.right-area.left), uintptr(area.bottom-area.top), blackness)
	previous, _, _ := selectObject.Call(surface.dc, font)
	drawText.Call(surface.dc, uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(value))), ^uintptr(0),
		uintptr(unsafe.Pointer(&area)), dtSingleLine|dtVCenter|dtNoPrefix)
	selectObject.Call(surface.dc, previous)
}

func (surface *clockSurface) colorText(area rect, colors *[256]uint32) {
	width := surface.size.x
	for y := area.top; y < area.bottom; y++ {
		for i := y*width + area.left; i < y*width+area.right; i++ {
			// GDI drew grayscale ink. Its intensity is the glyph's coverage.
			surface.pixels[i] = colors[uint8(surface.pixels[i])]
		}
	}
}

func (clock *clockWindow) drawControls(size point) {
	surface := &clock.surface
	button := clock.closeButton(size)
	color := surface.dateColors[0]
	if clock.closePressed {
		color = premultiply(39, 54, 70, 210)
	}
	surface.fill(button, color)

	centerX := (button.left + button.right) / 2
	centerY := (button.top + button.bottom) / 2
	radius := clock.scale(4)
	thickness := clock.scale(1)
	ink := premultiply(179, 197, 213, 255)
	for offset := -radius; offset <= radius; offset++ {
		y := centerY + offset
		for _, x := range [...]int32{centerX + offset, centerX - offset} {
			surface.fill(rect{x, y, x + thickness, y + thickness}, ink)
		}
	}
	for _, length := range [...]int32{5, 9} {
		for offset := int32(0); offset < length; offset++ {
			x := size.x - clock.scale(3+offset)
			y := size.y - clock.scale(3+length-1-offset)
			surface.fill(rect{x, y, x + thickness, y + thickness}, ink)
		}
	}
}

func (surface *clockSurface) fill(area rect, color uint32) {
	width := surface.size.x
	for y := area.top; y < area.bottom; y++ {
		for i := y*width + area.left; i < y*width+area.right; i++ {
			surface.pixels[i] = color
		}
	}
}

func blendText(r, g, b, backgroundAlpha, coverage uint32) uint32 {
	// Compose opaque text over translucent background using premultiplied BGRA.
	backgroundWeight := backgroundAlpha * (255 - coverage)
	alpha := coverage + (backgroundWeight+127)/255
	red := (r*coverage*255 + 18*backgroundWeight + 32512) / 65025
	green := (g*coverage*255 + 26*backgroundWeight + 32512) / 65025
	blue := (b*coverage*255 + 39*backgroundWeight + 32512) / 65025
	return alpha<<24 | red<<16 | green<<8 | blue
}

func premultiply(r, g, b, alpha uint32) uint32 {
	return alpha<<24 | ((r*alpha+127)/255)<<16 | ((g*alpha+127)/255)<<8 | (b*alpha+127)/255
}
