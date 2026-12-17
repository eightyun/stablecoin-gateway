# stablecoin-gateway

简体中文 | [English](README.en.md)

[![CI](https://github.com/eightyun/stablecoin-gateway/actions/workflows/ci.yml/badge.svg)](https://github.com/eightyun/stablecoin-gateway/actions/workflows/ci.yml)

[stablecoin-gateway](https://github.com/eightyun/stablecoin-gateway) 是一个面向商户的生产级开源稳定币支付系统，目标覆盖充值、出款、双分录账本、链上索引、商户回调、对账与异常恢复。

首个稳定版本聚焦 USDT-TRC20，之后通过链适配接口扩展 EVM。x402 作为独立的 scheme/network 协议扩展，不依赖 EVM，可优先在 TRON Nile 验证。

## 当前状态

项目处于早期建设阶段，尚未经过安全审计，不能直接用于承载真实资金。

目前已经实现：

- HTTP 服务基础骨架与健康检查
- PostgreSQL 版本化迁移
- 双分录账本约束与幂等过账
- Transactional Outbox 基础能力
- TRON 确定性模拟器
- SolidityNode 已固化区块读取与 TRC20 日志解析
- 充值索引器在解码前过滤目标合约，避免其他合约的 NFT/畸形 Transfer 阻断扫描；目标资产日志仍严格校验
- TRON FullNode/SolidityNode 多端点故障切换及 Prometheus 告警，覆盖读取、交易构造和同 txID 广播
- 带租约和栅栏令牌的持久化扫描游标
- 独立 TRON 扫描 Worker
- 充值地址、充值意图和链事件匹配模型
- 独立充值匹配与意图过期 Worker
- 精确到账的原子双分录入账与 `deposit.confirmed` Outbox 事件
- HMAC-SHA256 商户鉴权、时间窗校验与持久化 nonce 防重放
- 加密保存、支持版本轮换的商户 API Secret
- 地址池原子分配与幂等充值意图创建
- 商户充值查询与可用余额 API
- 基于 Transactional Outbox 的 Webhook Worker
- Webhook HMAC 签名、指数退避、死信与逐次投递审计
- 默认阻止私网目标、禁止重定向的 Webhook SSRF 防护
- 商户出款申请、TRON 地址校验与原子余额冻结
- 不可变出款审批审计，以及拒绝时的原子余额解冻和 Webhook 通知
- 带租约和栅栏令牌的出款签名队列，以及隔离签名器接口
- HTTPS 远程签名器客户端与 TRON FullNode 广播适配器
- 签名交易与付款地址、合约、收款地址、金额、费用及有效期的本地语义绑定
- 带租约的出款广播与确认 Worker，广播结果不确定时按原 txID 恢复
- 基于 SolidityNode 固化交易与 Receipt 的终态确认
- 成功出款原子结算、失败或安全过期出款原子解冻
- TRON 测试网只读预检与默认关闭的主网广播安全开关
- 独立的 Nile/Shasta 测试网签名服务、合约/金额白名单与持久化防重复签名
- 基于 AWS KMS 不可导出 secp256k1 密钥的生产 signer，以及 PostgreSQL 跨实例幂等签名存储
- KMS signer 独立健康探针、固定类别请求指标、脱敏审计日志和有界签名请求超时
- 独立 KMS 验收命令，支持只读公钥检查或随机挑战签名复验，输出脱敏 JSON
- Nile 真实 USDT 的充值入账，以及商户 API 驱动的出款、签名、广播、固化结算与安全过期恢复验证
- 可用余额与冻结余额分离查询
- 可重复读快照下的账本/业务引用与金额、借贷方向、账户归属对账，以及差异工单去重和关闭审计
- 统一托管钱包登记，以及绑定稳定账本检查点的固化 TRC20 钱包余额快照
- 链上托管余额、账本检查点和出款/归集在途证据的区间对账，区分短款和长款并生成可审计工单
- 长运行资金 Worker 的 Prometheus 指标、存活探针和 PostgreSQL 就绪探针
- 独立业务风险监控进程，以及覆盖对账差异、出款积压、Outbox 死信、索引停滞和任务过期的 Prometheus 告警规则
- 基于租约和不可变结果的出款地址筛查 Worker；筛查缺失、非 allow 或过期时禁止批准
- 基于已固化链事件的入金来源地址筛查 Worker；只有有效 allow 才能入账，deny/review 自动隔离
- 绑定来源地址、目标热钱包、固化快照和精确金额的归集前筛查；只有当前有效 allow 才创建计划
- 基于固化钱包快照和完整入金来源证明的归集 Planner，以及带余额预检、隔离签名、原交易广播恢复和固化终态的执行链路
- PostgreSQL 恢复库启用前的只读审计，覆盖迁移兼容性、账本/业务引用、钱包资产、开放工单、待处理任务和过期租约
- GitHub Actions 自动验收，覆盖构建、单元测试、逐包隔离 PostgreSQL 集成测试、节点故障切换竞态压测和 Prometheus 规则校验
- Grafana 运营仪表盘，覆盖资金任务、筛查、对账、索引、Worker、节点与可选 signer；CI 校验查询及快照新鲜度行为

尚未完成：外部法币/PSP 通道余额适配与对账，以及面向大量充值地址归集的 HSM/MPC/分层密钥路由。当前 AWS KMS signer 适合单热钱包出款；主网上线仍需安全审计和受控预生产验证。

v0.1 不要求 AWS 账号或真实 AWS KMS 验收。KMS 适配器和验收命令是可选部署能力，未使用 AWS 不阻塞首版开发与发布；核心验收使用现有自动测试和隔离测试网 signer。生产部署的签名后端由部署方选择，并验证实际采用的实现。

## 构建发布包与部署

目前分发包用于测试网候选版本，不代表已完成主网安全验收。支持 Linux/macOS 的 amd64、arm64；构建需要 Git 和 Go，安装后运行不需要 Go 工具链。

```bash
# 在已提交且干净的源码目录执行；不指定版本时使用 snapshot-<commit>
go run ./tools/release -target linux/amd64 -version v0.1.0-rc.1
cd build/release
sha256sum --check stablecoin-gateway_v0.1.0-rc.1_linux_amd64.tar.gz.sha256
# macOS 使用 shasum -a 256 --check 对应的 .sha256 文件
tar -xzf stablecoin-gateway_v0.1.0-rc.1_linux_amd64.tar.gz
```

`v0.1.0-rc.1` 只是示例，以上命令不会创建 Git tag 或 GitHub Release。也可在 Actions 手动运行 **Build release packages**，下载对应平台的 Artifact（保留 14 天）；该工作流只有读取仓库和上传 Artifact 的权限，不发布正式版本。下载后先解开 Actions 的外层 ZIP，再校验里面的 `.tar.gz`。

每个包包含全部 `gateway-*` 命令、嵌入迁移、两份 README、许可证、安全策略、配置样例和 `manifest.json`。Manifest 记录版本、Git 提交、提交时间、dirty 状态、Go 版本、目标平台以及各文件 SHA-256；可用 `go version -m bin/gateway-api` 检查程序内的 VCS 提交。归档使用固定时间和文件顺序，同一干净提交、工具链和目标平台可重复构建。工具拒绝覆盖已有产物；本地调试可用 `-allow-dirty`，文件名会增加 `_dirty`，不能用于正式发布。SHA-256 仅验证内容一致性，不替代发布者签名、安全审计或可信下载来源。

仅固定白名单的公开文件会进入包，实际 `.env`、私钥、签名状态及本地 `docs/` 不打包。不要修改 `.env.example` 填入真实凭据；复制到仓库外，再按进程只配置必需项。

### 单机测试网部署（Linux + systemd）

以下假设使用受支持的 Linux/systemd、独立 PostgreSQL、可信节点和已配置的筛查/隔离 signer。先完成备份策略、数据库账号最小权限和网络访问控制；远程 PostgreSQL 使用证书验证，不照搬本地 `sslmode=disable`。迁移账号与业务账号分离。systemd 模板只用于 API 和无本地私钥的长运行 Worker，不用于 signer、迁移或定时任务。

```bash
# 用部署账号执行；REPLACE_VERSION 改为实际解包目录名
sudo useradd --system --no-create-home --shell /usr/sbin/nologin gateway-api
sudo useradd --system --no-create-home --shell /usr/sbin/nologin gateway-monitor
sudo install -d -m 0755 /opt/stablecoin-gateway/releases
sudo cp -R stablecoin-gateway_REPLACE_VERSION_linux_amd64 /opt/stablecoin-gateway/releases/
sudo ln -s /opt/stablecoin-gateway/releases/stablecoin-gateway_REPLACE_VERSION_linux_amd64 /opt/stablecoin-gateway/current
sudo install -d -m 0700 /etc/stablecoin-gateway
sudo install -m 0600 /opt/stablecoin-gateway/current/configs/systemd/api.env.example /etc/stablecoin-gateway/api.env
sudo install -m 0600 /opt/stablecoin-gateway/current/configs/systemd/monitor.env.example /etc/stablecoin-gateway/monitor.env
sudo install -m 0644 /opt/stablecoin-gateway/current/configs/systemd/stablecoin-gateway@.service /etc/systemd/system/
# 使用安全编辑器填写两个 env 文件；systemd 文件不使用 export，不做 Shell 展开
```

首次安装时 `current` 必须不存在；不要覆盖已有版本目录或把运行账号设为该目录所有者。配置目录和环境文件由 root 管理。API 密钥加密主密钥只生成一次并可靠备份；signer 密钥和 TLS 凭据隔离配置，不向 API 注入。

启动顺序：

1. 使用部署方的安全凭据注入方式，为独立命令 `bin/gateway-migrate up` 配置迁移账号的 `GATEWAY_DATABASE_URL`；运行后用 `bin/gateway-migrate version` 核对版本且不能 dirty。迁移已经嵌入程序，无需额外 SQL 目录。
2. 先启动 API 与监控，验证基础连接；此时尚未构成可用的完整收付链路：

   ```bash
   sudo systemctl daemon-reload
   sudo systemctl enable --now stablecoin-gateway@api stablecoin-gateway@monitor
   curl --fail http://127.0.0.1:8080/healthz
   curl --fail http://127.0.0.1:9090/readyz
   sudo journalctl -u stablecoin-gateway@api -u stablecoin-gateway@monitor -n 50 --no-pager
   ```

3. 按后文完成测试网预检、资产/商户/充值地址和托管钱包准备，部署筛查适配器及独立测试网 signer；未提供有效筛查结果时系统应阻断资金操作，而不是改成默认 allow。首次资产/商户初始化仍需运营方审查并写入数据库，当前没有一键开户或自动生成生产钱包的安装器。
4. 为每个进程创建独立系统账号 `gateway-<实例名>`，再单独创建 `/etc/stablecoin-gateway/<实例名>.env`（0600），按 `.env.example` 和后文配置必需项，同机 `GATEWAY_OBSERVABILITY_ADDR` 必须端口唯一。启用 `indexer`、`deposit-screening-worker`、`deposit-worker`、`payout-screening-worker`、`payout-signing-worker`、`payout-execution-worker` 和 `webhook-worker`；例如 `systemctl enable --now stablecoin-gateway@indexer`。出款仍需有效筛查和人工审批。
5. 需要归集时另启用 `sweep-screening-worker`、`sweep-planner`、`sweep-signing-worker`、`sweep-execution-worker`。使用下方独立 timer 串行执行 `gateway-wallet-snapshot` 和 `gateway-reconcile`；这两个命令不是常驻 Worker，不能套用自动重启模板。
6. 接入 Prometheus、告警通知与 Grafana，核对 Worker `/readyz`、任务推进与最近快照时间。API `/healthz` 只代表 HTTP 存活，不是数据库就绪或支付业务验收。API 对外访问需经过 TLS 反向代理；观测端口仅向监控网络开放。

升级时先关闭商户写入口，暂停创建/审批新出款及归集，停用资金检查 timer 并停止其活动 oneshot，优雅停止相关进程并记录在途 txID；保留数据库、密钥版本及签名幂等存储的一致备份。先在隔离恢复库执行目标版本迁移和 `gateway-recovery-audit`，再停写迁移正式库，切换 `current` 并分阶段启动、核对任务接管和对账后开放入口。仅在 schema 和消息格式确认向后兼容时允许切回旧程序；不兼容时走经审批的恢复/前向修复，不自动降级数据库、不丢弃签名记录或重建在途交易。

持续运行验收尚需单独进行：固定提交、配置版本和测试网钱包，至少覆盖约定观察窗口内的真实收付、归集、定时快照/对账、重启与告警送达，记录零重复结算、未解释差异、积压和错误率。一次打包或探针通过不等于这项验收完成。

### 定时钱包快照与对账

[`stablecoin-gateway-controls@.service`](configs/systemd/stablecoin-gateway-controls@.service) 和 [timer](configs/systemd/stablecoin-gateway-controls@.timer) 为每个资产创建一个串行检查单元：先采集固化钱包快照，成功后再执行账本完整性检查与该资产的钱包对账。快照命令失败时不会运行后续对账；两个资产环境变量都必须与实例名一致，否则启动前就失败。整体执行上限 10 分钟，停止宽限 45 秒；不会读取私钥或广播交易。

```bash
sudo useradd --system --no-create-home --shell /usr/sbin/nologin gateway-controls
sudo install -m 0644 /opt/stablecoin-gateway/current/configs/systemd/stablecoin-gateway-controls@.service /opt/stablecoin-gateway/current/configs/systemd/stablecoin-gateway-controls@.timer /etc/systemd/system/
sudo install -m 0600 /opt/stablecoin-gateway/current/configs/systemd/controls.env.example /etc/stablecoin-gateway/controls-usdt-tron-nile.env
# 安全填写数据库、节点配置；不要覆盖两个资产环境变量
sudo systemctl daemon-reload
# 首次执行后检查日志、对账工单和指标，再启用周期执行
sudo systemctl start stablecoin-gateway-controls@usdt-tron-nile.service
sudo journalctl -u stablecoin-gateway-controls@usdt-tron-nile.service -n 100 --no-pager
sudo systemctl enable --now stablecoin-gateway-controls@usdt-tron-nile.timer
systemctl list-timers 'stablecoin-gateway-controls@*'
```

示例资产必须已登记并有活动托管钱包。账号按最小权限授予业务/钱包读取、快照与对账写入权限，不授予签名/付款能力。仅在一台调度主机上启用同一数据库、同一资产的 timer；这是单机 unit 互斥，不是分布式锁。手工补跑也使用同一个 `.service`，不要绕开它并发运行独立命令。

首次触发基准为开机后 2 分钟（启用时可能立即执行）；后续在上一轮结束后等待 5 分钟，加最多 30 秒随机延迟，不追赶补跑，也不堆积重叠任务。失败会保留 unit 状态和 journal，下一周期重新执行。对账发现差异会写入工单并输出 WARN，但当前 `gateway-reconcile` 仍可能以 0 退出；**unit 成功不代表资金无差异**，必须同时检查工单指标和新鲜度告警，并将默认日级阈值按实际周期调整。账本完整性检查仍覆盖全库，钱包核对仅针对绑定资产。

维护时先 `systemctl disable --now stablecoin-gateway-controls@usdt-tron-nile.timer`，再 `systemctl stop stablecoin-gateway-controls@usdt-tron-nile.service`；只停 timer 不会终止正在运行的检查。CI 在临时 Linux runner 的真实 systemd 中验证串行、失败短路、资产错配、超时和定时不重叠；使用无数据库/钱包的测试进程，不等同于真实资金持续运行验收。

## 本地运行

要求：

- Go 1.26 或更高版本（CI 和发布打包使用 1.26.x）
- PostgreSQL

生成 API Secret 的加密主密钥并配置 API：

```bash
# 只生成一次，并将结果安全保存到密钥管理服务
openssl rand -base64 32

export GATEWAY_DATABASE_URL='postgres://gateway:password@127.0.0.1:5432/gateway?sslmode=disable'
export GATEWAY_API_KEY_ENCRYPTION_KEYS='{"v1":"替换为上一步生成并持久保存的Base64密钥"}'
export GATEWAY_API_KEY_ACTIVE_VERSION='v1'

# 先独立完成数据库迁移，再启动 API
go run ./cmd/gateway-migrate up
go run ./cmd/gateway-api
# 在另一终端检查存活
curl http://127.0.0.1:8080/healthz
```

采集指定资产下全部已登记活动托管钱包的已固化 TRC20 余额快照：

```bash
export GATEWAY_WALLET_SNAPSHOT_ASSET_ID='usdt-tron-nile'
export GATEWAY_PAYOUT_TRON_SOLIDITY_NODE_URL='https://nile.trongrid.io'
export GATEWAY_TRON_API_KEY='可选的节点API密钥'

go run ./cmd/gateway-wallet-snapshot
```

迁移会把已有充值地址回填为 `deposit` 托管钱包，新充值地址也会原子登记。采集前后及落库时会核对托管账本与在途资金检查点，检查点变化时安全失败。在途出款和归集会作为不可变快照证据保存，不再阻断持续对账；该命令不自动调账。

快照命令的只读 RPC 最多尝试 3 轮，每轮先使用已配置的备用节点，整轮遇到 EOF、超时等临时网络故障或可重试 HTTP 状态后再退避重试。总耗时仍受 `GATEWAY_WALLET_SNAPSHOT_TIMEOUT`（默认 5 分钟）限制；鉴权、证书及数据错误不会跨轮重试。节点给出 `Retry-After` 时保留本轮备用切换，但不再追加轮次，交由外层调度，避免忽略服务端等待要求。持续故障最终仍返回失败，不落入不完整快照或继续对账。固化头及账本检查点校验不变。其他节点客户端默认仍仅一轮，广播策略不变。

从最新固化快照生成归集计划：

```bash
export GATEWAY_SWEEP_ASSET_ID='usdt-tron-nile'
export GATEWAY_SWEEP_MINIMUM_AMOUNT='10000000'
export GATEWAY_SWEEP_MAX_SNAPSHOT_AGE='10m'
export GATEWAY_OBSERVABILITY_ADDR='127.0.0.1:9097'

go run ./cmd/gateway-sweep-planner
```

Planner 要求资产恰好有一个活动热钱包、索引游标已越过快照高度，并验证截至该高度的全部入金事件均已成功匹配且入金地址筛查结果为 `allow`；入金事件总额扣除已成功归集额后，必须与地址快照余额完全一致。任一证据缺失都会跳过该地址。该进程只写不可变的归集筛查证据和 `sweep_plans`，不读取私钥、不广播、不修改账本。

Planner 校验入金筛查在充值匹配时有效，同时为符合条件的来源创建独立的归集前筛查任务。任务绑定来源地址、目标热钱包、固化快照和精确金额；只有当前结果为有效 `allow` 时才会创建计划，`deny`/`review`、缺失或过期结果都安全阻断。

在 Planner 之前启动归集筛查 Worker，Provider 复用 `/v1/address-screenings` 契约，方向为 `sweep`：

```bash
export GATEWAY_SWEEP_SCREENING_WORKER_ID='sweep-screening-1'
export GATEWAY_SCREENING_PROVIDER_URL='https://screening-adapter.internal'
export GATEWAY_SCREENING_PROVIDER_NAME='production-provider'
export GATEWAY_SCREENING_PROVIDER_BEARER_TOKEN='从密钥管理服务注入'

go run ./cmd/gateway-sweep-screening-worker
```

部署顺序为数据库迁移、归集筛查 Worker、Planner。若 Worker 未运行，Planner 只会停留在筛查任务，不会创建计划或进入签名。

配置隔离 signer 并启动归集签名 Worker：

```bash
export GATEWAY_TRON_NETWORK='tron-nile'
export GATEWAY_SWEEP_TRON_SOLIDITY_NODE_URL='https://nile.trongrid.io'
export GATEWAY_SWEEP_SIGNER_URL='https://signer.internal.example'
export GATEWAY_SWEEP_SIGNER_BEARER_TOKEN='从密钥管理服务注入'
export GATEWAY_SWEEP_SIGNER_MAX_FEE_LIMIT='100000000'

go run ./cmd/gateway-sweep-signing-worker
```

Worker 领取计划后会在同一固化链头前后读取来源余额，余额低于计划金额或读取期间链头变化时不会签名。归集 signer 必须实现 `POST /v1/tron/sweeps:sign`，请求显式包含 `source_address`，并以计划 UUID 幂等返回同一交易。客户端会重新解析交易并核对来源、合约、热钱包目标、金额、费用和有效期。成功后进入 `ready_for_broadcast`。仓库测试网 signer 支持该接口，但固定只允许自身私钥对应的来源地址；生产环境需要由 KMS/HSM/MPC 后端执行来源地址授权和密钥选择。

启动归集广播与固化确认 Worker：

```bash
export GATEWAY_SWEEP_TRON_FULL_NODE_URL='https://nile.trongrid.io'
export GATEWAY_SWEEP_TRON_SOLIDITY_NODE_URL='https://nile.trongrid.io'

go run ./cmd/gateway-sweep-execution-worker
```

执行 Worker 只广播数据库中不可变的已签名交易。即使节点响应丢失，也会进入 `confirming`，按原始字节和同一 txid 查询或重播，绝不重新构造交易。只有 Solidity Node 返回固化执行成功才记为 `succeeded`；固化执行失败，或固化链时间已越过交易有效期仍未找到交易时，才记为 `failed`。归集属于托管钱包内部调拨，不改变商户负债账本。成功归集后，新的固化余额快照会扣除历史成功归集金额，因此同一充值地址收到后续入金时仍可再次安全规划。

在独立测试数据库和专用 Nile/Shasta 钱包准备完成后，可用单次验收命令串联“固化快照 → 精确地址/金额规划 → 隔离签名 → 原交易广播 → 固化确认 → 再次快照 → 钱包资产对账”：

```bash
export GATEWAY_SWEEP_ACCEPTANCE_SOURCE_ADDRESS='测试 signer 控制的 deposit 地址'
export GATEWAY_SWEEP_ACCEPTANCE_DESTINATION_ADDRESS='已登记的唯一 hot 地址'
export GATEWAY_SWEEP_ACCEPTANCE_MAX_AMOUNT='1000000'
go run ./cmd/gateway-sweep-acceptance
```

该命令硬性拒绝主网，并要求来源、目标地址及最大金额显式配置；来源当前余额超过最大金额时不会创建计划。归集筛查 Worker 和签名服务必须先独立启动；命令会在受控超时内等待筛查结果。输出只包含计划、交易、快照和对账运行标识，不输出密钥或签名原文。请勿在共享生产数据库中执行。

登记参与快照的热钱包、冷钱包或手续费钱包：

```bash
go run ./cmd/gateway-admin register-custody-wallet \
  --asset-id 'usdt-tron-nile' \
  --address 'T...' \
  --role 'hot' \
  --actor 'ops@example.com' \
  --reason 'primary payout wallet'
```

地址会统一保存为 `41` 前缀的小写十六进制。登记操作和审计记录在同一事务提交；`deposit` 角色不能通过该命令创建。

执行账本完整性、业务引用及最新钱包资产快照对账，并查看未关闭工单：

```bash
go run ./cmd/gateway-reconcile
go run ./cmd/gateway-admin list-reconciliation-cases --limit 100
```

如果只需对指定资产的钱包快照做定向验收，可限定钱包资产对账范围；账本完整性检查仍保持全局：

```bash
export GATEWAY_RECONCILIATION_WALLET_ASSET_ID='usdt-tron-nile'
go run ./cmd/gateway-reconcile
```

定向对账会把资产范围保存到不可变的运行记录中；指定资产没有固化钱包快照时安全失败，不会把“检查 0 项”当成成功。定向运行不会刷新“全局钱包对账”的新鲜度指标。

钱包资产对账使用保守区间：下界为已固化托管钱包余额，上界为下界加广播结果尚不确定的出款金额。账本托管资产高于上界视为短款，低于下界视为长款；归集是托管钱包内部转移，只记录在途证据，不重复计入资产。对账只发现差异，不会自动修改账本或业务状态。完成核实和人工处置后，通过带审计信息的命令关闭工单：

```bash
go run ./cmd/gateway-admin resolve-reconciliation-case \
  --case-id '00000000-0000-0000-0000-000000000000' \
  --actor 'ops@example.com' \
  --reason 'verified and corrected'
```

为数据库中已存在的活跃商户创建 API 凭证：

```bash
go run ./cmd/gateway-admin create-api-key \
  --merchant-id '00000000-0000-0000-0000-000000000000' \
  --name 'production'
```

Secret 只在创建时输出一次。数据库只保存 AES-256-GCM 密文；主密钥丢失后已有 Secret 无法恢复，生产环境必须通过密钥管理服务持久保存并注入。

配置 Webhook 独立加密密钥，并为商户创建 HTTPS 端点：

```bash
# 同样只生成并持久保存一次；不要与 API Key 加密主密钥复用
openssl rand -base64 32
export GATEWAY_WEBHOOK_SECRET_ENCRYPTION_KEYS='{"v1":"替换为持久保存的Base64密钥"}'
export GATEWAY_WEBHOOK_SECRET_ACTIVE_VERSION='v1'

go run ./cmd/gateway-admin create-webhook-endpoint \
  --merchant-id '00000000-0000-0000-0000-000000000000' \
  --name 'production' \
  --url 'https://merchant.example/webhooks/gateway'

go run ./cmd/gateway-webhook-worker
```

Worker 默认拒绝私网、回环和链路本地目标，且不跟随重定向。仅在明确需要投递到可信内网时设置 `GATEWAY_WEBHOOK_ALLOW_PRIVATE_NETWORKS=true`。

## 监控与告警

Indexer、入金筛查、充值匹配、归集前筛查、归集规划、归集签名、归集执行、出款筛查、出款签名、出款执行和 Webhook Worker 默认在 `127.0.0.1:9090` 暴露：

- `GET /healthz`：进程存活探针
- `GET /readyz`：带超时的 PostgreSQL 就绪探针
- `GET /metrics`：Prometheus 指标，包括执行结果、耗时、连续失败、最后成功时间、运行状态和 TRON 节点池状态

```bash
export GATEWAY_OBSERVABILITY_ADDR='127.0.0.1:9090'
curl http://127.0.0.1:9090/healthz
curl http://127.0.0.1:9090/readyz
curl http://127.0.0.1:9090/metrics
```

多个 Worker 在同一主机直接运行时必须分配不同端口。容器或 Kubernetes 可复用容器内端口；如果监听非回环地址，应通过网络策略限制指标端口访问。仓库提供告警规则，但不负责部署 Prometheus 或 Alertmanager。

Indexer、归集签名、出款执行和归集执行进程还暴露节点端点数量、当前首选端点、固定原因分类的失败次数、切换次数和节点池耗尽次数。指标只使用 `operation`、1～8 的端点序号及固定原因标签，不包含节点 URL 或 API Key。告警覆盖全部节点不可用、持续使用备用节点和 15 分钟内频繁切换。

独立启动只读业务风险监控进程：

```bash
export GATEWAY_DATABASE_URL='postgres://gateway:password@127.0.0.1:5432/gateway?sslmode=disable'
export GATEWAY_OBSERVABILITY_ADDR='127.0.0.1:9096'
export GATEWAY_MONITOR_REFRESH_INTERVAL='15s'
go run ./cmd/gateway-monitor
```

该进程在 PostgreSQL 可重复读事务内周期采集快照，Prometheus 抓取只读取内存 Gauge，不会按抓取频率查询数据库。它暴露未关闭对账工单、出款状态与最早创建时间、入金/出款/归集筛查积压和风险决策、归集筛查失效租约与过期结果、Outbox 积压与死信、索引游标活动、最近对账和钱包快照时间。指标只用于监控，不会自动改账或改变业务状态。

可直接加载 [`configs/prometheus/alerts.yml`](configs/prometheus/alerts.yml)；其中进程存活规则约定 Prometheus job 名为 `stablecoin-gateway-monitor`。出款等待、节点切换、索引停滞、日终对账和钱包快照阈值是安全起点，上线前必须按节点固化速度、任务调度频率和业务 SLA 调整。当前索引告警检测游标是否停止活动，精确的链头高度差仍需在后续节点高度采样中补充。

Grafana 可导入 [`configs/grafana/dashboards/stablecoin-gateway.json`](configs/grafana/dashboards/stablecoin-gateway.json)，使用 Classic JSON 格式，无第三方面板插件。先让 Prometheus 抓取业务监控和各 Worker，再在 Grafana 导入文件并选择现有 Prometheus 数据源；顶部 `业务 job` 默认是 `stablecoin-gateway-monitor`，`业务实例` 必须选择一个具体实例，`进程 job` 支持多选。

仪表盘提供 26 个面板，覆盖监控采样、出款/归集/Outbox 数量与等待年龄、三类筛查、索引活动、对账与钱包快照、Worker 处理和故障、节点切换，以及可选 signer 结果和耗时。业务快照只使用选定实例，避免多个监控副本重复计数；抓取失败、尚无成功采样或采样超过 `最大采样年龄`（默认 120 秒）时隐藏业务快照。`NO DATA` 不表示正常；先检查抓取和采样年龄。零时间戳不计算等待时间；索引活动年龄不是链头高度差，Worker 处理速度不是支付交易量。未启用 signer 时相关面板可以保持无数据，无需 AWS。

需要自动加载时，把 [`configs/grafana/provisioning/dashboards/stablecoin-gateway.yml`](configs/grafana/provisioning/dashboards/stablecoin-gateway.yml) 挂载到 Grafana 的 `/etc/grafana/provisioning/dashboards/`，把 `configs/grafana/dashboards/` 挂载到 `/var/lib/grafana/dashboards/stablecoin-gateway/`；Prometheus 数据源仍由部署方配置。仪表盘 UID 为 `stablecoin-gateway-ops`，provisioning 会更新该 UID 的面板，避免与已有同 UID 仪表盘冲突。

本地校验和 CI 复用同一命令（需要 `jq` 与 Docker）：

```bash
bash scripts/check-grafana-queries.sh
```

该检查从仪表盘提取全部 28 条查询，由固定版本 `promtool` 校验，并验证过期、失联、未采样和零时间戳行为；Go 契约测试还会核对面板引用的指标确实由项目 Collector 导出。

## 地址筛查

已固化的入金事件必须先得到当前有效的 `allow`，充值匹配器才会累计金额或生成账本分录。`deny/review` 会写入不可变的 `deposit_event_matches` 人工复核事实，不产生商户可用余额；Provider 故障、缺失结果和过期结果均 fail-closed。

配置 Provider 后，应先启动入金筛查 Worker，再启动充值匹配 Worker：

```bash
export GATEWAY_SCREENING_PROVIDER_URL='https://screening.internal.example'
export GATEWAY_SCREENING_PROVIDER_NAME='production-adapter'
export GATEWAY_SCREENING_PROVIDER_BEARER_TOKEN='从密钥管理服务注入'
go run ./cmd/gateway-deposit-screening-worker
go run ./cmd/gateway-deposit-worker

go run ./cmd/gateway-admin list-deposit-screenings --limit 100
```

该查询同时返回等待隔离和已经隔离的 `deny/review` 结果；`quarantined=true` 表示充值匹配器已经写入人工复核事实且未产生商户余额。后续退回、报告或解封必须依据部署地合规流程人工执行，系统不会自动处分资金。

从旧版本升级时必须先停止旧充值匹配 Worker，再执行迁移 21，并按“入金筛查 → 充值匹配”的顺序启动新进程；否则旧二进制不具备该入账闸门。

入金 Provider 请求使用 `direction=inbound` 和 `deposit_screening_id`；出款请求使用 `direction=outbound` 和 `payout_id`；归集请求使用 `direction=sweep` 和 `sweep_screening_id`。入金与归集请求同时发送 `source_address`，三种请求均发送目标地址、网络、资产、合约和最小单位金额，并以 `Idempotency-Key` 保证供应商侧幂等。

查看尚未形成归集计划且需要运营关注的筛查任务：

```bash
go run ./cmd/gateway-admin list-sweep-screenings --limit 100
```

结果中的 `state` 为 `pending`、`processing`、`lease_expired`、`result_expired` 或 `blocked`。查询不会提供人工强制放行能力；`deny/review` 仍必须通过合规流程处置，不能绕过当前有效 `allow` 的计划闸门。

审批或拒绝待审核出款：

出款创建时会在同一数据库事务中生成地址筛查任务。先配置内部 HTTPS Provider 适配服务并启动 Screening Worker：

```bash
go run ./cmd/gateway-payout-screening-worker
```

Provider 必须实现 `POST /v1/address-screenings`，按 `Idempotency-Key` 幂等处理请求，并返回：

```json
{
  "decision": "allow",
  "reason_codes": ["low_risk"],
  "provider_reference": "provider-case-id",
  "checked_at": "2026-09-28T00:00:00Z",
  "valid_until": "2026-09-29T00:00:00Z"
}
```

核心系统只接受 HTTPS、拒绝重定向、限制响应大小，并校验决策枚举、原因码、时间窗口和最长有效期；原始响应仅保存 SHA-256 摘要，规范结果以不可变记录保存。该接口应由部署方适配真实 Chainalysis、TRM、Elliptic 或其他合规供应商，项目本身不声称本地规则可以替代供应商及合规判断。私网部署建议通过 mTLS 服务网格提供工作负载身份。

只有仍在有效期内的 `allow` 结果才能执行批准；`deny`、`review`、Provider 故障和过期结果全部 fail-closed。运营仍可随时拒绝出款并原子解冻：

```bash
go run ./cmd/gateway-admin list-payout-screenings --limit 100

go run ./cmd/gateway-admin approve-payout \
  --payout-id '00000000-0000-0000-0000-000000000000' \
  --reviewer 'ops@example.com' \
  --reason 'manual screening passed'

go run ./cmd/gateway-admin reject-payout \
  --payout-id '00000000-0000-0000-0000-000000000000' \
  --reviewer 'ops@example.com' \
  --reason 'destination screening denied'
```

审批通过后出款进入 `approved`；拒绝会在同一数据库事务中把冻结资金退回可用余额。命令重复执行相同决定是幂等的，冲突决定会失败。

## 商户 API

当前接口：

- `POST /v1/deposits`：从商户地址池幂等创建充值意图
- `GET /v1/deposits/{id}`：查询充值状态
- `GET /v1/balances`：查询各资产可用与冻结余额
- `POST /v1/payouts`：幂等创建出款并原子冻结余额
- `GET /v1/payouts/{id}`：查询出款状态

创建充值时必须传 `Idempotency-Key`。金额使用资产最小单位的十进制整数字符串，例如 1 USDT（6 位精度）传 `"1000000"`。

商户 API 对外返回的 TRON 充值地址、出款地址和合约地址统一为 Base58Check，创建出款也只接受 Base58Check 目的地址。链日志、数据库及 `GATEWAY_TRON_CONTRACT` 使用小写 `41` 前缀十六进制规范值，在 HTTP 边界完成转换，避免内部比较出现同一地址的两种文本表示。

每个商户请求必须携带：

- `X-Gateway-Key`
- `X-Gateway-Timestamp`：Unix 秒
- `X-Gateway-Nonce`：16～128 位 URL-safe 随机字符串，每个 API Key 下不可重复
- `X-Gateway-Signature`：HMAC-SHA256 的小写十六进制值

待签名规范字符串为：

```text
UPPERCASE_METHOD\nREQUEST_URI\nTIMESTAMP\nNONCE\nSHA256_HEX(BODY)
```

其中 `REQUEST_URI` 包含查询字符串。服务端默认接受前后 5 分钟时间窗，并在签名验证成功后原子消费 nonce。

当前出款创建后进入 `pending_review`，资金从 `available` 转入 `frozen`；审批通过后进入 `approved`。签名 Worker 通过数据库租约领取任务，并只调用不暴露私钥的 `TransferSigner`；成功持久化唯一签名交易后才进入 `ready_for_broadcast`。执行 Worker 广播同一份不可变签名交易，并只以 SolidityNode 的固化交易与 Receipt 作为资金终态；广播超时会继续查询原 txID，不会直接创建第二笔付款。第一条出款网络只接受 TRON Base58Check 地址。

配置并启动出款签名 Worker：

```bash
export GATEWAY_PAYOUT_SIGNER_URL='https://signer.internal.example'
export GATEWAY_PAYOUT_SIGNER_BEARER_TOKEN='从密钥管理服务注入'
export GATEWAY_PAYOUT_SIGNER_ADDRESS='专用热钱包地址'
export GATEWAY_PAYOUT_SIGNER_MAX_FEE_LIMIT='100000000'
export GATEWAY_PAYOUT_SIGNER_CA_FILE='/run/secrets/signer-ca.pem'
go run ./cmd/gateway-payout-signing-worker
```

远程签名服务必须实现 `POST /v1/tron/transfers:sign`，按 `Idempotency-Key` 幂等返回同一笔完整签名交易。Worker 会再次解析签名交易，逐项核对付款地址、TRC20 合约、收款地址、金额、`fee_limit` 和有效期，不能只信任 signer 返回的 txID。私有 PKI 可通过 `GATEWAY_PAYOUT_SIGNER_CA_FILE` 追加信任根；直接 mTLS 可再成对配置 `GATEWAY_PAYOUT_SIGNER_CLIENT_CERT_FILE` 与 `GATEWAY_PAYOUT_SIGNER_CLIENT_KEY_FILE`。系统不提供跳过证书校验的开关。生产环境也可通过 mTLS 服务网格或等价工作负载身份保护该 HTTPS 链路；Bearer Token 仍必须从密钥管理服务注入，不能写入仓库。

仓库提供的 `gateway-testnet-signer` 只允许 Nile/Shasta，使用本地文件私钥，明确拒绝主网。它适合下一阶段测试网端到端验收，不是生产密钥托管方案。准备一个独立测试钱包，将 64 位十六进制私钥写入权限为 `0600` 的文件，并创建权限为 `0700` 的幂等存储目录；私钥、Bearer Token 和 TLS 私钥均不得提交到 Git：

```bash
install -d -m 700 /secure/path
go run ./cmd/gateway-testnet-wallet --private-key-file /secure/path/nile-wallet.key
chmod 600 /secure/path/nile-wallet.key /secure/path/signer-tls.key
install -d -m 700 /secure/path/signer-state

export GATEWAY_TESTNET_SIGNER_TLS_CERT_FILE='/secure/path/signer-tls.crt'
export GATEWAY_TESTNET_SIGNER_TLS_KEY_FILE='/secure/path/signer-tls.key'
export GATEWAY_TESTNET_SIGNER_PRIVATE_KEY_FILE='/secure/path/nile-wallet.key'
export GATEWAY_TESTNET_SIGNER_STORE_DIR='/secure/path/signer-state'
export GATEWAY_TESTNET_SIGNER_BEARER_TOKEN='从密钥管理服务注入的高熵令牌'
export GATEWAY_TESTNET_SIGNER_NETWORK='tron-nile'
export GATEWAY_TESTNET_SIGNER_FULL_NODE_URL='https://nile.trongrid.io'
export GATEWAY_TESTNET_SIGNER_OWNER_ADDRESS='测试钱包地址'
export GATEWAY_TESTNET_SIGNER_CONTRACTS='测试网 USDT 合约地址'
export GATEWAY_TESTNET_SIGNER_MAX_AMOUNT='10000000'

go run ./cmd/gateway-testnet-signer
```

签名服务固定使用 HTTPS 和 Bearer 鉴权，并在私钥使用前验证它与付款地址一致。它只签署单笔白名单 TRC20 `transfer`；归集端点还要求 `source_address` 必须等于该测试 signer 的付款地址。服务会对网络、合约、收款地址、金额、费用和有效期做二次校验，结果以请求 UUID 持久化后才响应。当前文件存储只支持单实例，部署多个 signer 实例前必须替换为具备一致性约束的共享存储。

生产热钱包可使用 `gateway-kms-signer`。它要求 AWS KMS 非对称密钥为 `ECC_SECG_P256K1`、用途为 `SIGN_VERIFY`，私钥不可导出；signer 只把 32 字节交易摘要以 `ECDSA_SHA_256` / `DIGEST` 发送到 KMS。KMS 返回的 DER 签名会被转换为 TRON `r || s || v`、规范化为 low-S，并通过恢复公钥再次绑定配置地址。签名结果写入 PostgreSQL 后才响应，同一请求 UUID 在多个实例间只会创建一次结果。

先应用数据库迁移，再使用 AWS 默认凭证链（工作负载身份优先）启动：

```bash
export GATEWAY_KMS_SIGNER_DATABASE_URL='postgres://signer_runtime:password@db/signer?sslmode=verify-full'
export GATEWAY_KMS_SIGNER_TLS_CERT_FILE='/run/secrets/signer-tls.crt'
export GATEWAY_KMS_SIGNER_TLS_KEY_FILE='/run/secrets/signer-tls.key'
export GATEWAY_KMS_SIGNER_BEARER_TOKEN='从密钥管理服务注入的高熵令牌'
export GATEWAY_KMS_SIGNER_NETWORK='tron-mainnet'
export GATEWAY_KMS_SIGNER_ALLOW_MAINNET='true'
export GATEWAY_KMS_SIGNER_FULL_NODE_URL='https://primary-full-node.example,https://backup-full-node.example'
export GATEWAY_KMS_SIGNER_OWNER_ADDRESS='KMS公钥对应的TRON热钱包地址'
export GATEWAY_KMS_SIGNER_CONTRACTS='允许转出的TRC20合约地址'
export GATEWAY_KMS_SIGNER_MAX_AMOUNT='单笔最大小单位金额'
export GATEWAY_KMS_SIGNER_AWS_REGION='ap-southeast-1'
export GATEWAY_KMS_SIGNER_AWS_KEY_ID='alias/stablecoin-gateway-tron'

go run ./cmd/gateway-kms-signer
```

KMS signer 复用 `GATEWAY_OBSERVABILITY_ADDR`（默认 `127.0.0.1:9090`）在独立端口提供 `/healthz`、`/readyz` 和 `/metrics`；`/readyz` 在受控超时内检查 PostgreSQL、KMS 公钥用途/算法及地址绑定，不执行签名，也不证明 `kms:Sign` 权限可用。探针每次调用 `GetPublicKey`，部署方应控制检查频率。Prometheus 抓取 job 命名为 `stablecoin-gateway-kms-signer` 可使用仓库内 signer 存活、失败/超时和鉴权失败告警。

`stablecoin_gateway_signer_requests_total{operation,result}` 和 `stablecoin_gateway_signer_request_duration_seconds{operation}` 统计签名 HTTP 处理结果和耗时，涵盖鉴权、幂等读取、构造、签名和持久化。日志只包含固定结果类别、经鉴权的请求 UUID、成功交易 ID 和耗时；部署方需采集并持久保存日志。成功结果的不可变证据仍在 `signer_requests`，失败尝试日志不等同于独立持久审计表。`GATEWAY_KMS_SIGNER_REQUEST_TIMEOUT` 默认为 `25s`，最高 `1m`；超时返回 503 并取消下游上下文，调用方必须保留同一请求 UUID 重试。

采用 AWS KMS 部署时，主网除要求 `GATEWAY_KMS_SIGNER_ALLOW_MAINNET=true` 外，还应通过 IAM 只授予目标密钥的 `kms:GetPublicKey` 与 `kms:Sign`，数据库运行账号只授予 `signer_requests` 所需权限，并通过 mTLS 或工作负载身份隔离 signer 网络。当前命令绑定一个 KMS 密钥和一个来源地址，适合热钱包出款；大量充值地址归集不能共享该单密钥实例，需要后续 HSM/MPC 或经过审计的多密钥路由实现。

在目标部署环境验收真实 KMS 密钥时，复用 `GATEWAY_KMS_SIGNER_AWS_REGION`、`GATEWAY_KMS_SIGNER_AWS_KEY_ID` 和预先登记的 `GATEWAY_KMS_SIGNER_OWNER_ADDRESS`，通过 AWS 默认凭证链提供工作负载身份：

```bash
# 默认只读取公钥并核对预期地址，不执行 Sign
go run ./cmd/gateway-kms-acceptance

# 显式执行随机挑战签名，验证实际 Sign 权限及 TRON 签名转换
go run ./cmd/gateway-kms-acceptance --sign --timeout 30s
```

也可使用 `--region`、`--key-id` 和 `--expected-address` 覆盖配置；验收总超时最高 `1m`。`--sign` 的摘要由固定验收域与系统随机数生成，不接受任意摘要或交易输入，也不构造或广播链上付款。输出仅包含验收模式、地址 SHA-256 指纹、绑定/复验结果和 UTC 时间；云服务原始错误、ARN、地址、签名与凭证不会输出。默认公钥模式的 `signature_verified=false` 表示未检查签名；只有签名模式返回 `signature_verified=true` 才证明本次实际签名闭环成功。

该命令不依赖数据库、TLS 服务或钱包余额；其通过不代表 HTTP 鉴权、幂等恢复和链上付款已完成生产验收。仓库自动测试使用本地 AWS 协议模拟服务。只有选择 AWS KMS 的部署才需配置目标密钥与身份、执行真实云验收并保留报告；该步骤不作为 v0.1 的必过项。

配置 FullNode、SolidityNode 并启动出款执行 Worker：

```bash
export GATEWAY_TRON_NETWORK='tron-nile'
export GATEWAY_PAYOUT_TRON_FULL_NODE_URL='https://primary-full-node.example,https://backup-full-node.example'
export GATEWAY_PAYOUT_TRON_SOLIDITY_NODE_URL='https://primary-solidity-node.example,https://backup-solidity-node.example'
export GATEWAY_TRON_API_KEY='从密钥管理服务注入'
go run ./cmd/gateway-payout-execution-worker
```

所有 TRON 节点 URL 环境变量都兼容单 URL，也支持最多 8 个按优先级排列的逗号分隔端点。连接错误、读取失败、响应超限、无效 JSON、HTTP 408/425/429 或 5xx 会切换到备用节点，后续请求优先使用最近成功的节点；确定性 4xx 和节点业务拒绝不会盲目切换。广播故障切换只提交数据库中同一份不可变签名 Payload，因此 txID 不变。多个端点必须属于同一网络并由部署方信任，因为同一节点 API Key 会发送给实际访问的端点。

上述配置已具备测试网签名、广播和确认链路。2026-09-27 已使用全新 Nile 专用钱包完成真实测试资产验收：[`e7f6ee9…aef39`](https://nile.tronscan.org/#/transaction/e7f6ee9ba5f10f119454d8df0a33b633ca6915a31f2847b82a1d5d25859aef39) 验证 signer 构造、签名、广播和 SolidityNode 固化确认；[`fa242e1b…cc82b`](https://nile.tronscan.org/#/transaction/fa242e1bdc988f926582b169944ddf6eeb64cac55c7e83e79d38e371385cc82b) 验证 Indexer 捕获真实 Transfer、Deposit Worker 匹配充值意图、双分录入账并生成 `deposit.confirmed` Outbox；[`86283b5f…e9ac`](https://nile.tronscan.org/#/transaction/86283b5fb90fc9aaf01162aff936df9c2c2b5ad7a89856ee972d691e87f0e9ac) 验证商户 API 创建出款、原子冻资、人工审批、私有 CA Signer、广播、固化确认和账本结算。2026-10-12 又通过 [`6fd465a…073da648`](https://nile.tronscan.org/#/transaction/6fd465a762b3d48bd01f5a4c18e6b83322bece9b9045d5072d481aef073da648) 完成了 1,000 USDT 从专用充值地址到热钱包的真实归集，并验证了归集前后固化快照与账本托管余额一致。归集后的外部 `0.000001 USDT` 尘埃转账也已被定向对账识别为链上长款工单，未自动计入商户账本。同轮还验证了交易安全过期且未上链时自动失败并原子解冻。以上只是功能性实测，不等同于生产验收；生产环境仍应为节点端点配置独立容灾与监控。

在配置钱包和远程签名器前，先执行不持有私钥、不写链的 Nile 预检：

```bash
export GATEWAY_TRON_NETWORK='tron-nile'
export GATEWAY_PAYOUT_TRON_FULL_NODE_URL='https://nile.trongrid.io'
export GATEWAY_PAYOUT_TRON_SOLIDITY_NODE_URL='https://nile.trongrid.io'
export GATEWAY_TRON_PREFLIGHT_CONTRACT='TXYZopYRdj2D9XRtbG411XZZ3kM5VkAeBf'
export GATEWAY_TRON_PREFLIGHT_EXPECTED_SYMBOL='USDT'
export GATEWAY_TRON_PREFLIGHT_EXPECTED_DECIMALS='6'
go run ./cmd/gateway-tron-preflight
```

预检会拒绝主网、过旧或超前的链头、固化高度异常以及合约元数据不匹配。Nile Endpoint 与 Faucet 信息以 [TRON 官方网络文档](https://developers.tron.network/docs/networks)和[测试币文档](https://developers.tron.network/docs/getting-testnet-tokens-on-tron)为准。出款执行进程连接 `tron-mainnet` 时还必须显式设置 `GATEWAY_TRON_MAINNET_ENABLED=true`；这只是防误操作开关，不替代发布审批、限额和审计。

## Webhook

当前投递 `deposit.confirmed`、`payout.rejected`、`payout.succeeded` 和 `payout.failed`。充值事件与充值入账同事务创建；出款拒绝事件与审批审计、余额解冻同事务创建；其他出款事件与终态账本结算或解冻同事务创建。事件信封固定为：

```json
{"id":"事件 UUID","type":"事件类型","created_at":"RFC3339 时间","data":{}}
```

出款终态事件 `data` 包含 `payout_id`、`merchant_id`、`merchant_reference`、`asset_id`、`network`、`destination_address`、`amount`、`status`、`transaction_id` 和 `ledger_transaction_id`；`payout.failed` 额外包含 `failure_reason`。`payout.rejected` 尚无链上交易，因此不包含 `transaction_id`，额外包含稳定的 `reason_code` 和 `reviewed_at`；内部审批人和审批备注只进入审计表，不向商户泄露。TRON 目的地址按商户 API 约定使用 Base58Check。

请求包含 `X-Gateway-Event-ID`、`X-Gateway-Event-Type`、`X-Gateway-Event-Timestamp` 和 `X-Gateway-Signature`。签名值为：

```text
v1=HEX(HMAC_SHA256(secret, timestamp + "." + event_id + "." + raw_body))
```

只有 2xx 响应视为成功。投递采用至少一次语义；商户必须以 `X-Gateway-Event-ID` 幂等消费。失败会指数退避并在达到上限后进入死信。

## 网络测试门槛

- 测试网：Nile 真实充值入账、商户 API 驱动的出款、专用充值地址到热钱包的归集均已完成，并验证了安全过期恢复和归集前后账实一致。
- 自动故障恢复：PostgreSQL 集成演练已覆盖出款与归集在广播、确认阶段的 Worker 崩溃接管；旧租约不能推进状态，新 Worker 只复用原始签名交易与 txID，出款终态只过账并发送一次事件，归集不修改商户账本。
- 节点容灾：2026-10-13 已以故意不可达的首选端点和 Nile 备用端点完成真实只读预检；本地故障注入另覆盖同 txID 广播在主节点 5xx 后切换，以及确定性 4xx/业务拒绝不切换。
- 节点抖动压测：显式 `soak` 测试用三个本地模拟节点反复切换可用端点，并发验证已固化读取、同一不可变签名交易广播、粘性端点切换和零全池耗尽；不访问公网、数据库或钱包。
- 数据库灾备：已完成真实 `pg_dump`、隔离库 `pg_restore`、核心表行数核对和只读资金一致性审计；恢复库只有在当前迁移版本、无 dirty 状态且无关键资金问题时才通过。
- 主网灰度：测试网持续运行、三角对账、监控告警、灾难恢复演练和外部安全审计全部通过后，才允许白名单与小额限额灰度。
- 主网不作为普通测试环境；任何主网验证都必须有明确损失上限、双人审批和停止开关。

在已迁移到最新版本的独立 PostgreSQL 测试数据库执行资金执行恢复演练：

```bash
export GATEWAY_TEST_DATABASE_URL='postgres://gateway:password@127.0.0.1:5432/gateway_recovery_test?sslmode=disable'

go test -tags=integration ./internal/payout \
  -run '^TestStoreExecutionLeaseTakeoverRecoversOriginalTransaction$' -count=1
go test -tags=integration ./internal/sweep \
  -run '^TestStoreExecutionLeaseTakeoverRecoversOriginalTransaction$' -count=1
```

该演练仅构造数据库测试资产和模拟签名交易，不访问节点、不广播，也不读取任何钱包私钥。

执行本地节点抖动压测（默认测试不会自动包含）：

```bash
go test -tags=soak -race ./internal/chain/tron/nodehttp \
  -run '^TestFailoverSoakUnderEndpointChurn$' -count=1
```

该测试会并发访问三个进程内 HTTP 模拟节点，反复迁移唯一可用端点，并校验每次广播都复用同一 payload 与 txID。

恢复备份时，先将备份恢复到与线上隔离的 PostgreSQL 实例，不要启动 API 或 Worker。备份必须来自一致性快照，并保留恢复点、备份校验和、PostgreSQL 版本及加密密钥版本等审计证据。完成恢复及核心表行数核对后执行：

```bash
export GATEWAY_DATABASE_URL='postgres://gateway:password@127.0.0.1:5432/gateway_restored?sslmode=disable'
go run ./cmd/gateway-recovery-audit > recovery-audit.json
```

该命令在单个 PostgreSQL 可重复读、只读事务中运行，不创建对账任务或修改业务状态。迁移版本不匹配或 dirty、账本/业务引用错误、托管资产短款、缺少钱包检查点、存在开放关键对账工单时会返回非零退出码；链上长款、开放告警工单和可接管的过期租约保留为告警。通过审计仍不等于允许立即切流：生产环境还需核对 RPO/RTO、恢复点之后的链上事件补扫范围、节点切换，以及签名服务和加密密钥可用性。

启动 TRON 索引器前，根据 [.env.example](.env.example) 配置节点、资产合约、扫描起点及其父区块哈希，然后运行：

```bash
go run ./cmd/gateway-indexer
```

启动充值匹配 Worker：

```bash
go run ./cmd/gateway-deposit-worker
```

索引器只读取已固化区块，不持有私钥，也不广播交易。充值 Worker 消费索引器已持久化的链事件，支持多实例并发处理。数据库迁移必须在 API 或 Worker 启动前独立完成。

## 安全边界

- 业务服务不得保存或记录明文私钥。
- 仓库内文件密钥 signer 仅限测试网；生产签名通过独立远程 signer 接口接入部署方选择的后端，AWS KMS 是可选实现，多地址归集仍需经过审计的密钥路由。
- 主网能力必须显式启用，并通过发布检查清单。
- 地址筛查、KYC、AML 与牌照责任由部署运营方根据所在司法辖区落实。
- 在安全审计、灾难恢复演练和资金对账验收完成前，不应承载真实资金。

## License

Apache-2.0，详见 [LICENSE](LICENSE)。
