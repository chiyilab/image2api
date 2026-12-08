<div align="center">

<img src="frontend/public/favicon.svg" width="88" alt="image2api" />

# image2api

**A vivid-protocol AI image & video generation gateway**<br />
Unify multiple vividai upstreams behind one schedulable, billable generation platform

<sub>Live instance (brand): [Vivid AI · vividai.run](https://vividai.run)</sub>

[简体中文](README.zh-CN.md) | **English**

<p>
  <a href="https://vividai.run"><img src="https://img.shields.io/badge/live-vividai.run-7c3aed?style=for-the-badge" alt="Live Demo" /></a>
  <a href="https://shop.cyi.cc/"><img src="https://img.shields.io/badge/shop-cyi.cc-f97316?style=for-the-badge" alt="Shop" /></a>
</p>

<p>
  <a href="https://go.dev"><img src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white" alt="Go" /></a>
  <a href="https://vuejs.org"><img src="https://img.shields.io/badge/Vue-3-42b883?logo=vuedotjs&logoColor=white" alt="Vue 3" /></a>
  <a href="#deploy"><img src="https://img.shields.io/badge/Docker-ready-2496ED?logo=docker&logoColor=white" alt="Docker" /></a>
  <a href="#license"><img src="https://img.shields.io/badge/license-MIT-blue" alt="License" /></a>
</p>

[Live Demo](https://vividai.run) · [Shop](https://shop.cyi.cc/) · [Features](#features) · [Deploy](#deploy) · [API](#api) · [Ecosystem](#ecosystem) · [Contact](#contact)

<br />

<img src="docs/screenshots/home.png" alt="image2api — home" width="880" />

</div>

---

<a id="intro"></a>

## ✨ What is image2api?

**image2api** is not just an API proxy. It is an operational AI generation gateway that you can deploy as a complete commercial service.

It abstracts multiple **vivid-protocol (vividai) instances** into unified channels, then handles model synchronization, channel scheduling, failover, credit billing, user management and order processing. Externally, it still exposes the same vivid-protocol API. In other words, connect your existing vividai instances and you immediately get a production-ready AI generation platform.

It is a good fit when you:

- already run multiple vividai instances and want one entry point, one balance system and unified scheduling
- want to build your own AI image / video generation site rather than a simple forwarding layer
- need to issue stable `vk_` API keys to users, resellers or customers
- need operational features such as credits, CDKs, online payment, reseller pricing and concurrency limits

> 💡 Both frontend and backend are open source under the MIT license, so you can modify, commercialize and self-host them freely.

<a id="highlights"></a>

## ⚡ Why image2api?

<table>
  <tr>
    <td width="25%" align="center">🔁<br /><b>Same-protocol networking</b><br /><sub>vivid protocol on both sides, with multi-level gateway cascading</sub></td>
    <td width="25%" align="center">📦<br /><b>Save-to-sync</b><br /><sub>Model capabilities are synchronized automatically when a channel is added</sub></td>
    <td width="25%" align="center">💳<br /><b>Complete operations loop</b><br /><sub>Credits, CDKs, online payment, reseller pricing, orders and referrals</sub></td>
    <td width="25%" align="center">🎨<br /><b>Ready-made UI</b><br /><sub>Studio, gallery, API docs, user center and admin console</sub></td>
  </tr>
</table>

<a id="screenshots"></a>

## 🖼️ Screenshots

<div align="center">
<sub>Modern light UI · data-driven dashboard · complete user and operator experience</sub>
</div>

<table>
  <tr>
    <td width="33%"><img src="docs/screenshots/playground.png" alt="Studio" /></td>
    <td width="33%"><img src="docs/screenshots/dashboard.png" alt="Dashboard" /></td>
    <td width="33%"><img src="docs/screenshots/models.png" alt="Models" /></td>
  </tr>
  <tr>
    <td align="center"><b>🎨 Studio</b><br /><sub>Image/video generation, reference assets and live pricing</sub></td>
    <td align="center"><b>📊 Dashboard</b><br /><sub>Users, generation volume, channel health and 24h trends</sub></td>
    <td align="center"><b>🧩 Models</b><br /><sub>Retail + reseller pricing, channel bindings and instant listing</sub></td>
  </tr>
  <tr>
    <td width="33%"><img src="docs/screenshots/channels.png" alt="Channels" /></td>
    <td width="33%"><img src="docs/screenshots/users.png" alt="Users" /></td>
    <td width="33%"><img src="docs/screenshots/logs.png" alt="Logs" /></td>
  </tr>
  <tr>
    <td align="center"><b>🔌 Channels</b><br /><sub>Model sync, balance probing, weights and concurrency control</sub></td>
    <td align="center"><b>👥 Users</b><br /><sub>Roles, credits, concurrency groups and bulk actions</sub></td>
    <td align="center"><b>📜 Logs</b><br /><sub>Prompts, duration, status and failure reasons are all traceable</sub></td>
  </tr>
</table>

<a id="features"></a>

## 🚀 Feature overview

<table>
  <tr>
    <td width="50%" valign="top">
      <b>🎨 Generation</b><br />
      Text-to-image, image-to-image, text-to-video and image-to-video, with multi-modal references and model-driven quality, ratio and duration options.
    </td>
    <td width="50%" valign="top">
      <b>🔁 Channel scheduling</b><br />
      Weighted multi-channel routing, per-channel concurrency limits, failover, upstream balance probing and AES-GCM encrypted channel keys.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b>🧩 Model management</b><br />
      Automatic upstream model sync, aliases, retail and reseller pricing, plus per-tier billing. Priced and routable models are listed automatically.
    </td>
    <td width="50%" valign="top">
      <b>🔌 Open API</b><br />
      <code>/v1/generate</code> NDJSON streaming, <code>/v1/uploads</code> presigned direct upload, <code>/v1/models</code> and <code>/v1/balance</code>, unified by <code>vk_</code> API keys.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b>💳 Billing &amp; operations</b><br />
      Credit pre-deduction, automatic refunds on failure, CDK redemption, Epay online top-ups, referral rewards, orders and reseller pricing.
    </td>
    <td width="50%" valign="top">
      <b>🖥️ User frontend</b><br />
      Generation studio, gallery, logs, batch download, recharge orders, API key management, referrals, infinite canvas and announcements.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b>🛠️ Admin console</b><br />
      Dashboard, channels, models, users, concurrency groups, orders, CDKs, logs, images, display slots, announcements and site settings.
    </td>
    <td width="50%" valign="top">
      <b>🛡️ Control &amp; security</b><br />
      Concurrency groups, banned-word rejection, hit statistics, encrypted upstream keys and traceable generation logs.
    </td>
  </tr>
</table>

### Key behaviors

- **Save a channel, sync its models**: add the upstream `base_url` and `vk_` key, and the gateway pulls `/v1/models` and binds local models automatically
- **Priced means listed**: no extra model switch is required; a model becomes visible once pricing, channels and capability specs are valid
- **Reconnect by jobId**: if a generation stream disconnects, resend the same request with `jobId` to continue waiting without creating another task or charging twice
- **No charge on failure**: credits are pre-deducted before generation and refunded automatically when the final status is failed
- **Concurrency groups**: concurrent generation limits apply across both the studio and API; `0` means unlimited
- **Banned-word protection**: matching prompts are rejected directly, with hit counts tracked by word and user

<a id="architecture"></a>

## 🔌 Channel architecture

```text
Caller ──vivid protocol──▶ image2api ──vivid protocol──▶ vividai upstream A (weight w, concurrency c)
                         (this service)                 ├─ vividai upstream B
                                                        └─ any number of upstreams
```

Because image2api speaks the vivid protocol on both downstream and upstream sides, it can act either as the unified public entry point or as an upstream channel for another gateway, enabling multi-level networking.

- Channel = `base_url` + `vk_` API key + weight + concurrency limit + enabled state
- Model capabilities come from the upstream `/v1/models` endpoint; local config controls aliases, pricing and presentation
- One model can be bound to multiple channels, with automatic failover to the next candidate
- Upstreams must implement the vivid protocol — **OpenAI-protocol upstreams are not supported**

<a id="api"></a>

## 📡 vivid-protocol API

| Method | Path | Description |
|---|---|---|
| `POST` | `/v1/generate` | Create an image / video / text generation job and receive NDJSON events |
| `POST` | `/v1/uploads` | Create a presigned upload session for reference assets |
| `GET` | `/v1/models` | List sellable models, pricing and capability specs |
| `GET` | `/v1/balance` | Query the balance of the current API key |

```bash
# Create a generation job: the first line returns jobId; keep the stream open
curl -N https://your-domain/v1/generate \
  -H "Authorization: Bearer vk_xxxxxxxx" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "your-image-model",
    "prompt": "a cute cat on a desk, cinematic lighting",
    "quality": "1K",
    "ratio": "1:1"
  }'

# → {"jobId":"…","status":"running"}
# …blank-line heartbeats…
# → {"status":"succeeded","result":"<presigned URL>","creditsCharged":10}

# If the connection drops, resend the request with only jobId to continue waiting
curl -N https://your-domain/v1/generate \
  -H "Authorization: Bearer vk_xxxxxxxx" \
  -H "Content-Type: application/json" \
  -d '{"jobId":"<previous jobId>"}'

# Reference assets: create an upload session, PUT the file directly,
# then pass the returned key in refs
curl https://your-domain/v1/uploads \
  -H "Authorization: Bearer vk_xxxxxxxx" \
  -H "Content-Type: application/json" \
  -d '{"kind":"image","mime":"image/png"}'

curl https://your-domain/v1/models  -H "Authorization: Bearer vk_xxxxxxxx"
curl https://your-domain/v1/balance -H "Authorization: Bearer vk_xxxxxxxx"
```

For complete parameters, error codes and Python examples, see the in-app **/docs** page.

<a id="deploy"></a>

## 🚀 Quick deployment

> Domain names and HTTPS are handled by your own reverse proxy; certificate issuance is not built into this project.

### Option 1: Docker (recommended)

```bash
docker compose up -d --build
```

This starts PostgreSQL, Redis, RustFS, the backend and the frontend. The frontend nginx listens on container **HTTP port 2000**. Point your reverse proxy to:

```text
http://<host>:2000
```

> ⚠️ Before deployment, change the passwords and secrets in `docker-compose.yml`, especially **`CHANNEL_SECRET`**. It encrypts upstream channel keys; changing it later makes previously saved channel keys unreadable.

After deployment:

1. Open the admin **Channels** page and add an upstream URL plus its `vk_` key
2. Saving the channel automatically syncs upstream models
3. Configure prices in **Model Management**
4. The frontend studio and public API are ready to use

<details>
<summary><b>Option 2: build from source</b></summary>

<br />

Provide PostgreSQL, Redis, RustFS (or any S3-compatible storage) and a reverse proxy yourself:

```bash
# 1. Create an empty database (schema is created automatically on startup)
createdb vivid_ai

# 2. Build and start the backend — see backend/.env.example for all env vars
cd backend && go build -o bin/api ./cmd/api && ./bin/api

# 3. Build the frontend (output: frontend/dist)
cd frontend && npm install && npm run build
```

</details>

<details>
<summary><b>Nginx reverse-proxy example</b></summary>

```nginx
server {
    listen 443 ssl;
    server_name your-domain;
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

## 🧱 Tech stack

| Layer | Technology |
|---|---|
| Backend | Go · gin · gorm (PostgreSQL) · go-redis |
| Frontend | Vue 3 · Vue Router · Vite · Tailwind CSS v4 |
| Infrastructure | PostgreSQL · Redis · RustFS (S3-compatible) · Nginx |

<details>
<summary><b>Repository structure</b></summary>

```text
backend/                       Backend source (Go)
├── cmd/api/                   Service entry point
├── internal/
│   ├── bootstrap/             Application wiring and maintenance jobs
│   ├── config/                Environment configuration
│   ├── http/                  Routes, handlers and middleware
│   ├── model/                 GORM models
│   ├── upstream/              vivid-protocol upstream client
│   ├── repo/                  Data access layer
│   ├── service/               Channel scheduling, billing, maintenance and job lifecycle
│   └── storage/               RustFS / S3 media storage
├── Dockerfile
└── .env.example

frontend/                      Frontend source (Vue 3 + Vite)
├── src/
│   ├── views/                 User-facing and admin pages
│   ├── components/            Reusable components
│   ├── layouts/               Public / admin layouts
│   └── api.js · auth.js …     API client, auth, theme, credits helpers
├── Dockerfile
└── default.conf.template

docker-compose.yml             Docker orchestration
```

</details>

<a id="ecosystem"></a>

## 🌐 Ecosystem & Community

- ⚡ **fun framework**: [github.com/chiyilab/fun](https://github.com/chiyilab/fun)
- 🛠️ **Companion CLI**: [github.com/chiyilab/fun-cli](https://github.com/chiyilab/fun-cli) — `fun new` / `fun gen` / `fun run` / `fun docs`
- 💬 **fun / fun-cli contact**: Support QQ `1114639355` · QQ group `605067997` · Email `1114639355@qq.com`

<a id="contact"></a>

## 💬 Contact

| Type | Info |
|---|---|
| 🌐 Website | **[vividai.run](https://vividai.run)** |
| 🛒 Shop | **[shop.cyi.cc](https://shop.cyi.cc/)** |
| 👥 QQ group | **1106849765** · [Join group](https://qm.qq.com/q/976LeMFoHu) |
| 🐧 Support QQ | **1114639355** · [Add friend](https://qm.qq.com/q/ItgCcNA7ac) |
| ✉️ Email | **1114639355@qq.com** |

<a id="license"></a>

## 📄 License

This project (frontend + backend) is open-sourced under the [MIT](LICENSE) license. You may use, modify, commercialize and redistribute it freely.

---

<div align="center">

If this project helps you, please consider giving it a ⭐ **Star**!

<sub>© 2026 Vivid AI · 保留所有权利</sub>

</div>
