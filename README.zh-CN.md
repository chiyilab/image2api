<div align="center">

<img src="frontend/public/favicon.svg" width="88" alt="image2api" />

# image2api

**vivid 协议 AI 生图 / 生视频网关**<br />
把多个 vividai 上游接入统一调度，快速搭建可计费的 AI 生成平台

<sub>线上实例（品牌）：[Vivid AI · vividai.run](https://vividai.run)</sub>

**简体中文** | [English](README.md)

<p>
  <a href="https://vividai.run"><img src="https://img.shields.io/badge/在线体验-vividai.run-7c3aed?style=for-the-badge" alt="在线体验" /></a>
  <a href="https://shop.cyi.cc/"><img src="https://img.shields.io/badge/联动小铺-shop.cyi.cc-f97316?style=for-the-badge" alt="联动小铺" /></a>
</p>

<p>
  <a href="https://go.dev"><img src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white" alt="Go" /></a>
  <a href="https://vuejs.org"><img src="https://img.shields.io/badge/Vue-3-42b883?logo=vuedotjs&logoColor=white" alt="Vue 3" /></a>
  <a href="#deploy"><img src="https://img.shields.io/badge/Docker-ready-2496ED?logo=docker&logoColor=white" alt="Docker" /></a>
  <a href="#license"><img src="https://img.shields.io/badge/license-MIT-blue" alt="License" /></a>
</p>

[在线体验](https://vividai.run) · [联动小铺](https://shop.cyi.cc/) · [功能全景](#features) · [快速部署](#deploy) · [API 速览](#api) · [生态与社区](#ecosystem) · [联系方式](#contact)

<br />

<img src="docs/screenshots/home.png" alt="image2api — 首页" width="880" />

</div>

---

<a id="intro"></a>

## ✨ image2api 是什么？

**image2api** 不是简单的 API 转发器，而是一套可以直接投入运营的 AI 生成服务网关。

它把多个 **vivid 协议（vividai）实例**抽象为统一渠道，自动完成模型同步、渠道调度、失败转移、积分计费、用户管理和订单处理；对外则继续提供同一套 vivid 协议 API。换句话说，你可以把已有的 vividai 实例接进来，立刻获得一套完整的商业化 AI 生成平台。

适合这些场景：

- 已有多个 vividai 实例，想统一入口、统一余额和统一调度
- 想搭建自己的 AI 生图 / 生视频站点，而不是只做一次 API 转发
- 需要给用户、代理或客户提供稳定的 `vk_` API Key
- 需要积分、CDK、在线支付、代理价、并发限制等运营能力

> 💡 前端与后端完全开源（MIT），可自由二开、商用与自部署。

<a id="highlights"></a>

## ⚡ 为什么选择 image2api？

<table>
  <tr>
    <td width="25%" align="center">🔁<br /><b>同构协议组网</b><br /><sub>上下游都使用 vivid 协议，支持多层网关级联</sub></td>
    <td width="25%" align="center">📦<br /><b>保存即同步</b><br /><sub>新增渠道后自动同步上游全部模型与能力</sub></td>
    <td width="25%" align="center">💳<br /><b>完整运营闭环</b><br /><sub>积分、CDK、在线支付、代理价、订单和邀请奖励</sub></td>
    <td width="25%" align="center">🎨<br /><b>前后台开箱即用</b><br /><sub>画图台、作品库、API 文档、用户中心与管理后台</sub></td>
  </tr>
</table>

<a id="screenshots"></a>

## 🖼️ 界面预览

<div align="center">
<sub>现代化浅色界面 · 数据驱动看板 · 完整的用户与运营管理体验</sub>
</div>

<table>
  <tr>
    <td width="33%"><img src="docs/screenshots/playground.png" alt="画图台" /></td>
    <td width="33%"><img src="docs/screenshots/dashboard.png" alt="概览看板" /></td>
    <td width="33%"><img src="docs/screenshots/models.png" alt="模型管理" /></td>
  </tr>
  <tr>
    <td align="center"><b>🎨 画图台</b><br /><sub>生图 / 生视频 · 参考素材 · 实时计价</sub></td>
    <td align="center"><b>📊 概览看板</b><br /><sub>用户、生成量、渠道健康与 24h 趋势</sub></td>
    <td align="center"><b>🧩 模型管理</b><br /><sub>普通价 + 代理价 · 渠道绑定 · 配价即上架</sub></td>
  </tr>
  <tr>
    <td width="33%"><img src="docs/screenshots/channels.png" alt="渠道管理" /></td>
    <td width="33%"><img src="docs/screenshots/users.png" alt="用户管理" /></td>
    <td width="33%"><img src="docs/screenshots/logs.png" alt="调用日志" /></td>
  </tr>
  <tr>
    <td align="center"><b>🔌 渠道管理</b><br /><sub>同步模型 · 余额探测 · 权重与并发控制</sub></td>
    <td align="center"><b>👥 用户管理</b><br /><sub>角色、积分、并发组与批量操作</sub></td>
    <td align="center"><b>📜 调用日志</b><br /><sub>提示词、耗时、状态与失败原因全留痕</sub></td>
  </tr>
</table>

<a id="features"></a>

## 🚀 功能全景

<table>
  <tr>
    <td width="50%" valign="top">
      <b>🎨 生成能力</b><br />
      文生图、图生图、文生视频、图生视频，支持多模态参考素材，清晰度、比例和时长由上游模型能力驱动。
    </td>
    <td width="50%" valign="top">
      <b>🔁 渠道调度</b><br />
      多渠道权重调度、并发上限、失败转移、上游余额探测，渠道密钥使用 AES-GCM 加密存储。
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b>🧩 模型管理</b><br />
      自动同步上游模型，支持模型别名、普通价、代理价和按档位计费；模型定价且可路由后自动上架。
    </td>
    <td width="50%" valign="top">
      <b>🔌 开放 API</b><br />
      <code>/v1/generate</code> NDJSON 流、<code>/v1/uploads</code> 预签名直传、<code>/v1/models</code>、<code>/v1/balance</code>，统一使用 <code>vk_</code> API Key。
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b>💳 计费运营</b><br />
      积分预扣、失败自动退款、CDK 兑换、易支付在线充值、邀请奖励、订单管理和代理价体系。
    </td>
    <td width="50%" valign="top">
      <b>🖥️ 用户前台</b><br />
      画图台、作品画廊、生成日志、批量下载、充值订单、API Key 管理、邀请返利、无限画布和站内公告。
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b>🛠️ 管理后台</b><br />
      概览看板、渠道、模型、用户、并发组、订单、CDK、日志、图片、展示位、公告和站点配置。
    </td>
    <td width="50%" valign="top">
      <b>🛡️ 控制与安全</b><br />
      并发分组、违禁词拦截、触发统计、上游密钥加密和生成日志全链路留痕。
    </td>
  </tr>
</table>

### 关键机制

- **保存渠道即同步**：填写上游 `base_url` 和 `vk_` key 后，自动拉取上游 `/v1/models` 并完成本地绑定
- **配价即上架**：模型不需要额外开关；价格、渠道和能力规格满足条件后自动对外可见
- **jobId 断流重连**：生成连接意外断开后，只需携带 `jobId` 重发即可继续等待，不重复创建任务、不重复扣费
- **失败不扣费**：生成前预扣积分，终态失败时自动退款，账单逻辑清晰可追踪
- **并发分组**：按用户组限制同时生成数，画图台与 API 调用合并计算，`0` 表示不限
- **违禁词拦截**：提示词命中违禁词直接拒绝，并按词、按用户统计触发次数

<a id="architecture"></a>

## 🔌 渠道架构

```text
调用方 ──vivid 协议──▶ image2api ──vivid 协议──▶ 上游 vividai 实例 A（权重 w，并发 c）
                     （本服务）                 ├─ 上游 vividai 实例 B
                                                └─ …任意多个
```

image2api 的上下游都使用 vivid 协议，因此它既可以作为统一出口，也可以继续作为其他网关的上游渠道，形成多层组网。

- 渠道 = `base_url` + `vk_` API Key + 权重 + 并发上限 + 启用状态
- 模型能力来自上游 `/v1/models`，本地负责别名、定价与展示
- 同一个模型可以绑定多个渠道，失败时自动尝试下一个渠道
- 上游必须是 vivid 协议实例，**不支持 OpenAI 协议上游**

<a id="api"></a>

## 📡 vivid 协议 API

| 方法 | 路径 | 说明 |
|---|---|---|
| `POST` | `/v1/generate` | 创建图像 / 视频 / 文本生成任务，NDJSON 流式返回 |
| `POST` | `/v1/uploads` | 创建参考素材预签名上传会话 |
| `GET` | `/v1/models` | 获取可售模型、价格与能力规格 |
| `GET` | `/v1/balance` | 查询当前 API Key 对应账户余额 |

```bash
# 创建生成任务：首行返回 jobId，之后保持连接直到终态
curl -N https://你的域名/v1/generate \
  -H "Authorization: Bearer vk_xxxxxxxx" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "your-image-model",
    "prompt": "a cute cat on a desk, cinematic lighting",
    "quality": "1K",
    "ratio": "1:1"
  }'

# → {"jobId":"…","status":"running"}
# …空行心跳…
# → {"status":"succeeded","result":"<预签名URL>","creditsCharged":10}

# 连接断开时，只携带 jobId 重发即可继续等待同一任务
curl -N https://你的域名/v1/generate \
  -H "Authorization: Bearer vk_xxxxxxxx" \
  -H "Content-Type: application/json" \
  -d '{"jobId":"<上文 jobId>"}'

# 参考素材：先申请上传会话，再 PUT 直传文件，最后把 key 放入 refs
curl https://你的域名/v1/uploads \
  -H "Authorization: Bearer vk_xxxxxxxx" \
  -H "Content-Type: application/json" \
  -d '{"kind":"image","mime":"image/png"}'

curl https://你的域名/v1/models  -H "Authorization: Bearer vk_xxxxxxxx"
curl https://你的域名/v1/balance -H "Authorization: Bearer vk_xxxxxxxx"
```

完整参数、错误码与 Python 示例请查看站内 **/docs** 文档页。

<a id="deploy"></a>

## 🚀 快速部署

> 域名与 HTTPS 由你自己的反向代理处理，本项目不内置证书签发。

### 方式一：Docker（推荐）

```bash
docker compose up -d --build
```

一条命令拉起 PostgreSQL、Redis、RustFS、后端与前端。前端 nginx 监听容器 **HTTP 2000 端口**，将反向代理指到：

```text
http://<本机>:2000
```

> ⚠️ 部署前请修改 `docker-compose.yml` 中的密码与密钥，特别是 **`CHANNEL_SECRET`**。它用于加密渠道上游 Key，变更后已保存的渠道密钥将无法解密。

部署完成后：

1. 进入后台「渠道」页，新增上游 URL 和 `vk_` key
2. 保存后自动同步上游模型
3. 在「模型管理」中配置价格
4. 前台画图台与对外 API 立即可用

<details>
<summary><b>方式二：从源码手动构建</b></summary>

<br />

自备 PostgreSQL、Redis、RustFS（或任意 S3 兼容存储）与反向代理：

```bash
# 1. 创建空库（后端启动自动建表）
createdb vivid_ai

# 2. 构建并启动后端 —— 完整环境变量见 backend/.env.example
cd backend && go build -o bin/api ./cmd/api && ./bin/api

# 3. 构建前端（产物 frontend/dist）
cd frontend && npm install && npm run build
```

</details>

<details>
<summary><b>Nginx 反代示例</b></summary>

```nginx
server {
    listen 443 ssl;
    server_name 你的域名;
    ssl_certificate     /path/fullchain.pem;
    ssl_certificate_key /path/privkey.pem;
    root /path/to/frontend/dist;
    index index.html;
    client_max_body_size 50m;
    proxy_read_timeout 600s;

    location /assets/ {
        expires 1y;
        add_header Cache-Control "public, max-age=31536000, immutable";
    }
    location / {
        try_files $uri $uri/ /index.html;
        add_header Cache-Control "no-cache";
    }
    location ^~ /admin/api/ { proxy_pass http://127.0.0.1:6666; }
    location ^~ /images/    { proxy_pass http://127.0.0.1:6666; }
    location = /health      { proxy_pass http://127.0.0.1:6666; }
    location ^~ /v1/        {
        proxy_pass http://127.0.0.1:6666;
        add_header Cache-Control "no-store" always;
    }
}
```

</details>

<a id="stack"></a>

## 🧱 技术栈

| 层 | 技术 |
|---|---|
| 后端 | Go · gin · gorm（PostgreSQL）· go-redis |
| 前端 | Vue 3 · Vue Router · Vite · Tailwind CSS v4 |
| 基础设施 | PostgreSQL · Redis · RustFS（S3 兼容）· Nginx |

<details>
<summary><b>查看仓库结构</b></summary>

```text
backend/                       后端源码（Go）
├── cmd/api/                   服务入口
├── internal/
│   ├── bootstrap/             应用装配、定时维护任务
│   ├── config/                环境变量配置
│   ├── http/                  路由、处理器与中间件
│   ├── model/                 GORM 数据模型
│   ├── upstream/              vivid 协议上游客户端
│   ├── repo/                  数据访问层
│   ├── service/               渠道调度、计费、维护与 job 生命周期
│   └── storage/               RustFS / S3 媒体存储
├── Dockerfile
└── .env.example

frontend/                      前端源码（Vue 3 + Vite）
├── src/
│   ├── views/                 用户前台与管理后台页面
│   ├── components/            复用组件
│   ├── layouts/               公共 / 后台布局
│   └── api.js · auth.js …     接口封装、鉴权、主题、积分等
├── Dockerfile
└── default.conf.template

docker-compose.yml             Docker 编排
```

</details>

<a id="ecosystem"></a>

## 🌐 生态系统与社区

- ⚡ **fun 框架**：[github.com/chiyilab/fun](https://github.com/chiyilab/fun)
- 🛠️ **配套 CLI**：[github.com/chiyilab/fun-cli](https://github.com/chiyilab/fun-cli) —— `fun new` / `fun gen` / `fun run` / `fun docs`
- 💬 **fun / fun-cli 联系方式**：客服 QQ `1114639355` · QQ 群 `605067997` · 邮箱 `1114639355@qq.com`

<a id="contact"></a>

## 💬 交流 / 联系

| 类型 | 信息 |
|---|---|
| 🌐 官网 | **[vividai.run](https://vividai.run)** |
| 🛒 联动小铺 | **[shop.cyi.cc](https://shop.cyi.cc/)** |
| 👥 QQ 交流群 | **1106849765** · [点击加群](https://qm.qq.com/q/976LeMFoHu) |
| 🐧 客服 QQ | **1114639355** · [加好友](https://qm.qq.com/q/ItgCcNA7ac) |
| ✉️ 邮箱 | **1114639355@qq.com** |

<a id="license"></a>

## 📄 License

本项目（前端 + 后端）基于 [MIT](LICENSE) 协议开源，可自由使用、修改、商用与二次分发。

---

<div align="center">

如果这个项目对你有帮助，欢迎 ⭐ **Star** 支持！

<sub>© 2026 Vivid AI · 保留所有权利</sub>

</div>
