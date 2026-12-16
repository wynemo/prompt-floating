//go:build windows

package main

import (
	"errors"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/egoist/mygo"
)

var (
	user32          = syscall.NewLazyDLL("user32.dll")
	procIsIconic    = user32.NewProc("IsIconic")
	procSetFg       = user32.NewProc("SetForegroundWindow")
	procForeground  = user32.NewProc("GetForegroundWindow")
	procShowWindow  = user32.NewProc("ShowWindow")
	procSendInput   = user32.NewProc("SendInput")
	procKeyState    = user32.NewProc("GetAsyncKeyState")
	procGetAncestor = user32.NewProc("GetAncestor")
)

// gaRoot 让 GetAncestor 取顶层窗口
const gaRoot = 2

const (
	vkControl    = 0x11
	vkV          = 0x56
	vkAlt        = 0x12
	vkShift      = 0x10
	vkInsert     = 0x2D
	extendedFlag = 1
	swRestore    = 9

	inputKeyboard = 1
	keyupFlag     = 0x0002
)

// topLevel 返回 hwnd 所属的顶层窗口，自身不是顶层窗口时向上找
func topLevel(hwnd uintptr) uintptr {
	if hwnd == 0 {
		return 0
	}
	if r, _, _ := procGetAncestor.Call(hwnd, gaRoot); r != 0 {
		return r
	}
	return hwnd
}

// lastForeground 是最近一个不是本程序的窗口，在它还是前台时记下。
//
// 点击本程序的窗口会把它变成前台，此时再去查 GetForegroundWindow 只会
// 拿到自己，所以真正的目标必须在失去焦点前就记住。
var lastForeground atomic.Uintptr

// watchForeground 跟踪前台窗口的变化，把不是本程序的那些记进
// lastForeground。应当先于任何点击调用：本程序有焦点时它什么也不做。
func watchForeground(self uintptr) {
	self = topLevel(self)
	go func() {
		for {
			if fg, _, _ := procForeground.Call(); fg != 0 {
				if top := topLevel(fg); top != 0 && top != self {
					lastForeground.Store(top)
				}
			}
			time.Sleep(120 * time.Millisecond)
		}
	}()
}

// findAgentWindow 返回发送目标：最近一次不是本程序的前台窗口。
//
// self 是本程序自己的窗口，避免把提示词发回自己。
func findAgentWindow(self uintptr) (uintptr, error) {
	self = topLevel(self)
	if fg := lastForeground.Load(); fg != 0 && topLevel(fg) != self {
		return fg, nil
	}
	return 0, errors.New("还没有可用的目标窗口：先切到要发送过去的窗口再回来")
}

func pasteKeys(shortcut string) (string, []keyInput) {
	method := "Shift+Insert"
	mod, key, flags := uint16(vkShift), uint16(vkInsert), uint32(extendedFlag)
	if shortcut == "ctrl-v" {
		method = "Ctrl+V"
		mod, key, flags = vkControl, vkV, 0
	}
	return method, []keyInput{
		{typ: inputKeyboard, vk: mod},
		{typ: inputKeyboard, vk: key, flags: flags},
		{typ: inputKeyboard, vk: key, flags: flags | keyupFlag},
		{typ: inputKeyboard, vk: mod, flags: keyupFlag},
	}
}

// INPUT 的联合体按指针对齐，最大成员 MOUSEINPUT 比 KEYBDINPUT 多 8 字节。
type keyInput struct {
	typ         uint32
	_           [0]uintptr
	vk, scan    uint16
	flags, time uint32
	extra       uintptr
	_           [8]byte
}

func keys(evs ...keyInput) error {
	n, _, _ := procSendInput.Call(uintptr(len(evs)), uintptr(unsafe.Pointer(&evs[0])), unsafe.Sizeof(evs[0]))
	if n != uintptr(len(evs)) {
		return errors.New("系统未能完整发送按键，请检查目标窗口权限")
	}
	return nil
}

func enterKeys() []keyInput {
	const scanCodeFlag = 0x0008
	const mainEnter = 0x1C
	return []keyInput{
		{typ: inputKeyboard, scan: mainEnter, flags: scanCodeFlag},
		{typ: inputKeyboard, scan: mainEnter, flags: scanCodeFlag | keyupFlag},
	}
}

func modifierDown() bool {
	for _, vk := range [...]uintptr{vkShift, vkControl, vkAlt} {
		state, _, _ := procKeyState.Call(vk)
		if state&0x8000 != 0 {
			return true
		}
	}
	return false
}

// sendToAgent 把内容投递到目标窗口
func sendToAgent(content string, st Settings, self uintptr) (string, error) {
	hwnd, err := findAgentWindow(self)
	if err != nil {
		return "", err
	}

	// 目标最小化时先还原
	if r, _, _ := procIsIconic.Call(hwnd); r != 0 {
		procShowWindow.Call(hwnd, swRestore)
		time.Sleep(150 * time.Millisecond)
	}

	// 写入剪贴板 → 激活目标窗口 → 粘贴
	mygo.Clipboard.WriteText(content)
	if fg, _, _ := procForeground.Call(); topLevel(fg) != hwnd {
		procSetFg.Call(hwnd)
		time.Sleep(150 * time.Millisecond)
	}
	method, events := pasteKeys(st.Paste)
	if fg, _, _ := procForeground.Call(); topLevel(fg) != hwnd {
		return "", errors.New("目标窗口未获得焦点")
	}
	if err := keys(events...); err != nil {
		return "", err
	}
	if st.Mode == "send" {
		// 给终端留出处理粘贴的时间，避免回车被当成粘贴内容中的换行。
		time.Sleep(time.Duration(st.EnterDelayMs) * time.Millisecond)
		if modifierDown() {
			return "", errors.New("修饰键仍按下，已粘贴但未发送回车")
		}
		if fg, _, _ := procForeground.Call(); topLevel(fg) != hwnd {
			return "", errors.New("目标窗口已切换，未发送回车")
		}
		return method, keys(enterKeys()...)
	}
	return method, nil
}
