# MSG2200C EPON Monitor

面向 Raisecom MSG2200C-UP-4E xPON ONU 的 GPON 移动定制版魔改 EPON 的轻量级 EPON 状态监测项目，及对应 Prometheus 采集配置和 Grafana 面板。

Go 单文件二进制，内嵌 React + Ant Design 前端；提供 JSON API、Prometheus
指标和 Grafana 面板。资源占用低，适合运行在内存有限的 ONU 上。

> 本项目与 Raisecom 官方无关，仅为个人设备魔改实践。不同型号、不同固件的
> `/proc` 布局和厂商命令可能不同，使用前请先在设备上做只读验证。本项目不对使用本项目导致的任何损失负责，请谨慎使用

## 项目实机截图

<details>
<summary>Grafana 面板（点击展开）</summary>

![Grafana](./readme_images/1.jpg)

</details>

<details>
<summary>HTTP WEBUI（hostname 已打码，点击展开）</summary>

![HTTP_WEB_PAGE](./readme_images/2.jpg)

</details>

## 特性

- **单文件部署**：前端 `index.html`、`assets`、`favicon.ico` 通过
  `//go:embed all:web/dist` 嵌入 Go 二进制，目标设备只需要一个文件；
- **低占用**：Linux ARMv5 静态编译，实测二进制约 7.9MB，RSS 约 6MB；
- **无外部依赖**：直接读取 procfs，并调用设备自带的 `oamcfgCmd`；
- **自动刷新**：前端每 5 秒拉取 `/api/status`，后端对采集结果做 2 秒缓存；
- **Prometheus**：`/metrics` 暴露 PON 链路、光功率、温度、电压、偏置电流、
  包计数等指标；
- **Grafana**：附带 14 个面板的 dashboard，包含光功率/温度/电压/偏置趋势；
- **深色/浅色**：跟随系统主题，也可以手动切换并记忆；
- **可无人值守**：进程忽略 `SIGHUP`，适合由设备启动脚本拉起。

## 架构

```text
┌────────────┐    HTTP :9200     ┌──────────────────────┐
│  Browser   │ ────────────────> │  pon_monitor (Go)    │
└────────────┘                   │  /api/status         │
                                 │  /metrics            │
┌────────────┐                   │  / (embedded React)  │
│ Prometheus │ <──────────────── │                      │
└─────┬──────┘                   └──────────┬───────────┘
      │                                     │
      v                                     v
┌────────────┐                   ┌──────────────────────┐
│  Grafana   │                   │ procfs + oamcfgCmd   │
└────────────┘                   └──────────────────────┘
```

## 兼容性

| 项目 | 说明 |
| --- | --- |
| 设备 | Raisecom MSG2200C-UP-4E（P370_430），EPON 模式 |
| 系统 | 嵌入式 Linux，ARMv5 兼容 |
| Go | 1.22+ |
| Node.js | 18+（Vite 5） |
| 已验证 | 2026-12，EPON 线路，PON 监控 `:9200` |

程序依赖以下设备文件/命令：

```text
/proc/xpon/ponInfo
/proc/pon_phy/DDMI_check_8472
/proc/pon_phy/LOS
/proc/net/dev
/proc/uptime
/userfs/bin/oamcfgCmd
```

如果设备没有 `oamcfgCmd`，`authStatus` 会采集失败，但 HTTP 服务和其它指标
仍会继续工作。

## 快速开始

### 1. 构建前端

```bash
cd web
npm ci
npm run build
cd ..
```

### 2. 构建后端

Linux / macOS：

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=5 \
  go build -trimpath -ldflags "-s -w" -o pon_monitor .
```

Windows PowerShell：

```powershell
$env:CGO_ENABLED = "0"
$env:GOOS = "linux"
$env:GOARCH = "arm"
$env:GOARM = "5"
go build -trimpath -ldflags "-s -w" -o pon_monitor .
```

也可以直接使用 Makefile：

```bash
make build
```

> `//go:embed all:web/dist` 要求 `web/dist` 存在。仓库里的
> `web/dist/.gitkeep` 只是占位文件；正式构建前必须先执行 `npm run build`，
> 否则 `/` 会返回 `frontend not built`。

### 3. 运行

```bash
./pon_monitor -listen :9200
```

可用参数：

```text
-listen string   HTTP 监听地址（默认 ":9200"）
-version         打印版本并退出
```

### 4. 验证

```bash
curl -s http://127.0.0.1:9200/healthz
curl -s http://127.0.0.1:9200/api/status
curl -s http://127.0.0.1:9200/metrics | head
```

打开 `http://<设备IP>:9200/` 查看前端页面。

## 部署到 MSG2200C

### 手动运行

```sh
mkdir -p /usr/app/pon_monitor
# 将交叉编译好的 pon_monitor 上传到 /usr/app/pon_monitor/pon_monitor
chmod +x /usr/app/pon_monitor/pon_monitor
/usr/app/pon_monitor/pon_monitor >/dev/null 2>&1 &
```

### 开机自启

设备上可以追加到 `/usr/app/conf/start_java.sh`：

```sh
if ! ps | grep -q "[p]on_monitor"; then
  /usr/app/pon_monitor/pon_monitor >/dev/null 2>&1 &
fi
```

完整片段见 `deploy/start_java_hook.sh`。不同固件的启动脚本路径可能不同，
请按实际系统调整。

程序在 Linux 下会忽略 `SIGHUP`，因此从 telnet/SSH 会话手动启动时，会话
关闭不会带走进程。

## Prometheus

参考 `deploy/prometheus.example.yml`：

```yaml
scrape_configs:
  - job_name: msg2200c-pon
    metrics_path: /metrics
    static_configs:
      - targets: ['192.0.2.10:9200']
        labels:
          device: MSG2200C
          site: lab
```

`192.0.2.10` 是 RFC 5737 文档地址，请替换为光猫管理 IP。建议 scrape
interval 设为 15s 或更低频率；前端本身每 5 秒刷新一次。

## Grafana

导入 `grafana/msg2200c-pon-dashboard.json`，选择 Prometheus 数据源即可。
Dashboard 包含：

- 接入类型（EPON/GPON）
- PON 链路 / 认证状态 / 设备运行时间
- 收光 / 发光 / 温度 / 电压 / 偏置
- PON 收发包速率
- 光功率趋势
- 温度 / 电压 / 偏置电流趋势

Dashboard 使用 `${DS_PROMETHEUS}` 数据源变量，导入时选择自己的 Prometheus
数据源。

## API

### `GET /api/status`

```json
{
  "timestamp": "2026-12-13T15:30:00+08:00",
  "device": {
    "hostname": "MSG2200C-ONU",
    "uptime_seconds": 12345,
    "uptime_human": "3小时 25分 45秒"
  },
  "pon": {
    "access_type": "EPON",
    "link_up": true,
    "mpcp_state": "REGISTERED",
    "auth_status": 1,
    "los": 0,
    "tx_packets": 44817,
    "rx_packets": 611618,
    "tx_power_dbm": 2.27,
    "tx_power_latest_dbm": 2.25,
    "rx_power_dbm": -20.41,
    "voltage_v": 3.28,
    "bias_current_ma": 10.85,
    "temperature_c": 29.0
  }
}
```

采集失败时会出现 `errors` 数组，前端会显示黄色告警；HTTP 服务本身不会
因为单项采集失败而退出。

### 其它端点

| 路径 | 说明 |
| --- | --- |
| `/` | 内嵌 React 前端 |
| `/healthz` | 健康检查，返回 `ok` |
| `/api/status` | JSON 状态 |
| `/metrics` | Prometheus 文本格式 |

## Metrics

| 指标 | 类型 | 说明 |
| --- | --- | --- |
| `pon_access_type` | gauge | 接入类型：1=EPON，2=GPON，0=未知 |
| `pon_access_type_info{type="EPON"}` | gauge | 接入类型信息 |
| `pon_link_up` | gauge | MPCP REGISTERED 且 authStatus=1 时为 1 |
| `pon_mpcp_registered` | gauge | MPCP 是否 REGISTERED |
| `pon_auth_status` | gauge | EPON authStatus |
| `pon_los` | gauge | LOS 状态，0=正常 |
| `pon_tx_packets_total` | counter | PON 接口发送包数 |
| `pon_rx_packets_total` | counter | PON 接口接收包数 |
| `pon_tx_power_dbm` | gauge | 发送光功率，最近约 60 秒突发采样最大值 |
| `pon_tx_power_latest_dbm` | gauge | 发送光功率最近一次采样 |
| `pon_rx_power_dbm` | gauge | 接收光功率 |
| `pon_voltage_volts` | gauge | 光模块电压 |
| `pon_bias_current_milliamps` | gauge | 激光器偏置电流 |
| `pon_temperature_celsius` | gauge | 光模块温度 |
| `device_uptime_seconds` | gauge | 设备运行时间 |
| `pon_monitor_up` | gauge | 监控进程存活 |
| `pon_monitor_scrape_errors_total` | counter | 至少有一项采集错误的采集轮数 |
| `pon_monitor_info` | gauge | 版本/设备标签 |

采集不到的值会输出 `NaN`，避免 Prometheus 把缺失值误判为 0。

## 数据来源与换算

| 数据 | 来源 | 说明 |
| --- | --- | --- |
| 接入类型 | `/proc/xpon/ponInfo` 的 `Mode:` | 当前固件输出 `EPON` |
| MPCP 状态 | `/proc/xpon/ponInfo` 的 `MPCP Disc State:` | 例如 `REGISTERED` |
| 认证状态 | `oamcfgCmd get authStatus` | 输出 `authStatus = 1` |
| LOS | `/proc/pon_phy/LOS` | `LOS status = 0` 表示正常 |
| 收/发包 | `/proc/net/dev` 的 `pon` 接口 | RX/TX packets |
| 运行时间 | `/proc/uptime` | 秒 |
| 光模块 | `/proc/pon_phy/DDMI_check_8472` | 电压/偏置/温度/收发光 |

换算公式：

```text
电压(V)      = raw * 0.1 / 1000
偏置电流(mA) = raw * 2.0 / 1000
温度(°C)     = raw / 256
光功率(dBm)  = 10 * log10(raw * 0.1 / 1000)
```

EPON 的发送激光是突发的，DDMI 采样可能落在空闲间隙，导致瞬时读数偏低。
因此 `pon_tx_power_dbm` 取最近 30 次采样（约 60 秒）的最大值；
`pon_tx_power_latest_dbm` 保留最近一次原始采样，便于诊断。

## 目录结构

```text
.
├── .editorconfig
├── .gitignore
├── LICENSE
├── README.md
├── collector.go              # procfs / oamcfgCmd 采集
├── collector_test.go         # 解析逻辑单元测试
├── metrics.go                # Prometheus 指标输出
├── main.go                   # HTTP 服务与嵌入式前端
├── signal_linux.go           # 忽略 SIGHUP
├── signal_other.go           # 非 Linux 空实现
├── go.mod
├── Makefile
├── readme_images/
│   ├── 1.jpg                 # Grafana 面板
│   └── 2.jpg                 # HTTP WEBUI
├── deploy/
│   ├── start_java_hook.sh    # 设备启动脚本钩子
│   └── prometheus.example.yml
├── grafana/
│   └── msg2200c-pon-dashboard.json
└── web/
    ├── index.html
    ├── package.json
    ├── package-lock.json
    ├── vite.config.js
    ├── dist/.gitkeep
    ├── public/favicon.ico
    └── src/
        ├── App.jsx
        ├── index.css
        └── main.jsx
```

## 开发

启动后端：

```bash
go run . -listen 127.0.0.1:9200
```

启动前端开发服务器：

```bash
cd web
npm ci
npm run dev
```

`vite.config.js` 已配置 `/api`、`/metrics`、`/healthz` 到
`http://127.0.0.1:9200` 的代理；打开 Vite 输出的地址即可。

运行测试：

```bash
go test ./...
```

## 排障

| 现象 | 排查方向 |
| --- | --- |
| `/` 返回 `frontend not built` | 先 `npm run build`，再 `go build` |
| `/api/status` 的 `errors` 有 `authStatus` | 检查 `/userfs/bin/oamcfgCmd` 是否存在、是否可执行 |
| `authStatus` 超时 | 手动执行 `oamcfgCmd get authStatus`，确认设备命令是否阻塞 |
| `ponInfo`/`DDMI` 读取失败 | 确认固件/型号的 procfs 路径是否一致 |
| 端口被占用 | 使用 `-listen :其他端口` |
| ARM 设备 `Illegal instruction` | 使用 `GOARM=5` 重新编译 |
| 发送光功率偏低 | EPON 突发采样，等待约 60 秒再看 `pon_tx_power_dbm` |
| 页面一直 `--` | 查看 `/api/status` 的 `errors`，并确认后端能读取 procfs |

## 安全与限制

- **无认证、无 TLS**：请只监听管理网/VLAN，或放在反向代理和访问控制之后；
  不要直接暴露到公网。
- **只读采集**：程序不修改设备配置，也不解析或输出 LOID、PPPoE 账号、
  Wi-Fi 密码等业务凭据；只提取 PON/光模块状态字段并调用
  `oamcfgCmd get authStatus`。
- **厂商相关**：procfs 路径、DDMI 字段名和 `oamcfgCmd` 均来自特定固件，
  其它型号可能需要适配。
- **无历史存储**：历史趋势交给 Prometheus/Grafana，本服务只暴露当前状态。

## License

[BSD 3-Clause](LICENSE)

本项目与 Raisecom 无隶属关系。设备操作有风险，请先在可回退的环境中验证，本项目不对使用本项目导致的任何损失负责，请谨慎使用。
