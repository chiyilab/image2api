# image2api 项目约定

## 验证命令
- 后端：`cd backend && go build ./... && go test ./...`
- 前端：`cd frontend && npm run build`
- 提交前：`git diff --check`

## 本地视觉验证（无 postgres/redis 依赖）
- mock 后端脚本：`/tmp/mock2api.mjs`（node 单文件，静态服务 `frontend/dist` + API 桩），端口 6699
- 无头截图：`microsoft-edge --headless --disable-gpu --no-sandbox --hide-scrollbars --window-size=1440,960 --screenshot=/tmp/x.png --virtual-time-budget=6000 http://127.0.0.1:6699/`
- 注意：`pkill -f` 的匹配串不能出现在 shell 自身命令行里（会自杀）；用 `fuser -k 6699/tcp` 清端口

## 设计体系（紫罗兰方向，用户钦定）
- 主色 violet-600 `#7c3aed`，渐变 `linear-gradient(135deg, #8b5cf6 0%, #7c3aed 52%, #6d28d9 100%)`
- 紫=品牌强调（CTA/激活态/聚焦/高光）；墨黑中性色用于文字/描边/阴影——不要把 neutral 也紫化
- vivid 参考实现是暖纸墨黑风（/home/chiyi/代码/vivid），image2api 刻意走紫色差异化
- 首页 `.reveal` 区块靠 IntersectionObserver 滚动触发，无头整页截图会显示空白（正常）

## 全站美化路线图（2026-12 进行中，用户要求逐页精修）
- [x] 阶段1：登录弹窗 + 首页 hero 紫化（89619b3）
- [x] 阶段2：9 处墨黑按钮统一紫化 + 首页能力矩阵/灵感区（8ac4e58）
- [ ] 阶段3：画图台 + 画布 + 灯箱细节
- [ ] 阶段4：后台外壳（AdminLayout 侧栏/顶栏）+ 表格卡片统一
- [ ] 阶段5：模型/渠道/用户等核心后台页逐页精修
- [ ] 阶段6：文档/订单/设置等剩余页 + 移动端巡检

## vivid 同步注意
- vivid 上游语义移植优先，架构不同（vivid=fasthttp/pgx/sqlc，image2api=Gin/GORM），不可照搬代码
- 启动迁移曾遗留 `DROP COLUMN enabled` 删掉手动上下架列的坑（已修）：改启动迁移时警惕历史遗留语句反向破坏新特性
