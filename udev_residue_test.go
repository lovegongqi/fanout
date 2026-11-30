package main

import (
	"os"
	"path/filepath"
	"testing"
)

// udev 残留文件必须被清掉：不清的话 /run 会被塞满，
// 之后 ip netns add 报 "No space left on device"，出口再也建不起来。
func TestSweepUdevResidueRemovesDeadInterfaces(t *testing.T) {
	dir := t.TempDir()
	// 造几个残留文件：n1 / n2 是"活着的"网卡，n99 / n12345 是没了的
	for _, name := range []string{"n1", "n2", "n99", "n12345", "c8:0", "+scsi+sd0"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}

	// 把目录换成临时的，扫一遍
	old := udevResidueDir
	udevResidueDir = dir
	defer func() { udevResidueDir = old }()

	// 本机 /sys/class/net 里的接口号当作"活着的"
	live := map[int]bool{}
	entries, err := os.ReadDir(netIfindexDir)
	if err != nil {
		t.Skipf("读不到网卡列表: %v", err)
	}
	for _, l := range entries {
		blob, err := os.ReadFile(filepath.Join(netIfindexDir, l.Name(), "ifindex"))
		if err != nil {
			continue
		}
		n := 0
		for _, c := range string(blob) {
			if c >= '0' && c <= '9' {
				n = n*10 + int(c-'0')
			} else {
				break
			}
		}
		if n > 0 {
			live[n] = true
		}
	}

	removed := sweepUdevResidue()
	if removed < 2 {
		t.Fatalf("至少该清掉 n99 和 n12345，实际清了 %d 个", removed)
	}

	// 没网卡对应的残留应该没了
	for _, name := range []string{"n99", "n12345"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Fatalf("%s 应该被清掉", name)
		}
	}
	// 不是网卡残留的文件不能动
	for _, name := range []string{"c8:0", "+scsi+sd0"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("%s 不该被动: %v", name, err)
		}
	}
}
