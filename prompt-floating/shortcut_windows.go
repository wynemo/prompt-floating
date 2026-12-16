//go:build windows

package main

import (
	"fmt"

	"github.com/egoist/mygo"
)

// registerGlobalShortcut 注册全局快捷键唤出面板
func registerGlobalShortcut() {
	err := mygo.GlobalShortcut.Register("Alt+Space", func() {
		if win != nil {
			win.Show()
			win.Focus()
		}
	})
	if err != nil {
		fmt.Println("全局快捷键注册失败:", err)
	}
}
