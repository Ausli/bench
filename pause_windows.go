//go:build windows

package main

import (
	"bufio"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func pauseIfNeeded() {
	// 标准输入被重定向（如管道、Git Bash/mintty 或脚本）时直接退出
	fi, err := os.Stdin.Stat()
	if err != nil || (fi.Mode()&os.ModeCharDevice) == 0 {
		return
	}

	// 检查当前控制台挂载的进程数：仅当独占窗口（双击/Win+R 启动）时才暂停
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	var pids [2]uint32
	n, _, _ := kernel32.NewProc("GetConsoleProcessList").Call(
		uintptr(unsafe.Pointer(&pids[0])),
		uintptr(len(pids)),
	)
	if n == 1 {
		// 清空测试期间误触残留的键盘缓冲，防止刚结束就直接闪退
		_, _, _ = kernel32.NewProc("FlushConsoleInputBuffer").Call(os.Stdin.Fd())
		fmt.Print("按回车键退出...")
		_, _ = bufio.NewReader(os.Stdin).ReadBytes('\n')
	}
}
