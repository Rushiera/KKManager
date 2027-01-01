//go:build !windows

package main

// debuggerPresent 非 Windows 平台无调试器检测——恒 false（本项目只发 Windows 单文件）。
func debuggerPresent() bool { return false }
