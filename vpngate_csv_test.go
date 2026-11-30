package main

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

// VPN Gate 的清单里偶尔混进带裸引号的字段(某个描述里手滑打了个 ")。
// 之前用默认的严格解析,碰上这种行整份清单直接报废,一台机器一个出口都开不出来。
func TestParseNodeCSVToleratesBareQuote(t *testing.T) {
	cfg := base64.StdEncoding.EncodeToString([]byte("client\nremote 1.2.3.4 443\n"))
	body := "*vpn_servers\n" +
		"#HostName,IP,Score,Ping,Speed,CountryLong,CountryShort,NumVpnSessions,Uptime,TotalUsers,TotalTraffic,LogType,Operator,Message,OpenVPN_ConfigData_Base64\n" +
		// 这一行有个裸引号
		fmt.Sprintf("bad-node,1.2.3.4,100,20,10000000,Japan,JP,3,1,1,1,2,op,he said \"hi\",%s\n", cfg) +
		fmt.Sprintf("good-node,5.6.7.8,100,20,10000000,Korea,KR,3,1,1,1,2,op,,%s\n", cfg) +
		"*\n"

	nodes, err := parseNodeCSV(body)
	if err != nil {
		t.Fatalf("一行坏数据不该让整份清单失败: %v", err)
	}
	if len(nodes) == 0 {
		t.Fatal("至少要解析出节点")
	}
	// 好行必须还在
	found := false
	for _, n := range nodes {
		if n.HostName == "good-node" {
			found = true
		}
	}
	if !found {
		var names []string
		for _, n := range nodes {
			names = append(names, n.HostName)
		}
		t.Fatalf("好行不该被丢掉,解析出的是 %s", strings.Join(names, ","))
	}
}

// 表头本身要能认出来,字段少一行也不能崩。
func TestParseNodeCSVKeepsGoingOnShortRows(t *testing.T) {
	cfg := base64.StdEncoding.EncodeToString([]byte("client\nremote 1.2.3.4 443\n"))
	body := "*vpn_servers\n" +
		"#HostName,IP,Score,Ping,Speed,CountryLong,CountryShort,NumVpnSessions,Uptime,TotalUsers,TotalTraffic,LogType,Operator,Message,OpenVPN_ConfigData_Base64\n" +
		"short-node,1.2.3.4\n" +
		fmt.Sprintf("good-node,5.6.7.8,100,20,10000000,Korea,KR,3,1,1,1,2,op,,%s\n", cfg) +
		"*\n"

	nodes, err := parseNodeCSV(body)
	if err != nil {
		t.Fatalf("缺字段的行不该让整份清单失败: %v", err)
	}
	if len(nodes) == 0 {
		t.Fatal("至少要解析出节点")
	}
}
