package main

import (
	"fmt"
	"math/rand"
	"net"
)

// 随机端口的取值范围，落在 IANA 动态端口区间内，避开常见服务。
const (
	randPortMin = 20000
	randPortMax = 60000
)

// freeRandomPort 随机挑一个当前空闲的 TCP 端口。
//
// taken 里的端口会被跳过，用于避开本进程已经分配但还没真正监听的端口。
// 实际可用性以能否 bind 为准，这样不会和系统上其他进程抢。
func freeRandomPort(taken map[int]bool) (int, error) {
	for i := 0; i < 200; i++ {
		port := randPortMin + rand.Intn(randPortMax-randPortMin)
		if taken[port] {
			continue
		}
		if portAvailable(port) {
			return port, nil
		}
	}
	return 0, fmt.Errorf("找不到可用端口（已尝试 200 次）")
}

// allocPortFrom 从 base 开始顺序找一个空闲端口，base 为 0 时走随机分配。
//
// 用于“新建出口”让用户指定起始端口：比如在 switched.cloud 这类
// 只有少量转发端口能从外网连上的机器上，随机出来的 20000-60000
// 基本都不在转发列表里，复制出来的节点链接客户端根本连不上。
// 指定了起始端口后，批量新建就从这个端口开始顺序分配（26692、26693……），
// 碰到已被占用的端口会自动往后顺延；不填就还是以前的随机行为。
func allocPortFrom(base int, used map[int]bool) (int, error) {
	if base <= 0 {
		return freeRandomPort(used)
	}
	if err := validatePort(base); err != nil {
		return 0, err
	}
	for p := base; p <= 65535; p++ {
		if used[p] {
			continue
		}
		if portAvailable(p) {
			return p, nil
		}
	}
	return 0, fmt.Errorf("从端口 %d 开始没有可用端口", base)
}

// portAvailable 通过尝试监听来判断端口是否真的空闲。
func portAvailable(port int) bool {
	ln, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", port))
	if err != nil {
		return false
	}
	ln.Close()
	return true
}
