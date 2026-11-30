# fanout（fork: lovegongqi/fanout）

上游 https://github.com/byJoey/fanout 的 fork，线上跑在自建 VPS 上（部署细节见本机记忆，不写进这个公开仓库）。
上游版本 v1.3.1，本 fork 从 v1.4.0 开始有改动。

## 这个项目是干什么的

把 VPN Gate 的公共节点变成母机上的 SOCKS5 端口：一个端口一个出口 IP。
每个出口跑在独立 netns 里，netns 内跑 openvpn，母机上开 SOCKS5 监听。
面板（`/var/lib/fanout/`）同时管理挂在这些出口上的 VLESS/VMess/Trojan 入站。

## 本 fork 相对上游的改动

### v1.4.0 — SOCKS5 出口订阅

- 新端点 `/socks`，与节点链接订阅 `/sub` 共用同一串口令
  - 默认 base64；`&target=links` 明文；`&target=clash` 出 Clash/Mihomo YAML
  - 只含 `status == "up"` 的出口；每次请求现生成，出口增删自动跟上
- `GET /api/sub` 多返回 `socks_path` / `socks_url` / `socks_count`
- 订阅弹窗多一条「SOCKS5 出口订阅」地址和复制按钮
- 新文件 `sub_socks.go` / `sub_socks_test.go`

### v1.4.1 — 修复访问路径重启后被换掉

上游 `LoadBasePath` 把「文件存在但内容为空」当成「还没配过」，重新随机了一个路径。
用户主动去掉路径前缀后，重启一次面板地址就变了，已分发出去的订阅地址跟着失效。

现在文件在就按它来的，空串保持为空；只有文件缺失才生成随机路径。

### v1.4.2 / v1.4.3 — 订阅带国家地区别名

`socks5://user:pass@host:port` 这个格式本身没有名字字段，客户端只显示地址和端口。
现在按 URI 片段的惯例把别名挂在 `#` 后面：`#🇺🇸 美国 · vpn584855640`。
空格转成 `%20`，`#` 和 `%` 也转义，国旗 emoji 和中文原样保留（客户端不解码也能显示）。

别名格式和面板上那一行完全一致：国旗 + 国家 + `·` + VPN Gate 节点名。
`target=clash` 的 YAML 里 `name:` 也是同一套名字。

### v1.4.4 — 出口数量上限做成面板里可改

上限原来只有命令行 `-max`（默认 20），撞上限时新建出口直接报「槽位已满」，
要调大还得改 systemd 再重启。现在存到 `settings.json` 的 `max_slots`，
设置面板里能直接改，改完立即生效不用重启。命令行显式给了 `-max` 仍以命令行为准并写回设置。
取值 1-200（槽位号要塞进 `10.99.<槽位>` 网段）。出口列表计数改成「已用 / 上限」。
顺带修了一处数据竞争（`pickEveryRegion` 解锁后才读 `m.maxSlots`）。

### v1.4.5 — 清理 veth 残留的 udev 文件，防 /run 被塞满

建隧道、换节点、重连都要建一对 veth 再删掉。veth 删了之后 udevd 不一定把
`/run/udev/data/n<接口号>` 清掉，跑久了能攒几十万个小文件，把 /run 的
空间和 inode 吃光，`ip netns add` 报 `No space left on device`，出口一条都建不起来。

做法(思路来自上游 PR #35,同一问题):
- 建 veth 时记下两端接口号(peer 移进 netns 之前读)
- teardown 删完 veth 之后把残留文件一起删,**先等 `udevadm settle` 再删**
- 启动时扫一遍清存量(`sweepUdevResidue`)

**这台机器 2026-11-30 实测撞上**:21 条出口跑了两周多,残留 30 多万个文件,
/run inode 用满,sshd 和面板全部无响应(TCP 能连但不回数据),只有 ping 通。
外部救不回来,只能从 Oracle Cloud 控制台重启。

### v1.4.6 — 节点清单里一行坏数据不该让整份清单报废

VPN Gate 的 CSV 里偶尔混进带裸引号的字段(某个描述里手滑打了个 ")。
Go 的 csv 默认严格模式碰上这种行直接报错,整份清单解析失败——
表现是「拉取失败(解析节点 CSV 失败: bare " in non-quoted-field)」,
节点列表空掉,一个出口都开不出来。

改成 `LazyQuotes`(裸引号当普通字符),并且逐行读:坏行跳过,好行照用。

### 自更新指向 fork

`updateRepo` 从 `const` 改成 `var`，CI 注入 `-X main.updateRepo=${GITHUB_REPOSITORY}`，
所以 `f update` 拉的是 fork 自己的 release，不会把本地改动换成上游的。
`install.sh` / `f.sh` 里的 `REPO` 默认值也改成了 `lovegongqi/fanout`。

## 已提交给上游的 PR

| PR | 内容 | 分支 |
|---|---|---|
| byJoey/fanout#31 | feat: SOCKS5 出口订阅 | `feat/socks5-subscription` |
| byJoey/fanout#32 | fix: 访问路径重启后被随机换掉 | `fix/basepath-empty-persist` |
| byJoey/fanout#33 | chore: 自更新仓库改成编译时可注入 | `chore/injectable-update-repo` |
| byJoey/fanout#34 | feat: 出口数量上限做成面板里可改 | `feat/max-slots-in-settings` |

提上游的分支**必须从 `origin/main`（上游）拉**，不能带本 fork 的东西：
- `install.sh` / `f.sh` 的 `REPO` 默认值在 fork 里是 `lovegongqi/fanout`，上游 PR 里保持 `byJoey/fanout`
- `AGENTS.md` 是本 fork 的项目文档，不进上游 PR
- PR 里不能出现服务器地址、端口、订阅口令之类的私有信息

上游接受后，fork 的 main 跟上游合并，再把 `REPO` 默认值改回自己的。

## 构建与测试

本机没装 Go，用 Docker 编译测试：

```sh
docker run --rm --privileged -v "$PWD":/src -w /src golang:1.24-alpine \
  sh -c "go vet ./... && go test ./..."
```

`--privileged` 必须加：`netnsguard_test.go` 要 `setns` 权限，普通容器里会假失败。

交叉编译给 VPS 用：

```sh
docker run --rm -v "$PWD":/src -w /src golang:1.24-alpine sh -c \
  "CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath \
   -ldflags '-s -w -X main.version=dev -X main.updateRepo=lovegongqi/fanout' -o fanout ."
```

## 发版流程

1. 改代码 → `go test` 通过
2. commit 推到 `fork`（`lovegongqi/fanout`）
3. 打 tag：`git tag -a v1.4.2 -m "..." && git push fork v1.4.2`
4. GitHub Actions 的 `release.yml` 自动出包（amd64 + arm64 + checksums.txt）
5. VPS 上换二进制 → 重启

## 部署到 VPS

发布后把 release 里的二进制换到线上 `/usr/local/bin/fanout`，`f.sh` 一起换，
然后 `systemctl restart fanout`。

```sh
curl -fsSLO https://github.com/lovegongqi/fanout/releases/download/v1.4.2/fanout-linux-amd64.tar.gz
curl -fsSLO https://github.com/lovegongqi/fanout/releases/download/v1.4.2/checksums.txt
grep "fanout-linux-amd64.tar.gz" checksums.txt | sha256sum -c -   # 文件名要一致
tar xzf fanout-linux-amd64.tar.gz
systemctl stop fanout
install -m 755 fanout /usr/local/bin/fanout && install -m 755 f.sh /usr/local/bin/f
systemctl start fanout
```

数据目录 `/var/lib/fanout/`（state.json 存隧道、settings.json 存端口和订阅口令、basepath 存访问路径）。
重启会短暂中断隧道，之后自动从 state.json 恢复；VPN Gate 节点满员时会反复换节点重连。

## 运维要点

- 面板只认随机路径 + 口令，没有 HTTPS
- 访问口令在 `/var/lib/fanout/password`，订阅口令在 `settings.json` 的 `sub_token`
- `f` 是管理菜单（状态/日志/隧道列表/改端口口令路径/更新/卸载）
- `f update` 走 fork 的 release
- 备份：`tar czf /root/fanout-backup-$(date +%Y%m%d-%H%M%S).tgz -C /var/lib fanout`
