# iDRAC 服务器带外管理平台

iDRAC 是一个面向物理服务器带外管理口的统一监控与运维平台，支持 Dell iDRAC、HPE iLO、华为 iBMC、Lenovo XClarity 以及兼容 Redfish/IPMI 的 BMC 设备。平台提供资产纳管、连通性检查、硬件采集、告警规则、通知通道、机房 3D 可视化、U 位分配、维保管理、审计与报表等能力。

## 功能亮点

- 资产管理：服务器 CRUD、Excel 批量导入、BMC 凭据 AES-256-GCM 加密保存。
- 自动发现与采集：Redfish 优先，IPMI 兜底，支持连通性检查、认证校验、基础信息回填。
- 硬件监控：温度、风扇、电源、CPU、内存、磁盘、网卡、RAID 控制器、虚拟卷、事件日志。
- 告警中心：连通性告警、传感器阈值告警、整机健康告警、确认/解除和去重。
- 通知通道：邮件、钉钉、企业微信、飞书、通用 Webhook、短信/语音 HTTP 网关。
- 机房可视化：数据中心/机房/机柜拓扑、3D 机柜视图、按机柜标识过滤、U 位拖拽分配。
- 生命周期与维保：维保合同、到期预警、生命周期工单审批与执行。
- 报表导出：资产/告警 Excel 导出、运营 PDF 报告、监控大屏快照 PDF。
- 权限与审计：JWT 登录、RBAC 角色、租户上下文、操作审计。
- 时序后端：默认 MySQL，生产规模可切换 VictoriaMetrics。

## 技术栈

| 模块 | 技术 |
| --- | --- |
| 后端 | Go, Gin, GORM, MySQL, Redis, Asynq, Zap, Viper |
| 采集 | Redfish, IPMI fallback |
| 前端 | Vue 3, TypeScript, Vite, Element Plus, Pinia, ECharts, Three.js |
| 部署 | Docker, Docker Compose, Nginx |

## 目录结构

```text
idrac/
├── idrac-admin/         # Go 后端、worker、scheduler
├── idrac-web/           # Vue 3 前端
├── deploy/              # Docker Compose 和初始化 SQL
├── docs/                # 部署与运维文档
└── 功能设计文档.md
```

## 快速启动

```bash
cd deploy
cp .env.example .env
# 修改 .env 中的密码、JWT_SECRET、ENCRYPT_KEY
docker compose up -d --build
```

启动后访问：

- Web: `http://<server-ip>/`
- API health: `http://<server-ip>:8080/healthz`

默认管理员用户名为 `admin`，初始密码由 `deploy/.env` 中的 `ADMIN_INIT_PASSWORD` 决定。首次登录后会强制修改密码。

完整部署说明见 [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md)。

## 本地开发

后端：

```bash
cd idrac-admin
go mod download
go run ./cmd/server -c configs/config.yaml
```

前端：

```bash
cd idrac-web
npm ci
npm run dev
```

默认前端地址为 `http://localhost:5173`，Vite 会将 `/api` 代理到 `VITE_API_BASE`，默认 `http://localhost:8080`。

## 验证命令

```bash
cd idrac-admin && go test ./...
cd idrac-web && npm run build
```

## 安全提醒

- 不要提交 `.env`、真实数据库密码、JWT secret、AES key 或 BMC 凭据。
- `ENCRYPT_KEY` 必须是 32 字节 ASCII 字符串，生产环境上线后请妥善备份；丢失后无法解密已保存的 BMC 密码。
- 上传 GitHub 前建议确认 `node_modules/`、`dist/`、`.env` 已被 `.gitignore` 忽略。
- 生产环境建议通过 HTTPS 暴露 Web，并限制 BMC 管理网段访问来源。

## License

请在发布前补充你的许可证文件，例如 MIT、Apache-2.0 或私有闭源说明。
