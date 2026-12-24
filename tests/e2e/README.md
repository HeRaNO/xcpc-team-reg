# XCPC 隔离回归测试

在项目根目录运行。单元测试只在本地执行，邮件单测验证模板渲染和客户端配置，不建立 SMTP 连接。

```sh
go test -count=1 ./...
go test -race -count=1 ./...
go vet -tags=e2e ./...
```

## 集成测试

需要 Go 1.27、Bash 和 OpenSSL。测试支持两种方式运行，均使用全新的 PostgreSQL 和 Redis 实例。

- 在 Linux 上设置 `export QA_NATIVE=1` 可使用本机已安装的 PostgreSQL 和 Redis 程序。此方式与 GitHub Actions 一致，需要 `sudo -n`、`unshare`、`ip`、`sysctl` 和 `setpriv`。脚本创建独立网络命名空间，只在其中启用回环接口并允许普通用户监听模拟 SMTP 的低端口。随后降回原用户，启动临时数据库并执行测试。无需修改主机数据库、端口或认证设置。
- 不设置 `QA_NATIVE` 时需要本地 Docker 引擎和 PostgreSQL、Redis 官方镜像。默认使用本地的 `postgres:latest` 和 `redis:latest`，可通过 `QA_PG_IMAGE`、`QA_REDIS_IMAGE` 指定本地镜像。每轮运行的镜像标识见输出目录的 `environment.txt`。Docker 权限不足时脚本尝试 `sudo -n docker`。使用带时区数据且与主机 Go 二进制兼容的 Linux 镜像。

```sh
bash tests/e2e/run.sh builds/qa
python3 tests/e2e/report.py builds/qa

QA_RACE=1 bash tests/e2e/run.sh builds/qa-race
python3 tests/e2e/report.py builds/qa-race
```

仅验证 B08、B09、B11 时，可在隔离环境中直接准备 4 队 9 人的已截止名单，跳过 HTTP 服务及其他模块。以下命令会运行账号流程的 35 项检查并生成逐项记录。

```sh
QA_SUITE=accounts QA_RACE=1 bash tests/e2e/run.sh builds/qa-accounts-race
python3 tests/e2e/report.py builds/qa-accounts-race
```

仅验证 B13 时，以下命令会在隔离环境中准备一名模拟收件人，运行 22 项检查。模拟服务器验证 `plain`、`ssl` 和 `tls` 的默认端口、自定义端口、对调标准端口后的握手方式，以及 25 端口的本机认证与免认证中继。无效配置、强制 STARTTLS 但服务端不支持、配置密码但服务端不支持认证时，检查命令非零退出且未提交收件人。

```sh
QA_SUITE=smtp QA_RACE=1 bash tests/e2e/run.sh builds/qa-smtp-race
python3 tests/e2e/report.py builds/qa-smtp-race
```

普通全量测试覆盖 15 个 HTTP 接口和 3 个命令行工具。完整的 `QA_RACE=1` 运行还会启动 HTTP 服务，可能触发上游 `hertz-contrib/logger/accesslog` 的时间戳竞态。测试保留告警和失败退出码。账号及 SMTP 专项均可独立开启竞态检测。Python 3 脚本只依赖标准库，执行失败后也可用已生成的 `checks.json` 生成逐项报告。

- 脚本只复制两个邮件模板、初始化 SQL 和新编译的程序。工作目录位于临时目录，测试配置在运行时生成。服务、批处理和数据库都不读取工作区的本地配置。
- PostgreSQL、Redis 和测试进程共用一个隔离网络命名空间。Docker 模式使用 `--network none`。测试进程只接受单回环接口环境，未发布端口。模拟 SMTP 只监听 `127.0.0.1`，支持明文 SMTP、STARTTLS、隐式 TLS、模拟认证和 550 拒收。收件内容只在内存中使用，不能转发。
- 脚本按原项目 SQL 建表。它会在该空库中改名测试表、加临时约束、模拟数据不一致，并在临时 Redis 中提前到期测试键。结束时停止临时实例并清理工作目录。Docker 模式还会按本次创建的容器 ID 清理容器和匿名卷。请保留脚本的网络和数据库隔离措施。
- `checks.json` 是逐项期望与实测。矩阵中的编号是断言编号，同一流程的步骤共用测试数据。复现单个编号时应运行完整脚本，再按编号检索。只过滤 Go 子测试会丢失前置检查。
- `run.log` 收录测试输出，`environment.txt` 记录版本，`profile.cov` 和 `coverage.txt` 是多个程序合并后的语句覆盖率。单独显示的 `coverage: … in ./internal/...` 仅指测试进程。可运行 `go tool cover -html=builds/qa/profile.cov -o builds/qa/coverage.html` 查看未覆盖代码。
- `QA_RACE=1` 为测试驱动及四个应用程序开启 Go 竞态检测，相关栈和异常退出会写入日志。重复投递属于业务并发问题，须另查 MAIL22 和 MAIL23。ACC06 以模拟 SMTP 接受连接的时间检查发送速率，日志同时记录收件完成的间隔。

## 并发与依赖检查

全量测试中的 `CON01` 至 `CON15` 和 `QUIT08` 覆盖抢占最后一个名额、同一人同时建队和入队、并发退出及解散时入队。`TX01` 至 `TX10` 在临时数据库中模拟写入失败，核对回滚后的用户归属与队伍人数。`CACHE13` 和 `CACHE14` 检查同一验证码只有一次消费成功，动作和验证码同时删除，冷却时间保留。

`CFG17` 至 `CFG20` 临时移走验证码模板，并为每个命令生成仅含所需配置的 YAML。以下依赖均由隔离环境提供。

| 程序 | 配置段 | 邮件模板 |
|---|---|---|
| `gen-account` | RDB | 无 |
| `export` | RDB、Contest | 无 |
| `send-account-email` | RDB、Contest、Email | `email-account.tmpl` |
| `xcpc-team-reg` | RDB、Contest、Email、Redis、Server | `email-verification.tmpl` |

## 代码与用例

| 文件 | 主要职责 |
|---|---|
| `suite_test.go` | 环境约束、进程管理、HTTP 客户端、结果记录 |
| `smtp_test.go` | 内存 SMTP 接收、MIME 解码、拒收 |
| `api_test.go` | 公共路由、登录、个人资料、验证码、注册和密码重置 |
| `teams_test.go` | 组队、并发及事务断言 |
| `account_workflow_test.go` | 报名截止、审核更名、账号与通知整批预检、JSON 与模拟邮件对应 |
| `cli_test.go` | 导出文件回读、账号生成、模拟通知 |
| `storage_test.go` | 数据层、调用取消、依赖故障、批次中断 |
| `settings_test.go` | 时间段、配置校验、SMTP 端口选择 |
