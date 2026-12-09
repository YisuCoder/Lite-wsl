package main

import "testing"

func TestShouldHideOnClose(t *testing.T) {
	tests := []struct {
		name                        string
		closeToTray, tray, quitting bool
		want                        bool
	}{
		{"普通关窗隐藏到托盘", true, true, false, true},
		{"退出时必须放行窗口关闭", true, true, true, false},
		{"关闭到托盘未启用", false, true, false, false},
		{"托盘不可用", true, false, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shouldHideOnClose(tt.closeToTray, tt.tray, tt.quitting); got != tt.want {
				t.Fatalf("shouldHideOnClose(%v, %v, %v) = %v, want %v", tt.closeToTray, tt.tray, tt.quitting, got, tt.want)
			}
		})
	}
}
