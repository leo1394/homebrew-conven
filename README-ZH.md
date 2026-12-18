# Conven

[English](README.md) | **简体中文**

[![CI](https://github.com/leo1394/homebrew-conven/actions/workflows/ci.yml/badge.svg)](https://github.com/leo1394/homebrew-conven/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

![Conven——解决本地开发与集群环境隔离的痛点](assets/conven-banner-zh.png)

> **安全可验证的本地服务编排**
>
> 只跑你改的，其余走集群，且启动前必须通过隔离检查。

只改几个服务，不必在本机启动整套系统。Conven 让你明确选择正在修改的服务在本地运行，
其余依赖通过显式路由连接开发集群。对于支持的类型化服务，注册、监听和运行时配置的
隔离检查必须在启动前通过。生成配置始终保存在服务源码仓库之外。

- **启动最少服务：** 只运行当前改动涉及的服务。
- **保留真实拓扑：** 本地服务可以继续访问远程 RPC、数据库、Kafka、配置中心
  和其他开发环境依赖。
- **先检查，再启动：** 对于支持的类型化服务，无法确认注册、监听或运行时配置
  隔离时，直接拒绝启动。
- **不限开发语言：** prepare、build 和 run 都是 argv 数组，并非 Go 专用钩子。

## 为什么使用 Conven

在笔记本上启动整套微服务通常很慢，也没有必要。只启动一个服务虽然更快，
但配置、服务发现、本地路由、日志和进程清理往往会变成一组项目专用脚本。

Conven 将这些约定集中到一份经过确认的 workspace manifest 中：

```mermaid
flowchart LR
    M[".conven/conven.yaml"] --> P["编排计划 + 安全校验"]
    P --> R[".conven/runtime/current"]
    R --> A["本地 API"]
    R --> B["本地 RPC"]
    E["已配置的本地 Endpoint"] --> A
    E --> B
    A -->|"127.0.0.1"| B
    A -->|"ktctl + 远程服务发现"| D["开发环境依赖"]
    B -->|"ktctl + 远程服务发现"| D
```

源码仓库仍然只用于编辑代码。运行时 YAML 副本、构建产物、日志和 session 状态
都位于 workspace 的 `.conven/runtime` 下。

## 安全设计

对于声明了 `kinds: [http]`、`kinds: [rpc]` 或多个 listener 的服务，只有可信
Adapter 能验证最终
运行计划时，Conven 才会启动：

- 已禁用远程服务注册，或该服务类型明确不需要注册；
- 服务监听地址使用声明的范围，默认绑定到 loopback IP；
- run argv 指向 Conven 保护的运行时配置；
- 集群连接不会建立从集群到本机的入站路由。

任何证明缺失或含糊时，启动都会按 fail-closed 原则失败。Analyzer 只提取源码事实，
Certifier 将事实与唯一匹配的 Policy 编译为可信运行契约；核心编排只消费该契约，
不按框架分支。启动后还会验证 listener 归属和注册中心增量。完整的框架、配置交付与
注册中心支持范围见[类型化服务支持矩阵](docs/typed-service-support-zh.md)。Conven 能
验证运行计划和可观察结果，但无法证明任意二进制一定会遵守传入的参数。

typed service 默认只监听 loopback。如果需要让同一局域网内的其他设备访问某一个
服务，可只为该服务显式开放所有网卡：

```yaml
services:
  portal-api-service:
    kinds: [http]
    network:
      listen: all-interfaces
```

Conven 会为该服务强制写入 `0.0.0.0`，并在启动计划中输出警告。`0.0.0.0` 表示主机
所有网卡，并非只开放局域网网卡；最终可达范围仍由系统防火墙和网络环境控制。本地服务
路由和健康检查仍使用 `127.0.0.1`。不配置 `network.listen` 或显式设为 `loopback`
时保持默认的仅本机访问；不接受任意自定义监听地址。

也可以通过 services 命令按服务开关：

```bash
conven services --listen --on portal-api-service
conven services --listen --off portal-api-service
```

命令会原子更新 `.conven/conven.yaml`，但不会隐式重启正在运行的进程。新的监听范围在
下一次 `services --start` 或 `services --restart` 时生效。

Conven 内置的 materializer 只将生成的 YAML 写入
`.conven/runtime/current/configs/<service>`，不会覆盖仓库内的 YAML。fresh start
会先核验已保存的进程身份和运行目录，再清理 `current`。stop 和 rollback 在向
进程组发送信号前，也会验证 PID/PGID 的归属。如果无法确认清理完成，Conven
会保留 session，并阻止下一次 fresh start。

> **本地服务隔离不等于数据隔离。** 本地服务仍会使用运行时配置中的远程
> 数据库、Kafka、未选中的 RPC 客户端和后台任务，因此可能写入数据或消费消息。
> Conven CLI 不隔离 Kafka 消费，本地服务可能加入共享远程消费组。
> CLI 不解释 `SERVICE_KAFKA_CONSUMERS_ENABLED`，不注入消费开关，也不要求源码 guard。
> 业务配置及继承的环境变量仍按应用自身语义生效。Conven 不修改业务源码；
> Guard 的网络防护是独立能力。
> 隔离的 topic/group 路由尚未实现。独立凭证、topic 和 read/group ACL 是需手动配置的
> 纵深防护；Conven 不会写入集群 ACL。

未声明 `kinds` 的 runner-only 服务不具备相同的 Adapter 安全保证。项目自定义的
`prepare` 和 `build` 命令也会以当前用户权限运行，并可能修改其工作目录。

## 安装

### Homebrew（推荐）

```bash
brew install leo1394/conven/conven
```

安装完成后，升级可以直接使用短名称：

```bash
brew update
brew upgrade conven
```

### Bash

如果本机 Homebrew 版本过低，无法安装 Formula，可通过 Bash 构建并安装已发布
版本：

```bash
curl -fsSL https://raw.githubusercontent.com/leo1394/homebrew-conven/master/install.sh | bash
```

Bash 安装需要 `curl`、`tar` 和 Go 1.23 或更高版本。脚本会使用仓库发布的
SHA256 清单校验源码归档，构建 Conven，并安装到 `~/.local/bin`。如果脚本提示
该目录不在 `PATH` 中，请按提示添加；再次执行同一命令即可升级。也可以指定版本
或安装目录：

```bash
curl -fsSL https://raw.githubusercontent.com/leo1394/homebrew-conven/master/install.sh | CONVEN_VERSION=1.0.4 bash
curl -fsSL https://raw.githubusercontent.com/leo1394/homebrew-conven/master/install.sh | CONVEN_INSTALL_DIR=/absolute/bin bash
```

Conven 支持 macOS 和 Linux。Homebrew 和 `install.sh` 只安装 Conven，不自动安装
项目使用的语言运行时和包管理器。只有环境使用 `ktctl` connection driver 时才需要
安装 `ktctl`；匹配 Homebrew bottle 时，客户端不需要安装 Go。建议同时安装
`kubectl`，用于快速执行 Kubernetes API 就绪探测，并且它是 ktctl Pod CREATE EOF
受控单次恢复的必要条件；缺少时 Conven 会使用只读 `ktctl birdseye` 探测就绪状态，
但在该恢复路径保持失败关闭。每次启动受管 ktctl 前，Conven 会要求 Kubernetes API
连续三次探测成功。它会把选中的 kubeconfig 一次性读取到权限为 `0600` 的私有快照，
使门禁、恢复及两次启动不会因源文件变化而切换到其他集群。每次启动都会附加唯一的
ownership label 和 annotation。若 ktctl 在创建 Pod 时因 EOF 退出，只有明确观察到并按
UID 前置条件删除该次尝试拥有的资源，且按精确名称和 UID 确认资源已消失，即使标签被
修改也不会误判，Conven 才会再次执行稳定性门禁并最多重试一次；空结果或含糊结果会
保持失败关闭。受管启动强制使用本地时间并禁用 ktctl 的 namespace 级过期资源清理，
避免就绪探测和连接启动额外创建校时 Pod，也避免删除其他用户的 ktctl 资源。

## 快速上手

### 从 0 开发：没有集群和远程依赖

先创建 `local` 环境并查看当前可用的 Service：

```bash
cd /path/to/workspace

conven init --local
conven services --list
```

明确启动多个本地服务时直接列出名称；需要递归加入
本地 Service 依赖时使用显式选项 `--with-dependencies`：

```bash
conven services --start user-svc order-svc
conven services --start order-svc --with-dependencies
```

默认只启动显式选中的 Service。将本地 Service 所需的连接地址声明为环境 Endpoint，
再映射给使用它的 Service：

```yaml
environments:
  local:
    connection:
      driver: none
    endpoints:
      postgres:
        protocol: tcp
        address: 127.0.0.1:5432

services:
  order-svc:
    path: services/order-svc
    runner:
      run: [go, run, ./cmd/order-svc]
    dependencies:
      postgres:
        env:
          DATABASE_URL: postgres://dev:dev@${dependency.address}/app
```

Conven 会在启动 Service 前检查其引用的 Endpoint。只有一个环境时无需反复传
`--env local`：

```bash
conven doctor --env local
conven services --start user-svc order-svc
conven status
```

完整步骤见
[纯本地新手手册](docs/getting-started-local-zh.md)。

### 使用已有 Conven 配置的项目

如果项目已经提交 `.conven/conven.yaml`：

```bash
cd /path/to/workspace

conven doctor --test
conven services --start --test portal-api-service partner-service visit-plan-mgr-service
```

1.0 使用 Manifest v3。旧的 v1/v2 workspace 需要先停止运行中的 session，再执行
`conven workspace --migrate`；Conven 会在备份和完整校验后原子替换 manifest。
无法证明 registry identity、runtime 或 Policy 时迁移会整体失败并保留原文件。

请将示例服务名替换为 `conven services --list` 输出的名称。在交互式终端中也可以
省略服务名，通过选择器选择。启动完成后，Conven 默认打开 Dashboard。按 `q`
或 `Ctrl-C` 只会退出查看，服务会继续运行。
![Conven services Dashboard](assets/conven-services-dashboard-snapshot.png)

需要显式停止整个 workspace session：

```bash
conven services --stop-all
```

### 首次接入项目

在包含各服务仓库的目录中运行 `init`：

```bash
cd /path/to/workspace

conven init
conven workspace --validate
conven services --list
conven workspace --edit

conven doctor --dev
conven services --start --dev --dry-run portal-api-service partner-service
conven services --start --dev portal-api-service partner-service
```

`init` 会完成首次一级子仓库 registry 扫描，并初始化以下文件：

| 文件 | 用途 |
| --- | --- |
| `.conven/conven.yaml` | 定义环境、服务、Policy 和运行行为的规范 workspace manifest。 |
| `CONVEN-WORKSPACE-POLICY-GENERATOR-AI-SPEC.md` | 用于实现 workspace Policy 生成器插件的 AI 可读规范。 |
| `README.md` | 介绍生成文件和 Conven 工作流的 workspace 本地快速上手文档。 |

每个文件仅在缺失时创建；已有普通文件保持不变。`.conven/conven.yaml` 是唯一服务清单。
`init` 和后续的 `services --update` 只做静态扫描，不运行构建、不访问网络；它们记录
可以证明的 runner、listener、注册代码、binding 和健康检查，并从 `18080` 开始为新服务
分配最低未占用端口，已有端口不重新编号。已支持框架但证据不足时更新原子失败，
完全不支持的仓库则以具体原因列入 skipped repositories。

新增 Go/go-zero 服务缺少 `flag.Parse()` 时，`services --update` 会在交互终端中询问
是否补入。仅回复 `y` 才修改源码并重新扫描；回车、`n` 或非交互执行均不自动修改。
只修复可确定插入位置的简单入口，保留原格式；已确认的源码修改不会因后续检查失败而撤销。

`services --update` 同时按配置指定的 application YAML 同步依赖：移除已注释或删除的
binding 及其依赖路由，保留已有显式路由，为新匹配的 provider 在 dev/test 中默认声明
remote。配置文件缺失时提示并保留依赖；YAML 错误时整次更新失败。修改在下次启动或
重启时生效。

无法匹配 provider 的 RPC binding 会显示调用方、binding、application 路径和 Consul key，
并保留远端配置；加入对应 provider 仓库后，再次 update 会自动补齐依赖和环境 resolution。
对于 go-zero 的 target-only 本地路由，update 还会自动为简单的
`if c.Rpc.DiscovType != ""` 初始化条件补上 `c.Rpc.Target != ""` 分支，报告源码文件与
行号，保留原格式，重复执行不再修改。复杂条件只诊断、不自动编辑。启动前会根据生成的
本地 target 配置检查依赖该 binding 的客户端初始化条件。

当远程依赖使用的地址与共享注册中心不同时，可通过
`environments.<env>.resolutions.<service>.<dependency>.readiness` 显式引用当前环境
`connection.readiness` 中的 endpoint 名称，例如 `readiness: [directory-test]`。
被引用的检查仅用于对应远程路由；不会通过消费者的注册中心类型猜测依赖地址。provider 改为本地
启动或路由禁用后不再检查，不必修改其他服务使用的共享注册中心地址。

配置来源由选定 policy 明确声明，不从项目自定义 bootstrap 字段推断。
自定义字段及环境选择留在 workspace policy；多个 policy 兼容时需显式绑定。

Go/go-zero + Apollo YAML 服务修改仓库配置后，执行 `conven services --update`，再
`conven services --start`。启动时仅为 Apollo **完全缺失**的已识别 RPC binding 补入
仓库配置；Apollo 已有值（包括空值）仍优先，本地路由和禁用规则不变。此机制不覆盖
Apollo 获取失败，也不把连接配置复制进 manifest；可用 Policy 的
`config.bindingFallback.mode: disabled` 关闭。已运行服务需要重启才能应用配置。

Conven 支持 Go、Spring Boot、Python、Node.js 和 Bun 的常见 HTTP/RPC 框架，以及
passive、Kubernetes DNS、Consul、Nacos、Eureka 和 Etcd 契约。它不会猜测完整业务
依赖图、公司 Policy、凭据或集群连接信息。具体边界和修复示例见
[类型化服务支持矩阵](docs/typed-service-support-zh.md)与
[服务运行时配置契约](docs/service-runtime-config-contract-zh.md)。

如果项目维护了 Policy 生成器，请安装后运行唯一的 workspace 插件，或显式指定名称。
首次运行前还需按生成的 AI 规范补全 workspace 专用的 `conven-generator.json`；`init`
不会猜测环境或连接策略：

```bash
conven plugins --install ./generate-workspace-policy.py
conven plugins --run --output
conven workspace --import --edit
```

Conven 当前不内置任何项目专用插件。`workspace --import` 会验证并替换完整 manifest，
并非 YAML merge。

## 一次启动如何完成

1. 查找最近的 `.conven/conven.yaml`，并解析选中的环境。
2. 选择服务，解析每条 dependency edge，并按依赖顺序生成启动分组。
3. 验证本地 Service、Endpoint、remote、disabled 路由，以及隔离契约、运行时配置消费、
   本地 module replacement、命令和路径。
4. 检查被引用的外部 Endpoint 是否就绪。
5. 复用或建立环境连接，在 `.conven/runtime/current` 生成运行时配置。
6. 执行 prepare、build、start 和 health check，再验证 listener 归属与注册中心增量，
   最后记录状态和聚合日志。

### 配置物化顺序

第 5 步按两条相互关联的链路完成。以下 `runtime/current/application.yaml` 是单个服务
运行时配置副本的简写；实际文件位于
`.conven/runtime/current/configs/<service>/application.yaml`。Apollo 整体替换只作用于
这份受保护的运行时副本，不会覆盖仓库文件。

使用 Apollo 策略时，先读取当前环境的 bootstrap。若 `localConfigEnable: true`，
按业务进程工作目录解析 `localConfigPath`，使用配置源目录内的 YAML 文件作为基线。
文件缺失、越界或使用符号链接会阻止启动。此分支跳过 Apollo 读取和远端缺失字段补入，
仍会在运行副本上应用路由和安全约束。普通模式和保护模式遵循同一规则。
`PROFILE_ACTIVE=local` 表示读取运行副本，原始来源可能是仓库或 Apollo。

未设置或关闭本地开关时，Apollo 分支使用以下顺序。

```text
仓库 resources/application.yaml
  → Apollo application.yml 整体替换
  → 从仓库补入 Apollo 缺失的已识别 RPC binding
  → Conven manifest patches
  → runtime/current/application.yaml
  → Consul preflight
```

当 Apollo `application.yml` 作为运行时基线时，patch 和安全 guard 按以下顺序应用：

```text
Apollo application.yml
  → repository binding fallback（仅缺失键）
  → policy patch
  → server patch
  → services.portal-api-service.config.patches
  → dependency routing patch
  → workspace.disabledBindings（仅处理实际存在的 binding）
  → 本地隔离 guard
  → runtime/current
```

第二条链路同时表示覆盖优先级：后面的 patch 基于前一步结果继续处理；
`services.portal-api-service.config.patches` 是服务级 manifest patch 的具体示例。
`workspace.disabledBindings` 表示禁用请求，不会创建缺失的 binding，也不代表应用代码
已经支持禁用该客户端。编译前，go-zero adapter 会逐一检查所选服务的源码，确认客户端
初始化有可选配置保护，或配置字段确实未使用。无条件初始化或无法确认时，报告服务、
binding 和源码位置并停止。go-zero 中清空 `discovType` 不等于禁用：没有保护时仍会
进入直连或 Etcd 初始化。禁用 binding 中残留的 `target`、`endpoints`/`endpints`、
Etcd hosts/key 会被拒绝，必须明确移除，不能用假地址代替。不支持的 adapter 不能
认证已声明客户端的禁用能力。状态页清单只表示禁用请求，不表示认证已通过。
完全未知的 binding 名称会被拒绝；仅属于未选择服务的已知 binding 可以保留，但不会
被显示为所选服务已经验证通过。
本地隔离 guard 强制并校验最终监听和注册行为，Consul preflight 则检查最终运行时配置
中仍然启用的远程依赖。

服务就绪前退出时会报告“初始化失败”，与就绪检查超时区分。诊断包含退出码、最终
配置路径和本次启动的致命日志证据，不混入追加日志文件中的上次启动记录。只有日志
能够明确识别 binding 时才关联具体依赖，不靠初始化顺序猜测。配置错误不会自动
重启服务或重连 VPN；已有的有限重试仅用于网络预检。

最终 RPC 配置预检还会检查源码声明但未禁用的 go-zero 客户端。必需客户端必须有完整
的 Consul、直连或 Etcd 路由；只有已验证可选或未使用的客户端允许空配置。
Endpoints 的 YAML 拼写必须与本地 go-zero 实现一致（部分分支使用 `endpints`），
不能让服务实际忽略的配置键通过检查。
此检查通过 `go mod edit -json` 只读解析模块信息，不改写文件、不拉取依赖。
版本限定、存在歧义或远程的 go-zero replacement 无法认证 endpoint YAML 键，会明确报错。

### 服务运行时配置契约

> **重要：** typed service 必须接受 Adapter 声明的运行时配置参数，并实际从该路径
> 加载配置。仅接收、声明或忽略参数不符合 Conven 接入契约。参数缺失、路径无效或
> 配置解析失败时，服务必须以非零状态退出，不得回退读取源码目录中的默认配置。

Conven 不要求所有语言使用同一个硬编码参数。业务源码应保持工具无关，只识别框架或
项目自己的配置参数；Manifest/Policy 负责把 `${configDir}` 适配成对应 argv：

| 语言/框架 | 推荐运行时参数 |
| --- | --- |
| Go/go-zero | `-f <runtime-config-directory>` |
| Java/Spring Boot | `--spring.config.location=file:<runtime-config-directory>/` |
| Python | `--config <runtime-config-file>` 或 `--config-dir <runtime-config-directory>` |
| Node.js | `--config <runtime-config-file>` 或 `--config-dir <runtime-config-directory>` |
| Dart | `--config <runtime-config-file>` 或 `--config-dir <runtime-config-directory>` |
| Rust | `--config <runtime-config-file>` 或 `--config-dir <runtime-config-directory>` |

正确实现必须完成“解析参数 → 使用该路径加载配置”；解析后仍加载源码配置同样无效。
`CONVEN_CONFIG_DIR` 是 Conven 提供给 runner hook 和编排过程的运行时元数据，不应成为
业务服务源码的推荐接入 API。完整实现、错误示例和 canary 端口行为验证见
[服务运行时配置契约](docs/service-runtime-config-contract-zh.md)。

可信 Adapter 最后注入受保护的 host、port 和禁注册参数；缺失、重复或冲突时会在启动前
拒绝。业务包含手工注册逻辑时必须提供框架原生或中性的关闭开关，且不得依赖 Conven
专用变量。具体语言契约和修复示例统一放在
[服务运行时配置契约](docs/service-runtime-config-contract-zh.md)。

`services --start --dry-run` 在静态编排完成后结束。它不会访问 Apollo、建立连接、
生成运行时配置、构建代码、启动进程或修改 runtime 目录。

对于 manifest 中声明的依赖，是否被选中决定其路由：

```text
选中的依赖      -> manifest Policy 中声明的本地地址
未选中的依赖    -> 保留远程服务发现和配置
```

编排计划中的 **Declared remote dependencies** 只包含 manifest 明确声明的依赖，
不代表应用配置中隐藏的所有端点。对于兼容的 go-zero/Consul YAML，Conven 还会检测
启用的外部 Consul 客户端，并在服务启动前确认至少存在一个 passing 实例。

## Manifest

每个 workspace 只有一份规范 manifest：

```text
<workspace>/.conven/conven.yaml
```

它包含四个主要部分：

| 部分 | 描述 |
| --- | --- |
| `workspace` | 项目名和默认 Policy |
| `services` | 仓库路径、runner、端口、监听范围、健康检查和依赖 |
| `policies` | 框架/配置 driver、运行时 overlay、路由和隔离规则 |
| `environments` | 环境变量和可选的集群连接 |

最小的 runner-only workspace 如下：

```yaml
version: 3

workspace:
  name: demo

environments:
  dev:
    connection:
      driver: none

services:
  user-svc:
    path: services/user-svc
    runner:
      run: [go, run, ./cmd/user-svc]
    ports:
      http: 18080
    healthChecks:
      - type: process
```

该示例有意省略 `kinds`，因此只是通用 runner-only 配置。类型化 HTTP/RPC 服务必须
引用具有完整且可验证隔离契约的 Policy。包含多服务、依赖环境、健康检查和 `ktctl`
连接的配置可参考[示例 manifest](examples/application.yaml)。

Manifest v3 使用 `kinds`、`healthChecks`、命名 registry、明确的 discovery identity、
`providerAliases` 和 `consumerBindings`。每个 kind 必须拥有对应端口、Policy server
route 和 health check；同一进程可以暴露多个 listener。

命令使用 argv 数组。除非显式调用 shell，例如 `[sh, -c, "..."]`，否则管道、
重定向和 `&&` 不会被解释执行。

## 常用命令

| 操作 | 命令 |
| --- | --- |
| 查看完整 workspace 状态 | `conven status` |
| 编辑 workspace manifest | `conven workspace --edit` |
| 校验 workspace manifest | `conven workspace --validate` |
| 迁移旧 manifest | `conven workspace --migrate` |
| 列出 manifest 中的服务 | `conven services --list` |
| 刷新服务并同步 application.yaml 依赖 | `conven services --update` |
| 禁用 binding（下次启动/重启生效） | `conven services --disable-binding pigeonRpc` |
| 移除 binding 禁用声明（下次启动/重启生效） | `conven services --enable-binding pigeonRpc` |
| 开放指定服务供局域网访问 | `conven services --listen --on SERVICE...` |
| 恢复指定服务仅本机访问 | `conven services --listen --off SERVICE...` |
| 验证指定环境 | `conven doctor --test` |
| 预览启动计划 | `conven services --start --test --dry-run SERVICE...` |
| 启动本地服务群 | `conven services --start --test SERVICE...` |
| 重启变化或已退出的服务 | `conven services --restart` |
| 查看当前 session | `conven services --status` |
| 查看日志快照 | `conven services --logs SERVICE...` |
| 打开 Dashboard | `conven services --dashboard SERVICE...` |
| 打开 Web Dashboard | `conven services --dashboard --web` |
| 排查启动失败 | `conven services --diagnose` |
| 持续输出 Plain 日志 | `conven services --logs --tail SERVICE...` |
| 停止指定服务 | `conven services --stop SERVICE...` |
| 停止整个 workspace session | `conven services --stop-all` |
| 清理构建产物和服务日志 | `conven services --cleanup` |

Spring 服务的 Policy 使用 `--spring.profiles.active=${env}` 时，`--prod` 加载基础
`application.yaml`/`application.yml`，并在存在 `application-prod.yaml`/
`application-prod.yml` 时叠加生产配置；没有 prod 文件时使用基础配置。
manifest 必须声明 `environments.prod`，Conven 不自动推断生产连接配置。

使用 `--dev`、`--test`、`--prod` 或 `--env NAME` 选择 manifest 中声明的环境。如果启动时需要
覆盖当前机器的 Kubernetes 设置，可添加 `--namespace NAME`、`--context NAME` 或
`--kubeconfig FILE`。

fresh `--start` 会安全地重建 `runtime/current`。`--restart` 会复用该目录，只重启
发生变化或已经退出的服务；未变化的服务和共享连接会保持运行。stop 后仍会保留
当前日志和生成文件，供排查使用，直到下一次安全的 fresh start。

`--start` 和 `--restart` 还会监听运行中服务的源码变化。构建成功并通过 preflight
后执行受控替换；构建失败时保留 last-known-good 进程继续运行。`--stop-all` 会同时
终止 watcher。

执行 `--stop-all` 后，可使用 `--cleanup` 删除 `runtime/current/artifacts` 和
`runtime/current/logs`。存在 session 时会拒绝清理；运行配置和共享连接日志会保留。

## 日志

Conven 提供两种用途明确的日志查看模式：

| 模式 | 适用场景 | 行为 |
| --- | --- | --- |
| Dashboard | 实时概览 | 固定 workspace banner、长日志自动换行、应用内滚动和 `/` 搜索，最多保留 10,000 条原始日志 |
| Plain | 使用终端原生搜索或导出 | 使用正常终端 scrollback、`Command+F`、管道和重定向，follow 前最多回放 10,000 行 |

Dashboard 将 workspace、local services、disabled bindings、启动时间和实时日志
集中在一个视图。

```bash
# 全屏查看器；下一条命令是等价别名。
conven services --dashboard
conven services --logs --dashboard

# Plain 持续日志流。
conven services --logs --tail
```

在浏览器中查看路由、健康状态、跨服务日志与启动失败原因：

```bash
conven services --start --test --dashboard --web SERVICE...
conven services --dashboard --web  # 复用已有 session 及其环境
conven services --diagnose         # 查看最近一次启动诊断
```

页面由内置 Go 服务提供，仅监听本机，无需安装 Node。关闭浏览器不会停止服务。
交互终端中 `--dashboard --web` 同时保留 TUI 日志和浏览器视图。
启动时的隔离验证证据与当前健康状态分开展示，详见 [Web Dashboard](docs/web-dashboard.md)。

以下示意图展示本地服务与远程依赖的配置拓扑（非实时请求追踪），以及支持搜索、
筛选和全屏查看的日志视图。

![Conven Web Dashboard：本地服务与远程依赖拓扑](assets/conven-web-dashboard-topology.png)

![Conven Web Dashboard：支持搜索与筛选的全屏日志](assets/conven-web-dashboard-logs.png)

交互式 start 和 restart 默认打开 Dashboard；`--tail` 使用 Plain 模式。Dashboard
支持日志自动换行、滚动和 `/` 搜索；按 `g` 或 `G` 跳到最新日志并持续 follow，Home
跳到最旧日志。按 `q` 或 `Ctrl-C` 退出查看，不会停止服务。

## 配置与插件

当前机器专用的 ktctl 设置应放在共享 manifest 之外：

```bash
conven config ktctl.path /opt/homebrew/bin/ktctl
conven config ktctl.kubeconfig /secure/dev-kubeconfig

# 为所有 workspace 设置默认值。
conven config --global ktctl.path ktctl
```

workspace 配置位于 `.conven/config`，全局配置位于 `~/.conven/config`，本地值覆盖
全局值。不要将 kubeconfig 文件和凭据提交到源码仓库。

如需 CLI 或 Conven Guard 按环境选择不同的 kubeconfig，请在现有
`.conven/conven.yaml` 中显式启用 `workspace.connectionByEnvironment`，将以下字段
合并到现有 manifest（保留其他配置）：

```yaml
workspace:
  connectionByEnvironment: true
environments:
  dev:
    connection:
      kubeconfig: /secure/dev-kubeconfig
  prod:
    connection:
      kubeconfig: /secure/prod-kubeconfig
```

该字段默认 `false`，保持本地/全局 `ktctl.kubeconfig` 优先于环境 manifest 路径的
原有顺序。设为 `true` 后，非空的环境 `connection.kubeconfig` 优先于该统一设置；
环境路径为空时仍回退到统一设置。显式 `--kubeconfig`、`CONVEN_KUBECONFIG`、
`KTCTL_KUBECONFIG` 和环境的 `kubeconfigEnv` 覆盖仍保留更高优先级。
普通 `KUBECONFIG` 仍在 manifest/设置路径之后作为回退。manifest 仅保存路径，不保存
kubeconfig 内容或凭据。关闭此选项会恢复原有优先级，不会修改 `.conven/config`
或全局设置。

使用以下命令管理本地 Python 插件：

```bash
conven plugins --install ./plugin.py
conven plugins --list
conven plugins --run --output
conven workspace --import
conven plugins --remove plugin

# 显式使用用户全局插件范围。
conven plugins --install --global ./plugin.py
conven plugins --list --global
conven plugins --global --run plugin --output
conven plugins --remove --global plugin
```

workspace 插件位于 `.conven/plugins`，全局插件位于 `~/.conven/plugins`，两层允许
同名。显式名称优先执行 workspace 插件，回退到全局插件前会 warning；workspace
只有一个插件时可以省略名称，存在多个时会打开单选器；workspace 没有插件时，单选器
会显示 global 候选，即使只有一个候选也需要确认。显式 global run 必须提供名称。
`--output` 不带文件名时会原样传给插件，生成器约定写入 `application.yaml`；
`workspace --import` 不带文件名时会从 workspace 根目录的 `.yaml` 和 `.yml` 文件中单选。
插件以规范 workspace 作为工作目录运行。请将插件视为可信本地代码，并在导入前检查
它生成的 Policy 候选配置。默认分组列表需要处于 workspace 中；在 workspace 外请使用
`conven plugins --list --global`。

## 运行目录

```text
<workspace>/.conven/runtime/
├── .lock
├── session.json
├── connection.log
└── current/
    ├── artifacts/
    ├── configs/
    └── logs/
```

workspace 运行目录和文件仅允许当前用户访问。Conven 会拒绝 symlink 或越界的清理
目标。唯一共享的运行状态是 `~/.conven/state/connections` 下的 connection lease
元数据；业务构建产物、运行时配置和服务日志始终保留在 workspace 中。

## 适用范围

- 服务 runner 不限语言；自动仓库分析覆盖支持矩阵中列出的 Go、Java、Python、Node.js
  和 Bun 框架，未知仓库仍可显式声明为 runner-only。
- 配置可以来自仓库、Apollo 或环境变量，并使用 YAML、properties 或 environment
  Adapter 生成运行契约。
- `ktctl connect` 用于建立本机到集群的访问能力。Conven 不使用 `ktctl exchange`，
  不创建反向路由，也不是 service mesh 或 preview environment 工具。
- 健康检查和 listener/registry observer 只用于证明本次本地启动；Conven 不是监控系统。
- 外部依赖检查只覆盖识别到的绑定，不会完整检查数据库、Kafka、后台任务或所有依赖。

## 帮助与开发

```bash
conven --help
conven help services
man conven
```

安装版本附带的手册是该版本最权威的参考。源码手册位于
[`docs/conven.1`](docs/conven.1)，发布步骤见
[`RELEASING-ZH.md`](RELEASING-ZH.md)，版本变更见 [`CHANGELOG.md`](CHANGELOG.md)。

在项目根目录运行仓库检查：

```bash
bash -n install.sh
go test ./...
go vet ./...
go build ./cmd/conven
```

Conven 使用 [MIT License](LICENSE)。
