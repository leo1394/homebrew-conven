# Changelog

## 1.1.7 - 2026-12-18

- Honor each service's environment-specific `localConfigEnable` and `localConfigPath` in both CLI and Guard launches.
- Validate local YAML paths inside the source configuration directory and skip Apollo reads and remote binding fallbacks for services using local configuration.
- Support mixed local and Apollo configuration in a single Guard startup while keeping routing changes in private runtime copies.

## 1.1.6 - 2026-11-03

- Prepare effective configuration and dependency inventories for selected Guard services, retaining independent configuration failures and Apollo default-cluster fallback.
- Prepare selected Linux Go build dependencies on the host and verify offline module availability before protected startup.
- Avoid duplicate Consul availability and remote registration checks in validated Guard sessions while retaining runtime health and isolation validation.
- Add workspace configuration editing with revision checks, optional per-environment kubeconfig selection, and connection source previews.
- Validate protected service ingress and support the protected dashboard viewer without changing application Kafka consumer switches.
- Recognize X-Request-Id in service logs and improve full-screen log navigation and layout.

## 1.1.5 - 2026-10-25

- Preserve application Kafka consumer behavior in ordinary CLI launches: no consumer switch injection or source guard requirement.
- Report unrestricted consumers explicitly and keep Guard network isolation separate from application switches.
- Fail early on fatal ktctl DNS/port-forward transport errors and clean up owned failed connections.
- Resolve Apollo readiness from the selected environment and add Guard host preparation and connection integration.

## 1.1.4 - 2026-10-14

- Capture timestamps for service output without application timestamps while preserving raw logs and source timestamp precedence.
- Recognize common log severity formats and default unlevelled output to INFO with explicit provenance.
- Add copyable HTTP listener addresses, a separate environment badge, and collapsed successful startup timelines to the Web dashboard.

## 1.1.3 - 2026-10-13

- Parse hour-only timezone offsets in Web dashboard log timestamps.
- Preserve filtered logs while paused and keep live and historical log sources separate.
- Show current failures independently from historical startup attempts; display zero failures in gray.
- Highlight service ports in a dedicated topology table column and align both topology panes with independent scrolling.

## 1.1.2 - 2026-10-09

- Complete missing Spring Boot HTTP policy routes during service discovery,
  preserving existing routes and failing atomically on ambiguous policies.
- Add `--prod` as an explicit environment shortcut for start and doctor, with
  shell completions and documented Spring profile configuration.
- Let Spring runtime adapters declare discovery readiness requirements while
  giving explicit registry and remote endpoint references precedence.

## 1.1.1 - 2026-09-25

- Allow remote dependency routes to reference exact connection readiness endpoints,
  keeping environment-specific checks separate from unrelated shared registries.
- Validate endpoint references and omit route-scoped checks for local or disabled
  dependencies; keep configuration source selection explicit in workspace policies.
- Add Web dashboard topology and full-screen log examples to both READMEs.

## 1.1.0 - 2026-09-21

- Include the Conven logo as the Web dashboard favicon; stop the workspace Web
  backend with `services --stop-all`, even without a business session.
- Retry transient registry observation failures within a bounded budget; restart
  the observation window after recovery without weakening fail-closed isolation.
- Add an embedded local Web dashboard and `services --diagnose`, reusing the
  current session without Node or restarting services.
- Preserve startup attempts and failure stages independently of running sessions;
  show effective routes, correlated logs and current health separately from
  startup isolation evidence.
- Protect browser service actions with local-only access, authentication and
  stale-session checks; preserve the terminal dashboard.

## 1.0.6 - 2026-09-15

- Fill recognized Go/go-zero RPC bindings missing from Apollo with current
  repository configuration, preserving Apollo values, local routing and disabled
  bindings; report configuration origins without exposing connection values.
- Synchronize changed Consul provider identities through `services --update`
  and remove stale dependency resolutions.
- Validate local Target-based RPC initialization and repair the supported
  discovery-only guard during service updates while preserving source formatting.

## 1.0.5 - 2026-09-11

- Add new command support for `conven services --update` update conven.yaml
- Add new command support for `conven services [--disable-binding | --enable-binding] svc`

## 1.0.4 - 2026-09-11

- Require a Conven-managed ktctl connection instead of treating reachable TCP
  endpoints as proof that an unrelated external tunnel is usable.
- Require ktctl's tunnel-established evidence before declaring connection
  readiness, and reject proxy Fake-IP addresses from `198.18.0.0/15` with a
  focused endpoint diagnostic.
- Keep release verification non-interactive and clarify that sudo handles
  authorization directly without Conven reading or storing passwords.

## 1.0.3 - 2026-09-07

- Harden managed ktctl startup with a pinned private kubeconfig snapshot,
  consecutive Kubernetes API readiness probes, and one fail-closed retry only
  after attempt-owned resources are safely audited and removed.
- Validate disabled go-zero bindings and required RPC client routes against the
  effective runtime configuration, while reporting startup exits separately
  from readiness timeouts with focused current-launch diagnostics.
- Improve Dashboard log navigation with case-insensitive search highlighting,
  stable content-bound selections, continuous follow, and edge-triggered
  auto-scroll while extending a held mouse selection beyond the viewport.
- Keep release gates focused on stable Go, Formula, installer, and packaging
  contracts so ordinary Conven behavior changes do not require duplicated
  Homebrew workflow assertions.

## 1.0.2 - 2026-09-05

- Make remote configuration and endpoint readiness tolerant of short network
  interruptions while preserving bounded retries and actionable final errors.
- Validate that go-zero services parse and consume the runtime `-f` path, and
  report unavailable local Go module replacements before startup.
- Keep Kafka consumers enabled by default without requiring source inspection;
  require a trusted source guard only when consumer isolation is explicitly
  requested with `SERVICE_KAFKA_CONSUMERS_ENABLED=false`.
- Apply disabled bindings only when they exist in fetched configuration, align
  status with the effective consumer state, and add static start-readiness
  diagnostics.
- Add path, service, environment, and plugin completion across Bash, Zsh, and
  Fish, with matching Homebrew stable/HEAD release smoke coverage.

## 1.0.1 - 2026-09-02

- Ship the Manifest v3 runtime contract, atomic workspace migration, multi-listener
  service model, and listener/registry runtime verification developed across the
  0.4.0-0.8.0 milestones.
- Expand typed analysis and certification across Go, Java, Python, Node.js, and
  Bun frameworks while keeping planning, orchestration, status, and dashboard
  independent of concrete framework implementations.
- Make `.conven/conven.yaml` the sole service inventory and consolidate manifest
  operations under `conven workspace`.
- Preserve guarded Kafka consumer control with the temporary default
  `SERVICE_KAFKA_CONSUMERS_ENABLED=true` until local asynchronous-workload routing
  is implemented.
- Make Dashboard `g` and `G` jump to the latest log position and resume continuous
  follow; Home remains the shortcut for the oldest retained log.
- Add typed Kratos, Hertz, Kitex, Bun.serve, Elysia, and Hono analysis with
  deterministic lockfile preparation and Consul, Nacos, or Etcd contracts.
- Keep planning, orchestration, status, and dashboard independent of concrete
  framework implementations.
- Fail closed on unguarded typed Kafka consumers while temporarily defaulting
  `SERVICE_KAFKA_CONSUMERS_ENABLED=true`; plans and status expose the effective
  guard state, and services can explicitly set `false` until unified local
  asynchronous-workload routing is implemented.
- Add typed Go standard library, Gin, Echo, Fiber, Chi, grpc-go, Flask,
  Django, Quarkus, and Micronaut analysis and runtime contracts.
- Require framework-native HOST/PORT evidence and deterministic dependency
  inputs before registry certification.
- Add typed FastAPI, Starlette, NestJS, Express, Fastify, Maven Spring Boot,
  Spring properties, Nacos, and Eureka support.
- Add framework-specific, copyable diagnostics when registration or listener
  isolation cannot be proven.
- Introduce Manifest v3 with multi-listener services, named registries,
  explicit registry identity and aliases, and per-listener health checks.
- Add atomic `conven workspace --migrate` for v1/v2 workspaces and reject old
  manifests from normal commands until migration.
- Split static Analyzer facts from Certifier trust decisions and compile typed
  services through self-registering runtime-contract adapters.
- Add listener ownership and registry-delta observation, session state v4, and
  explicit `unverified(skip-verify)` state.
- Introduce a deep runtime-contract module so planning, orchestration, status,
  and dashboard behavior no longer branch on individual frameworks.
- Separate repository analysis from trust certification; registry now matches
  static evidence and the manifest through a certifier before granting typed
  trust, while preserving atomic failure diagnostics.
- Make `.conven/conven.yaml` the sole core source of truth: service bindings
  stay under `services.*.discovery.bindings`, and disabled bindings move to
  `workspace.disabledBindings`.
- Replace the overlapping `catalog` and whole-manifest `policy` commands with
  `conven workspace --edit|--validate|--import|--reset`; initialization no
  longer creates `.conven/catalog.yaml`, and no compatibility aliases are kept.
- Keep service selection, planning, routing, listener, lifecycle, status, and
  dashboard runtime behavior unchanged.

## 0.3.3 - 2026-09-01

- Add static discovery for root Gradle Spring Boot HTTP and gRPC services,
  deterministic local-port allocation, compatible-policy selection, and
  fail-closed validation for custom Consul registration.
- Add trusted Spring Boot local isolation with repository runtime config,
  protected command-line arguments, loopback listeners, and disabled Consul
  registration.
- Add per-service listener scope with loopback as the default and
  `conven services --listen --on|--off` for explicitly allowing or revoking
  all-interface access.
- Make policy editing configure vi-family editors for two-space YAML and
  normalize leading indentation tabs before validation.
- Show listener scope in `conven status` and simplify a service with one
  declared port to `port=<number>`.

## 0.3.2 - 2026-08-28

- Make the Bash fallback installer pass Homebrew's shell style checks so bottle
  publication validates the complete tap successfully.
- Run the installer style gate in project CI and the local publisher before a
  release can create or push a tag.

## 0.3.1 - 2026-08-28

- Add a published source checksum and a SHA256-verified Bash fallback installer
  for systems whose Homebrew is too old to install the Formula. The fallback
  builds the published release with Go 1.23 or later.
- Recommend the fully qualified one-command bottle installation and document
  the Homebrew and Bash paths in the English and Chinese READMEs.

## 0.3.0 - 2026-08-20

- Add Manifest v2 with explicit local-service, endpoint, remote, disabled, and
  error dependency resolution modes, environment files, and endpoint readiness.
- Make `conven init --local` produce a minimal no-cluster workspace with no
  Docker requirement. Databases, brokers, and object storage remain external
  project infrastructure and are referenced through configured endpoints.
- Include configured endpoints in `conven status`; Conven validates endpoints
  used by selected services without owning their lifecycle.
- Keep Manifest v1 workspaces on their 0.2.x environment and dependency-routing
  behavior while adding Manifest v2 as a compatible extension.
- Add `conven services --start SERVICE --with-dependencies` to
  explicitly include transitive local services without changing default
  selection or implying infrastructure lifecycle management.
- Document the 0.3.0 local-first workflow, service runtime configuration
  contract, implementation changes, and first-use path.

## 0.2.13 - 2026-08-17

- Add a compact, color-aware Conven ASCII mark to version output, with plain
  ASCII fallback for non-interactive and color-disabled terminals.
- Add automatic source watching for services started or restarted by Conven.
  Changed services rebuild after a short debounce; compiler output is copied to
  the service log, a failed build leaves the last-known-good process running,
  and only a successful build enters the controlled process handoff.
- Replace the root-level service property files with the strict declarative
  `.conven/catalog.yaml` format and add validated `conven catalog --edit` and
  `conven catalog --validate` workflows.
- Add `conven status` as a combined workspace, service catalog, disabled RPC
  binding, and runtime-session overview.
- Show disabled RPC bindings in the Dashboard and right-align the earliest
  displayed service start time in its title.

## 0.2.12 - 2026-08-13

- Add a reusable single-selection terminal picker for ambiguous plugin and
  workspace-root policy choices while preserving the existing multi-service
  selector and confirmation behavior.
- Report every no-clobber workspace guidance file from `conven init`, shorten
  selector confirmation hints to `[y]` and `[n]`, and normalize workspace
  plugin paths and warning blocks.
- Require a name for explicitly global plugin runs, support
  `conven plugins --global --run NAME`, and select global candidates only when
  an unqualified run has no workspace plugin.

## 0.2.11 - 2026-08-13

- Initialize missing workspace generator guidance files without overwriting
  existing project files, and describe the initial direct-child repository scan
  as the first registry pass.
- Add workspace-local and user-global plugin scopes, grouped listing,
  workspace-first name resolution, and safe omitted-name execution for a sole
  workspace plugin.
- Allow `conven policy --import` without a filename, defaulting to the
  workspace-root `application.yaml` with an explicit diagnostic.

## 0.2.10 - 2026-08-12

- Refine Service Selector selection styling: selected services outside the
  cursor now use bold green text without a background, the active selected row
  keeps white text on a red background, and the selection marker changes from
  `[x]` to `[✔︎]`.

## 0.2.9 - 2026-08-12

- Add the global `-C <path>` option before the command to run Conven as if it
  started in another working directory; update the man page and Bash, Zsh, and
  Fish completions for the new option.
- Change `conven --version`, `conven -v`, and `conven version` to print the
  version, release date, and canonical project URL as exact two-line output.

## 0.2.8 - 2026-08-12

- Add Homebrew bottle CI for macOS and Linux through `brew test-bot` and
  `brew pr-pull`, using GitHub Releases for bottle assets.
- Recommend the one-command, formula-scoped trusted install
  `brew install leo1394/conven/conven`; matching bottles no longer require Go
  on the client.
- Allow `--apply --bottle` to reuse the immutable source tag left by an earlier
  plain `--apply`, both before and after its Formula finalization completes.
- Service Selector 改用终端 alternate screen，确认或取消后不再把每次选择过程留在主屏
  scrollback；已选服务使用绿色背景，当前光标指向的已选服务使用红色背景，选中数量
  使用绿色高亮。操作提示精简为 `f`/`A`、Enter 和 `q`/Esc，原有方向键、`j`/`k`
  与 `F` 快捷键继续可用；空选择提示使用红色高亮。
- 二次确认改为明确的 `y`/`yes` 继续与 `n`/`no` 取消，大小写不敏感；无效输入会清空
  后重新询问，初次询问后最多重试三次，超限后终止启动。Selector 中 `q`/Esc 的取消
  行为保持不变。
- ktctl 在 Kubernetes Pod CREATE 请求返回 EOF 且进程错误地以成功状态退出时继续
  fail-closed：不自动重试、不保留连接租约，并明确提示远程 shadow pod 状态未知及需要
  检查的 namespace，避免输出具有误导性的 `exit status 0`。

## 0.2.7 - 2026-08-11

- 新增 `conven services --cleanup`：执行 `services --stop-all` 后清理当前 workspace 的
  构建产物和服务日志，保留运行配置与共享连接日志；存在 session、并发命令、symlink
  或越界路径时拒绝清理。
- 改进 CLI 参数诊断：Go `flag` 生成的未知参数、缺少参数值、非法值和帮助选项统一
  使用 `--name`；restart 收到 `--dev`、`--test` 或 `--env` 时，会在参数错误前高亮
  提示复用当前 session 环境，并给出对应的 `services --start` 用法。合法短选项
  `-h`、`-v` 保持不变。
- Dashboard 底部操作提示保持黄色，提示两侧的分隔线改为白色，与顶部一致。
- `services --start` 遇到可信运行 session 时，会先校验替换计划，再在交互终端提示
  `Stop then start` 或默认 `Cancel`；非 TTY 保持 fail-closed。确认后会在 workspace 锁内
  复核 session，若已变化则拒绝替换；配置匹配且 endpoints 可达的 managed ktctl lease
  会直接复用，不中断连接。

## 0.2.6 - 2026-08-11

- Dashboard 超出终端宽度的长日志按视觉行自动换行，不再用省略号隐藏内容，滚动和
  搜索可进入同一条日志的续行。Banner 顶部分隔线和字段标签改为白色，服务数量数字
  使用绿色，底部操作提示居中并使用黄色高亮。
- 交互式 `services --restart` 默认打开 Dashboard，非 TTY 时完成后返回；restart 新增
  显式 `--dashboard`，与 `--tail` 同时出现时以最后一个模式参数为准。

## 0.2.5 - 2026-08-11

- 调整日志查看语义：新增 `services --dashboard [service...]` 全屏查看器，并支持等效的
  `services --logs --dashboard [service...]` 别名；logs 下同时出现 `--dashboard` 与
  `--tail` 时以最后一个模式参数为准。固定 banner 下由应用最多保留最近 10,000 行
  聚合日志，并支持方向键、PgUp/PgDn、Home/End、`g`/`G` 滚动以及 `/`、`n`/`N`、
  Esc 搜索；Dashboard 搜索不依赖终端 scrollback。
  `services --logs --tail` 及 start/restart 的显式 `--tail` 改为使用终端主屏幕的 Plain
  持续日志流，可由原生 Command+F 搜索。交互式 start 默认打开 Dashboard，非 TTY
  start 默认返回；restart 默认返回且仅在显式 `--tail` 时连接 Plain 日志流。
- 将中英文 README 从实现手册重构为精简的开源产品门户，突出选择性本地编排、
  local/remote 混合路由、fail-closed 隔离边界及两条快速上手路径；完整命令细节继续由
  `conven help` 和 `conven(1)` 承载。

## 0.2.4 - 2026-08-11

- 修复合法整数 YAML mapping key 被本地隔离 guard 和 External Consul dependency
  preflight 全局拒绝的问题。整数 key 仅作为不透明业务数据保留；guard 路径及
  `discovType`、`consul` 等受检查字段仍只接受字符串 key，并继续 fail-closed 拒绝
  merge、自定义或 binary tag、其他类型 key、重复 key 和文本等价的类型冲突。
- 参照 Git 的顶层帮助结构精简 `conven --help`，按使用场景展示带说明的常用命令，
  将服务选择和 restart 行为说明收敛到 `conven services --help`；未知顶层命令会给出
  Git 风格的相似候选，但不会自动执行猜测结果。新增 `conven help <command>` 作为
  各公开命令详细帮助的统一入口，并为 `services` 动作补充用途说明及三种 shell 补全。
- 新增 `conven(1)` 系统手册，Homebrew 0.2.4 stable 和 HEAD 安装后均可通过
  `man conven` 查看完整命令、运行目录、环境变量和本地隔离安全边界。
- 修复 connection readiness 取消与连接进程同时退出时的清理 TOCTOU；仅在确认整个
  PID/PGID 已消失时归一为成功，真实残留进程组仍按 fail-closed 返回恢复状态。

## 0.2.3 - 2026-08-11

- 改进 ktctl connection 失败诊断：观察实际启动命令的退出状态，并在提前退出或
  readiness 超时时输出清理前的 endpoint 状态和去除控制字符后的 ktctl 日志尾部；
  日志不做凭据脱敏且只对内置 ktctl 自动输出。短超时会给出 120 秒 pod 创建、30 秒
  端口转发和 240 秒总预算建议。`POST /pods` EOF 结果不明确，继续 fail-closed，
  不自动重试。
- HTTP 服务的本地隔离输出现在将分离的 `host` 和 `port` 合并为完整 loopback
  监听地址；仅修正计划、启动校验和日志展示，不改变配置物化及隔离规则。
- 修复 macOS 回滚测试的时序竞态，并兼容新版 Homebrew 对 Formula 测试文件覆写的
  保护，恢复 stable/HEAD Formula 测试。

## 0.2.2 - 2026-08-11

- `conven plugins --install` 遇到同名插件时只在交互终端询问是否覆盖；仅 `y/yes`
  原子替换，其他输入取消，非 TTY 环境 fail-closed 保留原文件。新增
  `conven plugins --remove NAME`，按规范化名称删除一个真实普通插件，并同步三种 shell
  completion 和中英文文档。
- 破坏性变更：所有 `kind` 非空的本地服务都必须解析到 policy-backed 隔离契约；只有
  `kind` 为空的 runner-only 服务可继续单独使用 `localEnv`。最终 guard 强制关闭适用的
  服务注册、将 listener 限制为 loopback，并在启动前复核物化结果；当前可信语义限定为
  go-zero Consul application 根节点的 `discovType: ""`、RPC `listenOn` 和 HTTP `host`。
  Run argv 只允许 executable 加一个受信 `-f`；目录模式同时 guard local profile 的
  `config-local.yaml` bootstrap→application 链。Guard 文件路径逐级拒绝 symlink；兼容
  application 和受 guard 保护的 YAML 拒绝 merge、自定义 tag、非字符串及重复 key
  等解析歧义。
- 区分 manifest 声明的 `Declared remote dependencies` 与最终配置中检测并验证的
  `External Consul dependency preflight`，计划输出不再用 `via registry` 暗示传输方式。
  预检当前只识别已知 go-zero YAML 结构并调用明文 HTTP Consul health，不支持 ACL、
  TLS 或其他认证；预检通过后不会改写远程数据库、Kafka、RPC client 或后台 job 配置。
- 对 `connection.driver: command` 采取 fail-closed：底层配置模型仍可解析该 driver，
  但因无法证明任意 command 不建立反向入站 route，`doctor`、start dry-run、start 和
  restart 都会在修改进程前拒绝它；本地服务编排只接受 `none` 或内置 `ktctl` connection。

## 0.2.1 - 2026-08-07

- 破坏性变更：将 workspace、manifest、配置和运行时环境变量完整迁移为 `.conven`、
  `.conven/conven.yaml`、`~/.conven/config` 和 `CONVEN_*`；旧命名不再作为运行协议使用。
- 将用户级配置、共享连接 registry 和插件统一收敛到
  `~/.conven/{config,state/connections,plugins}`，不再读取 `CONVEN_STATE_HOME`、
  `XDG_STATE_HOME` 或创建 `$HOME/.local/state/conven`，也不迁移旧用户状态目录；连接
  状态路径逐层拒绝符号链接并强制使用 `0700` 权限。
- 新增 `conven plugins --install <python-file>|--list|--run`，从本地文件以非覆盖方式
  安装用户插件；保留通用内置插件的嵌入与 `init` 安装机制，但不在 Conven 仓库或
  二进制中打包项目专用脚本。执行时传入规范 workspace 路径并原样转发插件参数和
  终端输入输出，`--workspace` 保留给 Conven 且不可被覆盖。
- 重排 services 运行输出：绿色 `==>` 只标识阶段，二级详情使用无色缩进，青色只标识
  服务名和关键值，黄色与红色分别专用于告警和失败。
- 修复交互式 `sudo -v` 被放入后台进程组后密码明文回显且无法完成认证的问题，并增加
  密码隐藏提示与认证完成反馈。

## 0.2.0 - 2026-08-07

- 将项目、Homebrew tap、Formula 和 CLI 从 `homebrew-loom`/`loom` 改名为
  `homebrew-conven`/`conven`，并为旧 tap 中的 `loom` Formula 增加跨 tap 迁移映射。
- 继续兼容既有 `.loom` workspace、`.loom/loom.yaml`、`~/.loom/config`、`LOOM_*`
  环境变量和用户级 `loom` 状态目录；本次只迁移外部品牌与命令，不迁移持久状态协议。

## 0.1.1 - 2026-08-07

- 增加磁盘空间检测
- 日志增加高亮显示

## 0.1.0 - 2026-08-07

- 将服务操作统一收敛到 `loom services`，动作参数必须是其后的第一个
  参数，并且必须且只能指定 `--list`、`--registry`、`--status`、`--logs`、`--start`、
  `--restart`、`--stop`、`--stop-all` 之一。旧的 `loom looming` 以及顶层 `list`、
  `discover`、`status`、`logs`、`start`、`restart`、`stop` 命令不再接受。
- 破坏性变更：移除 `services --start`、`services --restart` 和 `services --logs` 的
  `--follow`，统一改为布尔开关 `--tail`，旧参数不再接受。
- 破坏性变更：移除 `services` 和 `doctor` 的 `--workspace` 和 `--config`，并停止把
  `LOOM_WORKSPACE` 作为 CLI 工作区覆盖。工作区仅从 cwd 向上发现最近的
  `.loom/loom.yaml`；最近的 `.loom` 若不完整则直接报错，不回退到父工作区。
- 用户 HOME 下的 `~/.loom` 专用于全局配置，不作为 workspace 边界；`loom init`
  会拒绝直接在 HOME 初始化，避免本地与全局 `.loom/config` 指向同一文件。
- 本地服务仍会收到 Loom 注入并覆盖继承值的 `LOOM_WORKSPACE`，用作当前
  工作区绝对路径的只读元数据。
- 增强 `loom init`：首次初始化会扫描 workspace 的一级子 Git 仓库；新增可扩展的
  `RepositoryAnalyzer` seam，以及 `go-root-module`、`go-subdirectory-module` 两个
  analyzer，分别识别根目录和 `go/` 子目录中的 Go main module。除 `path`、
  `workdir`、`build`、`run` 外，还会通过 Go AST 保守提取 go-zero HTTP/RPC kind 和
  显式 YAML tag 对应的 RPC client binding 候选；多个 analyzer 同时命中会明确报冲突。
  无强匹配时回退
  `examples/application.yaml` 内置示例；语法未完成或缺 module directive 的 WIP
  仓库只会被跳过，不阻断其他仓库。init 通过原子 no-replace 发布，重复执行及并发
  创建都不会覆盖已有 manifest。
- 添加 `loom services --registry [--prune]`：从 workspace 子目录调用时仍扫描
  workspace 根目录，按仓库路径增量添加 service；对已有同路径 service 只补缺失的
  `kind` 或整段缺失的 `discovery`，人工非空字段、runner 和 YAML 注释优先。默认保留
  扫描中缺失的条目，`--prune` 显式同步删除，并在依赖将失效时拒绝写入。
- discovery 从同一份 manifest 源 bytes 解码合并，最终 YAML 严格校验后还必须与已
  校验的强类型 candidate 完全一致，防止 YAML `<<` merge key 使 prune 表面成功但
  语义未生效。紧邻 rename 前会 best-effort 复查 same-file 与源 bytes，已检测到冲突
  时中止；该检查不是对任意外部 writer 的线性化 CAS，仍存在极窄的 check/rename
  窗口。为避免原子 rename 替换链接本身，拒绝符号链接 manifest。
- 明确自动发现只推导可信运行入口及少量静态描述，不推断端口、完整依赖图、环境
  变量、Apollo 凭据、公司 policy 或集群连接；被发现不代表服务已具备端到端联调配置。
- 添加 `loom policy --edit` 和显式破坏性的 `loom policy --reset`。前者只在
  临时草稿通过严格校验且源 manifest 未发生已检测到的并发变化后原子发布；后者可从
  只读仓库扫描重建缺失、损坏或需要重置的中央 manifest，零匹配时拒绝覆盖。重置
  前及被拒绝的已变化草稿会以私有权限保存在 `.loom/backups/`，且不会写入子业务仓库。
- 添加 `loom policy --import <yaml-file> [--edit]`：把本地生成的完整 Loom v1 manifest
  原始 bytes 整体发布到当前 workspace，或先在不修改源文件的私有草稿中审阅。相对
  源路径从调用 cwd 解析，旧 manifest 会先备份；该动作不做字段级 merge。Schema 和
  语义校验成功不代表服务可运行，导入后仍需执行 doctor、start dry-run 和业务验证。
- 移除内置的项目专用 policy 模板及 `loom policy --use-template`，避免项目配置被打包进
  源码、示例或二进制；项目生成器输出统一通过 `loom policy --import` 显式导入。
- 将 `.loom/loom.yaml` 扩展为集中式 workspace 自描述：新增 workspace/service policy、
  `policies.*.drivers/config/process/routing`、service `kind/discovery/config` 和 dependency
  `binding/port`。发现得到的 service 描述只写中央 manifest；init 另在中央
  `.loom/.gitignore` 合并 runtime 规则，不向子业务仓库写 Loom 配置。
- 添加 `repository`、`apollo` config source 和 `yaml-overlay` materializer：从只读
  service 配置源复制/获取 application，在 staging 中应用 policy、server、service 和
  dependency patches，校验后原子发布到
  `.loom/runtime/current/configs/<service>`。支持 policy 追加进程环境与 argv。
- 添加 policy 驱动的本地/远程 YAML 路由：选中的 dependency 可按 `binding` 和具名
  `port` 替换为本地 target，未选中的 dependency 可保留 Consul/Apollo 远程发现配置；
  现有 `localEnv`/`remoteEnv` 契约继续支持。
- 添加类 Git 的本地 `.loom/config` 与全局 `~/.loom/config` 管理，以及
  `ktctl.path` 可执行文件和 `ktctl.kubeconfig` 凭据路径覆盖配置。
- 为 `services --start` 和 `doctor` 添加 `--dev`、`--test` 环境快捷参数；同值 `--env`
  可组合，冲突值会在启动 workspace 前报错。
- 明确支持 `KTCTL_KUBECONFIG`；sudo 连接使用 PATH 解析后的 ktctl 绝对路径，最终
  通过 `sudo -n <ktctl> --kubeconfig <file> ... connect` 启动。
- 添加 `loom services --restart`：无 service 参数时仅重启源码或解析后的运行/配置计划
  已变化的本地服务，显式传入 service 时强制重启指定服务。restart 复用固定
  `current` 和共享连接，只重新物化、prepare/build/start 目标；未变化服务的 artifact、
  config 和日志保持不动，目标日志追加 restart marker。
- 添加 `runner.runWorkdir`：prepare/build 继续使用 `runner.workdir`，服务进程与
  `command` 健康检查使用独立的模板化运行目录；相对路径基于 service 目录解析，
  目录可由 prepare 创建。启动前会验证目录，restart 在停止旧进程前完成验证，且
  run workdir 会纳入计划 fingerprint。
- 添加 manifest 驱动的多语言本地服务启动流程。
- 将 workspace 状态固定到 canonical workspace 的 `.loom/runtime`，移除 workspace
  hash、历史 `runs/<run-id>` 和 `workspace.stateDir`。fresh start 在锁和进程身份校验后
  重建 `current`；stop 和失败回滚保留诊断文件，restart 原地复用。用户状态目录仅保留
  跨 workspace 的小型 connection registry。
- 明确 `services --start --dry-run` 只做本地只读静态计划校验，不创建/清理 runtime，
  不访问 Apollo、不建立网络连接，也不执行 materialize、prepare、build 或服务命令。
- 添加本地/远程依赖环境变量路由和 ktctl 连接配置。
- 添加无 service 参数时的 PathPicker 多选与显式确认。
- 添加 `services --list`、`--status`、`--stop`、`--logs`，以及独立的健康检查命令
  `doctor`。
- 添加 `--tail` 全屏日志 Dashboard，可由 `services --start`、`--restart` 或 `--logs`
  使用：固定展示 workspace/environment、已启动服务、
  manifest 声明端口快照和当前 LAN IPv4，剩余区域持续聚合日志；支持窗口 resize、
  ANSI 控制序列净化，以及通过 `q`/`Ctrl-C` 脱离而不停止服务。非 TTY 或管道输出
  降级为带 `[service]` 前缀的普通文本流。
- 添加循环依赖分组启动，以及上下文取消时的进程组清理。
- 添加当前用户状态目录内的共享连接租约、陈旧租约回收和显式强制恢复。
  `services --stop-all` 与 `services --stop --all` 进入同一清理路径，只释放当前
  workspace lease，并仅在没有其他活动 lease 时终止 ownership 记录确认的 ktctl
  connection；同时为 `Owned=false` 且 `Managed=false` 的外部 ktctl/网络可达性只清理
  session 引用，不会被 Loom 终止。
- 添加 PID/PGID/启动身份校验，并支持 sudo 连接的授权刷新。
- 添加 Homebrew HEAD Formula 及包含全部 `services` 动作的 Bash、Zsh、Fish 补全。
