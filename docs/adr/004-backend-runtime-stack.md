# ADR-004: 一期后端 Web 与工程底座技术栈

- **状态**：已锁定（Accepted）
- **日期**：2026-11-28

## 决策

优先选择 Go 生态及云原生领域最通用、资料最丰富的标准组件与协议，同时守住模块边界：

- **部署**：Docker + Docker Compose（12-Factor 环境变量配置，未来可平滑迁入 K8s）
- **HTTP 框架**：`Gin`（仅限 `backend/apps/api` 最外层接入，禁止将 `gin.Context` 传入 `modules/*`）
- **结构化日志**：Go 官方标准库 `log/slog`（JSON 输出，自动携带 `TraceContext` 字段）
- **配置加载**：`Viper`（支持 `config.yaml` + Docker 环境变量覆盖）
- **可观测性协议**：OpenTelemetry（OTLP）+ Prometheus 标准协议，通过 `infra/telemetry` 适配器封装，一期本地默认可关闭上报
