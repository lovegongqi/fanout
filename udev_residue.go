package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// udev 残留文件的清理。
//
// 背景：建隧道、换节点、重连都会建一对 veth 再删掉。veth 删了之后，
// udevd 并不一定会把 /run/udev/data 里对应的 n<接口号> 文件清掉。
// 一台机器跑上一个月，残留能攒到近 20 万个文件，/run 的空间和 inode
// 一起被吃光 —— 这时 ip netns add 会直接报 "No space left on device"，
// 隧道一条都建不起来。日志里只有"一轮候选均失败"，很难往 /run 上想。
//
// 所以这里做两件事：
//   - 拆 veth 的时候把对应的残留文件一起删掉（增量，靠 teardown 兜住）
//   - 启动的时候扫一遍，把存量的一次性清掉

// udevResidueDir 是 udev 存网卡信息的地方。
//
// 做成变量是为了测试能指到临时目录去。
var udevResidueDir = "/run/udev/data"

// netIfindexDir 是内核暴露网卡信息的地方。
const netIfindexDir = "/sys/class/net"

// vethIfindex 读网卡的接口号，读不到返回 0。
func vethIfindex(name string) int {
	if name == "" {
		return 0
	}
	blob, err := os.ReadFile(filepath.Join(netIfindexDir, name, "ifindex"))
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(blob)))
	if err != nil {
		return 0
	}
	return n
}

// cleanupUdevResidue 删掉指定接口号留下的 udev 残留文件。
//
// 顺序有讲究：先等 udevadm settle 让 udevd 把"设备已删除"这个事件处理完，
// 再删文件。反过来的话 udevd 处理事件时会把文件重新写出来，删了也白删。
func cleanupUdevResidue(ifindexes ...int) {
	have := false
	for _, idx := range ifindexes {
		if idx > 0 {
			have = true
			break
		}
	}
	if !have {
		return
	}
	if _, err := exec.LookPath("udevadm"); err == nil {
		runQuiet("udevadm", "settle", "--timeout=10")
	}
	for _, idx := range ifindexes {
		if idx <= 0 {
			continue
		}
		p := filepath.Join(udevResidueDir, fmt.Sprintf("n%d", idx))
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			log.Printf("清理 udev 残留失败 %s: %v", p, err)
		}
	}
}

// sweepUdevResidue 清掉 /run/udev/data 里已经没有对应网卡的残留文件，返回清掉的数量。
//
// 只认 n<数字> 这种名字：udev 那个目录里还有别的设备的缓存文件
// （c<主:次> 之类），那些不该动。
//
// 只在启动时跑一次：那时候 fanout 自己的 netns 还没建，没有"活着的"
// 接口号会被误删。
func sweepUdevResidue() int {
	entries, err := os.ReadDir(udevResidueDir)
	if err != nil {
		return 0
	}

	// 现存的网卡接口号
	live := map[int]bool{}
	ifLinks, err := os.ReadDir(netIfindexDir)
	if err == nil {
		for _, l := range ifLinks {
			blob, err := os.ReadFile(filepath.Join(netIfindexDir, l.Name(), "ifindex"))
			if err != nil {
				continue
			}
			if n, err := strconv.Atoi(strings.TrimSpace(string(blob))); err == nil {
				live[n] = true
			}
		}
	}

	removed := 0
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, "n") {
			continue
		}
		idx, err := strconv.Atoi(name[1:])
		if err != nil || idx <= 0 {
			continue
		}
		if live[idx] {
			continue
		}
		if err := os.Remove(filepath.Join(udevResidueDir, name)); err == nil {
			removed++
		}
	}
	return removed
}
