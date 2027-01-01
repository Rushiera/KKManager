//go:build windows

package main

import "syscall"

// debuggerPresent 检测是否有调试器附着（Windows API IsDebuggerPresent）。
// 用途仅限发布版的安全降级：检测到即打印声明并停止，不投放文件、不执行任何副作用。
// 静态分析（strings / 反编译器）不在本函数的检测范围——那部分由 A 的劝离字符串承担。
func debuggerPresent() bool {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	proc := kernel32.NewProc("IsDebuggerPresent")
	r, _, _ := proc.Call()
	return r != 0
}
