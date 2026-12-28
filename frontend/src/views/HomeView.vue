<template>
  <div class="home">

    <!-- Hero：居中宣言 + 宽输入指挥台 + 错落画廊舞台 -->
    <section class="hero">
      <div class="hero-bg" aria-hidden="true"></div>

      <div class="hero-inner">
        <router-link to="/user" class="badge">
          <i class="badge-dot"></i>
          <span>{{ onlineModels.length }} 个模型在线 · {{ hasVideo ? '图像与视频' : '图像' }}一站创作</span>
          <Icon name="arrow" :size="12" />
        </router-link>

        <h1 class="title">让想象，<span class="outline">即刻成画</span></h1>
        <p class="subtitle">输入一句话，或拖入一张图，生成你的专属视觉作品</p>

        <div class="composer-wrap">
          <div class="composer">
            <span class="composer-icon"><Icon name="spark" :size="18" /></span>
            <input
              ref="inputRef"
              v-model="prompt"
              type="text"
              placeholder="描述你想要的画面，如：黄昏麦田里奔跑的金毛…"
              @keydown.enter="go"
            />
            <button class="composer-go" @click="go" aria-label="生成">
              <span>生成</span>
              <Icon name="arrow" :size="15" />
            </button>
          </div>

          <div class="tips">
            <span class="tips-label">试试</span>
            <button v-for="t in tips" :key="t" class="tip" @click="prompt = t; go()">{{ t }}</button>
          </div>
        </div>

        <!-- 错落画廊舞台：复用轮播展示位，不新增图片 -->
        <div v-if="heroSlots.length" class="hero-deck" :class="{ linked: heroArts.length }">
          <figure
            v-for="(a, i) in heroSlots"
            :key="a.id"
            class="deck-card"
            :class="[a.ph ? 'ph' : '', 'd' + (i + 1)]"
            role="button"
            tabindex="0"
            :title="a.prompt ? `用「${a.title}」的提示词去创作` : a.title"
            @click="!a.ph && goStudio(a.prompt)"
            @keydown.enter="!a.ph && goStudio(a.prompt)"
          >
            <div class="deck-mat">
              <div class="deck-img">
                <img v-if="!a.ph" :src="imgSrc(a.image)" :alt="a.title" />
                <span class="deck-pill">2K 高清</span>
              </div>
              <figcaption class="deck-cap">
                <span class="deck-title">{{ a.title || '灵感作品' }}</span>
                <span class="deck-use">创作 <Icon name="arrow" :size="11" /></span>
              </figcaption>
            </div>
          </figure>
          <div class="art-float" aria-hidden="true">
            <span class="art-float-ic"><Icon name="shield" :size="16" /></span>
            <div class="art-float-txt">
              <strong>失败自动退款</strong>
              <span>按真实档位计费 · 不花冤枉钱</span>
            </div>
          </div>
        </div>

        <div class="hero-stats">
          <div class="hstat"><strong>{{ onlineModels.length }}</strong><span>在线模型</span></div>
          <div class="hstat"><strong>{{ imageQualities.length || 3 }}</strong><span>图像档位</span></div>
          <div class="hstat"><strong>{{ maxRefImages || 6 }}</strong><span>参考素材上限</span></div>
          <div class="hstat"><strong>/v1</strong><span>开放 API</span></div>
          <div class="hstat"><strong>0 风险</strong><span>失败自动退款</span></div>
        </div>
      </div>
    </section>

    <!-- 能力矩阵：Bento 大卡 + 纯 DOM 微组件 -->
    <section class="features reveal">
      <div class="section-head">
        <div>
          <span class="eyebrow">01 · 能力矩阵</span>
          <h2>一站式创作引擎</h2>
          <p class="sec-sub">图像、视频、参考素材与开放接口，在同一个工作台里无缝衔接</p>
        </div>
        <router-link to="/user" class="more">
          进入画图台
          <Icon name="arrow" :size="14" />
        </router-link>
      </div>

      <div class="bento">
        <!-- 图像生成 -->
        <div class="bcard">
          <div class="bcard-top">
            <div class="bhead">
              <span class="f-icon"><Icon name="image" :size="20" /></span>
              <div>
                <h3>图像生成</h3>
                <p>{{ imageModels.length || 3 }} 个图像模型 · 多档位与画幅自由组合</p>
              </div>
            </div>
            <router-link to="/user" class="bgo" aria-label="去画图像"><Icon name="arrow" :size="15" /></router-link>
          </div>
          <div class="widget w-ratio">
            <div class="ratio-shapes">
              <div class="rs on"><i class="box b11"></i><span>1:1</span></div>
              <div class="rs"><i class="box b169"></i><span>16:9</span></div>
              <div class="rs"><i class="box b916"></i><span>9:16</span></div>
              <div class="rs"><i class="box b43"></i><span>4:3</span></div>
            </div>
            <div class="qual-pills">
              <span
                v-for="(q, qi) in (imageQualities.length ? imageQualities : ['1K', '2K', '4K'])"
                :key="q"
                :class="{ on: qi === 1 || (imageQualities.length < 2 && qi === 0) }"
              >{{ q }}</span>
            </div>
          </div>
        </div>

        <!-- 视频生成（或文本兜底） -->
        <div class="bcard">
          <div class="bcard-top">
            <div class="bhead">
              <span class="f-icon"><Icon :name="hasVideo ? 'video' : 'chat'" :size="20" /></span>
              <div>
                <h3>{{ hasVideo ? '视频生成' : '文字生成' }}</h3>
                <p>{{ hasVideo ? '档位时长与区间秒数拉杆 · 按秒计费' : `${textModels.length} 个文本模型 · 按次计费` }}</p>
              </div>
            </div>
            <router-link to="/user" class="bgo" aria-label="去创作"><Icon name="arrow" :size="15" /></router-link>
          </div>
          <div v-if="hasVideo" class="widget w-time">
            <div class="time-row">
              <span class="t-play"><Icon name="play" :size="12" /></span>
              <div class="t-track">
                <div class="t-fill"></div>
                <i class="t-head"></i>
              </div>
              <span class="t-val">10s</span>
            </div>
            <div class="t-meta">
              <span class="t-range">区间 10s – 15s · 自由拉杆</span>
              <div class="t-chips"><span>5s</span><span class="on">10s</span><span>15s</span></div>
            </div>
          </div>
          <div v-else class="widget w-flow">
            <div class="wf-card wf-main"><Icon name="spark" :size="20" /><span>文本模型</span></div>
          </div>
        </div>

        <!-- 参考素材创作 -->
        <div class="bcard">
          <div class="bcard-top">
            <div class="bhead">
              <span class="f-icon"><Icon name="layers" :size="20" /></span>
              <div>
                <h3>参考素材创作</h3>
                <p>{{ maxRefImages > 0 ? `最多支持 ${maxRefImages} 张参考图` : '按模型能力支持参考素材' }} · 图生图与风格延续</p>
              </div>
            </div>
            <router-link to="/user" class="bgo" aria-label="去创作"><Icon name="arrow" :size="15" /></router-link>
          </div>
          <div class="widget w-flow">
            <div class="wf-stack">
              <div class="wf-thumb t1"></div>
              <div class="wf-thumb t2"></div>
              <div class="wf-thumb t3">＋</div>
            </div>
            <div class="wf-line"><span></span></div>
            <div class="wf-card wf-main">
              <Icon name="spark" :size="20" />
              <span>参考融合</span>
            </div>
          </div>
        </div>

        <!-- 开放 API：深墨紫代码卡 -->
        <div class="bcard bcard--dark">
          <div class="bcard-top">
            <div class="bhead">
              <span class="f-icon f-icon--glass"><Icon name="key" :size="20" /></span>
              <div>
                <h3>开放 API</h3>
                <p>Key 鉴权 · 流式结果 · 失败自动退款</p>
              </div>
            </div>
            <router-link to="/docs" class="bgo bgo--dark" aria-label="API 文档"><Icon name="arrow" :size="15" /></router-link>
          </div>
          <div class="codebox">
            <div class="codebar">
              <span class="method">POST</span>
              <span class="endpoint">/v1/images/generations</span>
            </div>
            <pre class="codebody"><code><span class="p">{</span> <span class="k">"model"</span><span class="p">:</span> <span class="s">"gpt-image-2"</span><span class="p">,</span> <span class="k">"size"</span><span class="p">:</span> <span class="s">"2K"</span> <span class="p">}</span></code></pre>
          </div>
        </div>
      </div>
    </section>

    <!-- 灵感作品：杂志式大小混排 -->
    <section class="gallery reveal">
      <div class="section-head">
        <div>
          <span class="eyebrow">02 · 灵感画廊</span>
          <h2>看看别人在画什么</h2>
          <p class="sec-sub">点击任意作品，带着它的提示词直接进入创作</p>
        </div>
        <router-link to="/user" class="more">
          去创作
          <Icon name="arrow" :size="14" />
        </router-link>
      </div>

      <div v-if="inspireItems.length" class="work-grid">
        <figure
          v-for="(w, i) in inspireItems"
          :key="w.id"
          class="work-card"
          :class="{ 'work-card--hero': i === 0 }"
          role="button"
          tabindex="0"
          @click="goStudio(w.prompt)"
          @keydown.enter="goStudio(w.prompt)"
        >
          <div class="work-img">
            <img :src="imgSrc(w.image)" :alt="w.title" loading="lazy" />
            <span class="work-idx">{{ String(i + 1).padStart(2, '0') }}</span>
          </div>
          <figcaption class="work-cap">
            <span class="work-name">{{ w.title }}</span>
            <span class="work-use">用此提示词 <Icon name="arrow" :size="12" /></span>
          </figcaption>
        </figure>
        <router-link to="/user" class="work-cta">
          <span class="work-cta-ic"><Icon name="spark" :size="22" /></span>
          <span class="work-cta-txt">
            <strong>创作你的第一张</strong>
            <small>从一句提示词开始你的下一张作品</small>
          </span>
          <span class="work-cta-arrow"><Icon name="arrow" :size="18" /></span>
        </router-link>
      </div>
      <p v-else class="gallery-empty">暂无灵感作品</p>
    </section>

    <!-- CTA -->
    <section class="cta reveal">
      <div class="cta-bg" aria-hidden="true"></div>
      <h2>准备好开始创作了吗？</h2>
      <p>注册账号，即刻体验 AI 图像、视频与文字创作</p>
      <router-link to="/user" class="cta-btn">
        立即开始
        <Icon name="arrow" :size="15" />
      </router-link>
    </section>

    <footer class="foot">
      <div class="foot-inner">
        <div class="f-grid">
          <div class="f-brand">
            <div class="f-logo">
              <img v-if="site.logo" :src="site.logo" :alt="site.title" class="f-logo-img" />
              <Logo v-else :size="30" />
              <span class="f-word brand-word">{{ site.title }}</span>
            </div>
            <p class="f-desc">按需计费的 AI 视觉创作平台——{{ onlineModels.length }} 个模型在线，按真实模型档位计费，只为实际生成的内容付费。</p>
            <div class="f-social">
              <a v-if="site.contact?.qq_link" :href="site.contact.qq_link" target="_blank" rel="noopener" class="fs-item" title="客服 QQ"><Icon name="chat" :size="15" /></a>
              <button v-if="site.contact?.qq_group" type="button" class="fs-item" title="点击复制 QQ 群号" @click="copyQqGroup"><Icon name="team" :size="15" /></button>
              <a v-if="site.contact?.email" :href="`mailto:${site.contact.email}`" class="fs-item" :title="site.contact.email"><Icon name="mail" :size="15" /></a>
              <a v-if="site.contact?.shop" :href="site.contact.shop" target="_blank" rel="noopener" class="fs-item" title="小铺"><Icon name="wallet" :size="15" /></a>
            </div>
          </div>
          <nav class="f-col">
            <span class="f-col-h">产品</span>
            <router-link to="/user" class="f-link">创作</router-link>
            <router-link to="/canvas" class="f-link">无限画布</router-link>
            <router-link to="/logs" class="f-link">我的作品</router-link>
          </nav>
          <nav class="f-col">
            <span class="f-col-h">开发者</span>
            <router-link to="/docs" class="f-link">API 文档</router-link>
            <router-link to="/mylogs" class="f-link">调用日志</router-link>
          </nav>
          <nav class="f-col">
            <span class="f-col-h">支持</span>
            <router-link to="/about" class="f-link">关于我们</router-link>
            <router-link to="/orders" class="f-link">我的订单</router-link>
          </nav>
        </div>
        <div class="f-bottom">
          <span>© {{ new Date().getFullYear() }} {{ site.title }} · 保留所有权利</span>
          <span class="f-slogan">让想象即刻成画</span>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import Icon from '../components/Icon.vue'
import Logo from '../components/Logo.vue'
import { api, generatedUrl } from '../api'
import { site } from '../site'
import { isAuthed, openLogin } from '../auth'
import { sellableQualities } from '../videoCaps'

const router = useRouter()
const prompt = ref('')
const inputRef = ref(null)
const onlineModels = ref([])
const hasVideo = computed(() => onlineModels.value.some(model => model.type === 'video'))
const imageModels = computed(() => onlineModels.value.filter(model => model.type === 'image'))
const textModels = computed(() => onlineModels.value.filter(model => model.type === 'text'))
const imageQualities = computed(() => [...new Set(imageModels.value.flatMap(model => sellableQualities(model)))])
const maxRefImages = computed(() => Math.max(0, ...imageModels.value.map(model => Number(model.max_reference_images || 0))))

// 展示位：轮播类型渲染为 Hero 拼贴（最多 4 格，点击带提示词去创作）+ 灵感类型渲染为作品墙
const carouselItems = ref([])
const carouselLoading = ref(true) // 首屏先渲染拼贴占位，行高稳定，文字不跳
const PH_SLOTS = [
  { id: 'ph-1', ph: true }, { id: 'ph-2', ph: true },
  { id: 'ph-3', ph: true }, { id: 'ph-4', ph: true }
]
const heroSlots = computed(() => (carouselLoading.value && !carouselItems.value.length) ? PH_SLOTS : carouselItems.value.slice(0, 4))
const inspireItems = ref([])
// 后台未配置展示位时的内置兜底图（/public/showcase 下的本地渐变图）
const FALLBACK_HERO = [
  { id: 'fb-h1', title: '霓虹都市', prompt: '雨夜霓虹街道，赛博朋克光影', image: '/showcase/hero-1.svg' },
  { id: 'fb-h2', title: '深海蓝调', prompt: '深海蓝调梦境，光斑浮动', image: '/showcase/hero-2.svg' },
  { id: 'fb-h3', title: '熔金落日', prompt: '熔金色落日余晖', image: '/showcase/hero-3.svg' },
  { id: 'fb-h4', title: '翡翠星野', prompt: '翡翠色星野与极光', image: '/showcase/hero-4.svg' },
]
const FALLBACK_WORKS = [1, 2, 3, 4, 5, 6, 7].map(i => ({
  id: 'fb-w' + i, title: '灵感作品 ' + i, prompt: '', image: `/showcase/work-${i}.svg`,
}))
// Hero 拼贴固定 4 格；后端已限制轮播最多 4 张，此处 slice 兜底
const heroArts = computed(() => carouselItems.value.slice(0, 4))

// 区块入场动画：滚动到视口时渐显一次，之后不再观察
let revealObs = null

onMounted(async () => {
  try {
    const [m, sc] = await Promise.all([
      api('/managed-models'),
      api('/showcase'),
    ])
    onlineModels.value = (m.data?.data || []).filter(model => model.sellable)
    const data = sc.data?.data || {}
    // hero 拼贴按 hero → 作品墙兜底取图，保证首屏有图可看
    const pool = [...(data.hero || []), ...(data.work || [])]
    carouselItems.value = pool.filter(i => i.image).slice(0, 4)
    if (!carouselItems.value.length) carouselItems.value = FALLBACK_HERO
    inspireItems.value = (data.work || []).length ? data.work : FALLBACK_WORKS
    carouselLoading.value = false
  } catch {
    carouselItems.value = FALLBACK_HERO
    inspireItems.value = FALLBACK_WORKS
    carouselLoading.value = false /* 展示位加载失败不阻塞首页 */
  }
  await nextTick()
  if (typeof IntersectionObserver === 'undefined') return
  revealObs = new IntersectionObserver((entries) => {
    for (const en of entries) {
      if (en.isIntersecting) {
        en.target.classList.add('in')
        revealObs.unobserve(en.target)
      }
    }
  }, { threshold: 0.12 })
  document.querySelectorAll('.home .reveal').forEach(el => revealObs.observe(el))
})

onBeforeUnmount(() => revealObs?.disconnect())

// 统一的"去创作"入口：带提示词跳转到画图台；未登录弹登录框
function goStudio(withPrompt = '') {
  const text = String(withPrompt || '').trim()
  const target = text ? { path: '/user', query: { prompt: text } } : { path: '/user' }
  if (isAuthed()) { router.push(target); return }
  openLogin(router.resolve(target).fullPath)
}

function go() {
  goStudio(prompt.value)
}

const tips = ['雨夜东京小巷', '雪山极光', '和服少女', '水墨神龙', '深海幻境']

// Resolve an image reference: external URLs pass through, relative paths
// (like "user/abc.png") are served from /images by the backend.
function imgSrc(image) {
  if (!image) return ''
  if (/^https?:\/\//i.test(image)) return image
  if (image.startsWith('/')) return image // 内置静态资源（public/ 下）
  return generatedUrl(image)
}

async function copyQqGroup() {
  const g = (site.contact?.qq_group || '').trim()
  if (!g) return
  try {
    await navigator.clipboard.writeText(g)
  } catch { /* clipboard 不可用时静默 */ }
}
</script>

<style scoped>
.home {
  background: #f8f8fb;
  color: #0f0d1a;
  overflow: hidden;
}

/* ================= HERO ================= */
.hero {
  position: relative;
  padding: 104px 24px 72px;
}
.hero-bg {
  position: absolute;
  inset: 0 0 auto 0;
  height: 860px;
  pointer-events: none;
  background:
    radial-gradient(46% 40% at 50% 14%, rgb(139 92 246 / 0.14), transparent 72%),
    radial-gradient(30% 30% at 14% 26%, rgb(124 58 237 / 0.07), transparent 75%),
    radial-gradient(30% 30% at 88% 30%, rgb(124 58 237 / 0.07), transparent 75%);
}
.hero-bg::before {
  content: '';
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(to right, rgb(124 58 237 / 0.065) 1px, transparent 1px),
    linear-gradient(to bottom, rgb(124 58 237 / 0.065) 1px, transparent 1px);
  background-size: 52px 52px;
  -webkit-mask-image: radial-gradient(58% 56% at 50% 26%, #000 20%, transparent 85%);
  mask-image: radial-gradient(58% 56% at 50% 26%, #000 20%, transparent 85%);
}
.hero-inner {
  position: relative;
  z-index: 1;
  width: min(1160px, 100%);
  margin: 0 auto;
  text-align: center;
}
.badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 7px 14px;
  border-radius: 999px;
  background: rgb(255 255 255 / 0.85);
  border: 1px solid rgb(124 58 237 / 0.16);
  box-shadow: 0 4px 16px -8px rgb(124 58 237 / 0.22), inset 0 1px 0 #fff;
  color: #4c1d95;
  font-size: 12.5px;
  font-weight: 600;
  text-decoration: none;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}
.badge:hover { border-color: rgb(124 58 237 / 0.4); box-shadow: 0 8px 22px -8px rgb(124 58 237 / 0.32); }
.badge-dot {
  width: 7px;
  height: 7px;
  border-radius: 999px;
  background: #22c55e;
  box-shadow: 0 0 0 3px rgb(34 197 94 / 0.16);
}
.title {
  margin: 24px 0 0;
  font-size: clamp(46px, 5.6vw, 78px);
  font-weight: 850;
  line-height: 1.12;
  letter-spacing: -0.04em;
  color: #0f0d1a;
}
.outline {
  background: linear-gradient(120deg, #8b5cf6 0%, #7c3aed 45%, #6d28d9 90%);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}
.subtitle {
  margin: 18px auto 0;
  font-size: 17px;
  color: #525866;
  text-wrap: balance;
}

/* 输入指挥台 */
.composer-wrap { width: min(760px, 100%); margin: 30px auto 0; }
.composer {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 8px 8px 18px;
  border-radius: 20px;
  background: #fff;
  border: 1px solid rgb(124 58 237 / 0.16);
  box-shadow:
    0 0 0 5px rgb(255 255 255 / 0.65),
    0 4px 12px rgb(24 24 27 / 0.04),
    0 24px 56px -18px rgb(124 58 237 / 0.28);
  transition: border-color 0.16s ease, box-shadow 0.16s ease;
}
.composer:focus-within {
  border-color: #7c3aed;
  box-shadow:
    0 0 0 5px rgb(124 58 237 / 0.1),
    0 28px 64px -18px rgb(124 58 237 / 0.34);
}
.composer-icon {
  width: 32px;
  height: 32px;
  border-radius: 10px;
  background: #f3efff;
  color: #7c3aed;
  display: grid;
  place-items: center;
  flex-shrink: 0;
}
.composer input {
  flex: 1;
  min-width: 0;
  border: 0;
  outline: none;
  background: transparent;
  font-size: 15px;
  color: #18181b;
  height: 44px;
}
.composer input::placeholder { color: #a1a1aa; }
.composer-go {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  height: 48px;
  padding: 0 26px;
  border: 0;
  border-radius: 14px;
  background: linear-gradient(135deg, #8b5cf6 0%, #7c3aed 52%, #6d28d9 100%);
  color: #fff;
  font-size: 15px;
  font-weight: 700;
  letter-spacing: 0.04em;
  cursor: pointer;
  flex-shrink: 0;
  box-shadow: 0 10px 24px -8px rgb(124 58 237 / 0.7), inset 0 1px 0 rgb(255 255 255 / 0.3);
  transition: transform 0.14s ease, box-shadow 0.14s ease, filter 0.14s ease;
}
.composer-go:hover {
  transform: translateY(-1px);
  filter: brightness(1.05);
  box-shadow: 0 14px 30px -8px rgb(124 58 237 / 0.78), inset 0 1px 0 rgb(255 255 255 / 0.32);
}
.tips {
  margin-top: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 8px;
}
.tips-label { font-size: 12px; font-weight: 600; color: #71717a; margin-right: 2px; }
.tip {
  padding: 6px 13px;
  border-radius: 999px;
  border: 1px solid rgb(24 24 27 / 0.07);
  background: rgb(255 255 255 / 0.85);
  color: #52525b;
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
  transition: color 0.14s ease, border-color 0.14s ease, background 0.14s ease;
}
.tip:hover { color: #6d28d9; border-color: rgb(124 58 237 / 0.32); background: #f5f3ff; }

/* 错落画廊舞台 */
.hero-deck {
  position: relative;
  margin-top: 52px;
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 24px;
  align-items: start;
}
.deck-card {
  margin: 0;
  cursor: pointer;
  outline: none;
}
.deck-card.d1 { margin-top: 34px; }
.deck-card.d3 { margin-top: 22px; }
.deck-mat {
  padding: 8px;
  border-radius: 24px;
  background: #fff;
  border: 1px solid rgb(15 23 42 / 0.06);
  box-shadow:
    0 2px 6px rgb(24 24 27 / 0.04),
    0 28px 56px -24px rgb(76 29 149 / 0.26);
  transition: transform 0.28s cubic-bezier(0.2, 0.8, 0.2, 1), box-shadow 0.28s ease;
}
.deck-card:nth-child(2) .deck-mat { box-shadow: 0 4px 10px rgb(24 24 27 / 0.05), 0 36px 72px -26px rgb(124 58 237 / 0.34); }
.deck-card:hover .deck-mat,
.deck-card:focus-visible .deck-mat {
  transform: translateY(-8px);
  box-shadow: 0 6px 14px rgb(24 24 27 / 0.05), 0 34px 72px -24px rgb(124 58 237 / 0.36);
}
.deck-img {
  position: relative;
  aspect-ratio: 4 / 5;
  border-radius: 17px;
  overflow: hidden;
  background: linear-gradient(135deg, #ede9fe, #f5f3ff);
}
.deck-img img { width: 100%; height: 100%; object-fit: cover; display: block; transition: transform 0.4s ease; }
.deck-card:hover .deck-img img { transform: scale(1.04); }
.deck-card.ph .deck-img { animation: shimmer 1.5s ease infinite; }
@keyframes shimmer { 50% { opacity: 0.6; } }
.deck-pill {
  position: absolute;
  top: 10px;
  left: 10px;
  padding: 4px 9px;
  border-radius: 8px;
  background: rgb(255 255 255 / 0.88);
  -webkit-backdrop-filter: blur(8px);
  backdrop-filter: blur(8px);
  color: #6d28d9;
  font-size: 11px;
  font-weight: 700;
  box-shadow: 0 2px 8px rgb(0 0 0 / 0.08);
}
.deck-cap {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 11px 8px 5px;
}
.deck-title {
  font-size: 13px;
  font-weight: 700;
  color: #18181b;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.deck-use {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  font-size: 11.5px;
  font-weight: 600;
  color: #7c3aed;
  flex-shrink: 0;
}
.art-float {
  position: absolute;
  left: -16px;
  bottom: 48px;
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 11px 16px 11px 12px;
  border-radius: 18px;
  background: rgb(255 255 255 / 0.94);
  -webkit-backdrop-filter: blur(16px);
  backdrop-filter: blur(16px);
  border: 1px solid rgb(124 58 237 / 0.14);
  box-shadow: 0 18px 40px -14px rgb(76 29 149 / 0.28);
  text-align: left;
}
.art-float-ic {
  width: 36px;
  height: 36px;
  border-radius: 11px;
  background: linear-gradient(135deg, #8b5cf6, #6d28d9);
  color: #fff;
  display: grid;
  place-items: center;
  box-shadow: 0 6px 14px -4px rgb(124 58 237 / 0.55);
}
.art-float-txt { display: flex; flex-direction: column; gap: 2px; }
.art-float-txt strong { font-size: 13px; color: #18181b; }
.art-float-txt span { font-size: 11px; color: #71717a; }

/* 细线指标带 */
.hero-stats {
  margin: 60px auto 0;
  padding: 24px 8px 0;
  border-top: 1px solid rgb(24 24 27 / 0.08);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 0;
}
.hstat {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 148px;
  padding: 0 28px;
  border-right: 1px solid rgb(24 24 27 / 0.08);
}
.hstat:last-child { border-right: 0; }
.hstat strong { font-size: 26px; font-weight: 850; letter-spacing: -0.03em; color: #18181b; font-variant-numeric: tabular-nums; }
.hstat span { font-size: 12px; font-weight: 600; color: #71717a; }

/* ================= 通用 SECTION ================= */
.section-head {
  width: min(1200px, calc(100% - 48px));
  margin: 0 auto 30px;
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 20px;
}
.eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 12.5px;
  font-weight: 800;
  letter-spacing: 0.12em;
  color: #7c3aed;
}
.eyebrow::before { content: ''; width: 20px; height: 2px; border-radius: 2px; background: #7c3aed; }
.section-head h2 {
  margin: 12px 0 0;
  font-size: 34px;
  font-weight: 850;
  letter-spacing: -0.03em;
  color: #0f0d1a;
}
.sec-sub { margin: 10px 0 0; font-size: 14px; color: #6b7280; }
.more {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 10px 18px;
  border-radius: 12px;
  background: #fff;
  border: 1px solid rgb(24 24 27 / 0.08);
  color: #6d28d9;
  font-size: 13px;
  font-weight: 700;
  text-decoration: none;
  box-shadow: 0 2px 6px rgb(24 24 27 / 0.04);
  transition: background 0.14s ease, border-color 0.14s ease;
}
.more:hover { background: #f5f3ff; border-color: rgb(124 58 237 / 0.28); }

/* ================= BENTO 能力矩阵 ================= */
.features { padding: 92px 0 20px; }
.bento {
  width: min(1200px, calc(100% - 48px));
  margin: 0 auto;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 22px;
}
.bcard {
  position: relative;
  padding: 28px;
  border-radius: 26px;
  background: #fff;
  border: 1px solid rgb(15 23 42 / 0.07);
  box-shadow: 0 2px 6px rgb(24 24 27 / 0.03), 0 20px 48px -28px rgb(76 29 149 / 0.16);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 24px;
  overflow: hidden;
  transition: transform 0.2s ease, box-shadow 0.2s ease, border-color 0.2s ease;
}
.bcard:hover {
  transform: translateY(-3px);
  border-color: rgb(124 58 237 / 0.2);
  box-shadow: 0 8px 20px rgb(24 24 27 / 0.04), 0 28px 60px -26px rgb(124 58 237 / 0.24);
}
.bcard-top { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; }
.bhead { display: flex; align-items: center; gap: 15px; }
.f-icon {
  width: 48px;
  height: 48px;
  border-radius: 14px;
  background: linear-gradient(135deg, #8b5cf6 0%, #7c3aed 52%, #6d28d9 100%);
  color: #fff;
  display: grid;
  place-items: center;
  flex-shrink: 0;
  box-shadow: 0 10px 22px -8px rgb(124 58 237 / 0.6), inset 0 1px 0 rgb(255 255 255 / 0.28);
}
.bhead h3 { margin: 0; font-size: 19px; font-weight: 800; letter-spacing: -0.01em; color: #18181b; }
.bhead p { margin: 5px 0 0; font-size: 13px; color: #6b7280; line-height: 1.5; }
.bgo {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  color: #6d28d9;
  background: #f5f3ff;
  text-decoration: none;
  flex-shrink: 0;
  transition: background 0.14s ease, color 0.14s ease;
}
.bgo:hover { background: #7c3aed; color: #fff; }

/* 微组件通用盒 */
.widget {
  border-radius: 18px;
  background: #f8f7fb;
  border: 1px solid rgb(24 24 27 / 0.055);
  padding: 20px;
  min-height: 138px;
  display: flex;
  align-items: center;
}
/* 比例与画质选择器 */
.w-ratio { justify-content: space-between; gap: 20px; flex-wrap: wrap; }
.ratio-shapes { display: flex; align-items: flex-end; gap: 12px; }
.rs {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  height: 76px;
  padding: 8px 9px 6px;
  border-radius: 11px;
  background: #fff;
  border: 1px solid rgb(24 24 27 / 0.07);
  min-width: 52px;
  font-size: 11px;
  font-weight: 700;
  color: #71717a;
  transition: border-color 0.14s ease, background 0.14s ease, color 0.14s ease;
}
.rs .box { display: block; border: 2px solid #a1a1aa; border-radius: 3px; background: #f4f4f5; }
.rs .b11 { width: 26px; height: 26px; }
.rs .b169 { width: 34px; height: 20px; }
.rs .b916 { width: 17px; height: 28px; }
.rs .b43 { width: 30px; height: 23px; }
.rs.on { background: #f5f3ff; border-color: #7c3aed; color: #6d28d9; box-shadow: 0 4px 12px -4px rgb(124 58 237 / 0.25); }
.rs.on .box { border-color: #7c3aed; background: #ede9fe; }
.qual-pills { display: flex; flex-direction: column; gap: 7px; }
.qual-pills span {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 62px;
  height: 32px;
  padding: 0 14px;
  border-radius: 9px;
  background: #fff;
  border: 1px solid rgb(24 24 27 / 0.08);
  font-size: 12px;
  font-weight: 700;
  color: #52525b;
}
.qual-pills span.on {
  background: linear-gradient(135deg, #8b5cf6, #6d28d9);
  border-color: transparent;
  color: #fff;
  box-shadow: 0 6px 14px -4px rgb(124 58 237 / 0.55);
}

/* 视频时间轴 */
.w-time { flex-direction: column; align-items: stretch; justify-content: center; gap: 16px; }
.time-row { display: flex; align-items: center; gap: 14px; }
.t-play {
  width: 32px;
  height: 32px;
  border-radius: 999px;
  background: #ede9fe;
  color: #6d28d9;
  display: grid;
  place-items: center;
  flex-shrink: 0;
}
.t-track {
  position: relative;
  flex: 1;
  height: 8px;
  border-radius: 999px;
  background: #e6e3ef;
}
.t-fill {
  position: absolute;
  left: 0; top: 0; bottom: 0;
  width: 42%;
  border-radius: 999px;
  background: linear-gradient(90deg, #8b5cf6, #7c3aed);
}
.t-head {
  position: absolute;
  left: 42%; top: 50%;
  transform: translate(-50%, -50%);
  width: 20px; height: 20px;
  border-radius: 50%;
  background: #fff;
  border: 4px solid #7c3aed;
  box-shadow: 0 2px 8px rgb(124 58 237 / 0.4);
}
.t-val {
  font-size: 12px;
  font-weight: 800;
  color: #6d28d9;
  background: #ede9fe;
  padding: 3px 9px;
  border-radius: 7px;
  font-variant-numeric: tabular-nums;
}
.t-meta { display: flex; align-items: center; justify-content: space-between; gap: 10px; flex-wrap: wrap; }
.t-range { font-size: 11.5px; font-weight: 600; color: #71717a; }
.t-chips { display: flex; gap: 6px; }
.t-chips span {
  font-size: 11px;
  font-weight: 700;
  color: #52525b;
  background: #fff;
  border: 1px solid rgb(24 24 27 / 0.08);
  border-radius: 7px;
  padding: 3px 10px;
}
.t-chips span.on { color: #6d28d9; background: #f5f3ff; border-color: rgb(124 58 237 / 0.35); }

/* 参考素材流 */
.w-flow { justify-content: center; gap: 22px; }
.wf-stack { position: relative; width: 84px; height: 76px; flex-shrink: 0; }
.wf-thumb {
  position: absolute;
  width: 52px;
  height: 52px;
  border-radius: 13px;
  border: 3px solid #fff;
  box-shadow: 0 6px 16px -6px rgb(24 24 27 / 0.22);
}
.wf-thumb.t1 { left: 0; top: 16px; background: linear-gradient(135deg, #e9d5ff, #c4b5fd); transform: rotate(-10deg); }
.wf-thumb.t2 { left: 20px; top: 6px; background: linear-gradient(135deg, #ddd6fe, #a78bfa); transform: rotate(4deg); }
.wf-thumb.t3 {
  left: 38px; top: 22px;
  background: #fff;
  border: 1.5px dashed #a78bfa;
  color: #7c3aed;
  font-size: 18px;
  font-weight: 700;
  display: grid;
  place-items: center;
}
.wf-line { display: flex; align-items: center; width: 52px; }
.wf-line span { position: relative; width: 100%; height: 2px; background: linear-gradient(90deg, #c4b5fd, #7c3aed); }
.wf-line span::after {
  content: '';
  position: absolute;
  right: 0; top: 50%;
  width: 8px; height: 8px;
  border-top: 2px solid #7c3aed;
  border-right: 2px solid #7c3aed;
  transform: translateY(-50%) rotate(45deg);
}
.wf-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  font-size: 11.5px;
  font-weight: 700;
  color: #6d28d9;
}
.wf-main {
  width: 76px;
  height: 76px;
  border-radius: 18px;
  background: linear-gradient(135deg, #f5f3ff, #ede9fe);
  border: 1.5px solid rgb(124 58 237 / 0.35);
  box-shadow: 0 10px 24px -10px rgb(124 58 237 / 0.35);
}

/* 开放 API 深墨紫代码卡 */
.bcard--dark {
  background:
    radial-gradient(110% 90% at 100% 0%, rgb(139 92 246 / 0.26), transparent 65%),
    linear-gradient(145deg, #1b1429 0%, #130e1d 100%);
  border-color: rgb(139 92 246 / 0.22);
  box-shadow: 0 24px 56px -24px rgb(27 20 41 / 0.6);
}
.bcard--dark h3 { color: #fff; }
.bcard--dark .bhead p { color: rgb(255 255 255 / 0.6); }
.f-icon--glass {
  background: rgb(139 92 246 / 0.2);
  border: 1px solid rgb(167 139 250 / 0.3);
  color: #e9d5ff;
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.12);
}
.bgo--dark { background: rgb(255 255 255 / 0.08); color: #ddd6fe; }
.bgo--dark:hover { background: #8b5cf6; color: #fff; }
.codebox {
  border-radius: 16px;
  background: rgb(12 8 20 / 0.65);
  border: 1px solid rgb(167 139 250 / 0.18);
  overflow: hidden;
  min-height: 138px;
  display: flex;
  flex-direction: column;
  justify-content: center;
}
.codebar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 13px 18px;
  border-bottom: 1px solid rgb(167 139 250 / 0.14);
}
.method {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 10.5px;
  font-weight: 800;
  letter-spacing: 0.06em;
  padding: 3px 8px;
  border-radius: 6px;
  color: #4ade80;
  background: rgb(34 197 94 / 0.14);
  border: 1px solid rgb(74 222 128 / 0.24);
}
.endpoint { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12.5px; color: #e4e4e7; }
.codebody { margin: 0; padding: 16px 18px 4px; font-size: 13px; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; line-height: 1.7; }
.codebody .p { color: #71717a; }
.codebody .k { color: #c4b5fd; }
.codebody .s { color: #f5d0fe; }

/* ================= 灵感杂志画廊 ================= */
.gallery { padding: 92px 0 20px; }
.work-grid {
  width: min(1200px, calc(100% - 48px));
  margin: 0 auto;
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  grid-auto-flow: dense;
  gap: 20px;
}
.work-card {
  margin: 0;
  padding: 7px;
  border-radius: 20px;
  background: #fff;
  border: 1px solid rgb(15 23 42 / 0.06);
  box-shadow: 0 2px 6px rgb(24 24 27 / 0.03), 0 16px 36px -22px rgb(24 24 27 / 0.2);
  cursor: pointer;
  outline: none;
  display: flex;
  flex-direction: column;
  transition: transform 0.22s cubic-bezier(0.2, 0.8, 0.2, 1), box-shadow 0.22s ease, border-color 0.22s ease;
}
.work-card--hero { grid-column: span 2; grid-row: span 2; }
.work-card:hover, .work-card:focus-visible {
  transform: translateY(-4px);
  border-color: rgb(124 58 237 / 0.24);
  box-shadow: 0 10px 24px rgb(24 24 27 / 0.05), 0 26px 54px -22px rgb(124 58 237 / 0.28);
}
.work-img {
  position: relative;
  aspect-ratio: 3 / 2;
  border-radius: 13px;
  overflow: hidden;
  background: #f3f4f6;
}
.work-card--hero .work-img { flex: 1; aspect-ratio: auto; min-height: 300px; }
.work-img img { width: 100%; height: 100%; object-fit: cover; display: block; transition: transform 0.4s ease; }
.work-card:hover .work-img img { transform: scale(1.04); }
.work-idx {
  position: absolute;
  top: 10px;
  left: 10px;
  padding: 3px 8px;
  border-radius: 7px;
  background: rgb(20 16 32 / 0.58);
  -webkit-backdrop-filter: blur(6px);
  backdrop-filter: blur(6px);
  color: #fff;
  font-size: 10.5px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}
.work-cap {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 11px 7px 6px;
}
.work-name { font-size: 13px; font-weight: 700; color: #18181b; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.work-use {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  font-weight: 600;
  color: #7c3aed;
  flex-shrink: 0;
  opacity: 0;
  transform: translateX(-4px);
  transition: opacity 0.16s ease, transform 0.16s ease;
}
.work-card:hover .work-use, .work-card:focus-visible .work-use { opacity: 1; transform: translateX(0); }
.work-cta {
  grid-column: span 2;
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 22px 26px;
  border-radius: 20px;
  text-decoration: none;
  background: linear-gradient(135deg, #f5f3ff 0%, #ede9fe 100%);
  border: 1.5px dashed rgb(124 58 237 / 0.35);
  transition: background 0.16s ease, border-color 0.16s ease;
}
.work-cta:hover { border-color: #7c3aed; border-style: solid; }
.work-cta-ic {
  width: 48px;
  height: 48px;
  border-radius: 14px;
  background: linear-gradient(135deg, #8b5cf6, #6d28d9);
  color: #fff;
  display: grid;
  place-items: center;
  flex-shrink: 0;
  box-shadow: 0 10px 22px -8px rgb(124 58 237 / 0.55);
}
.work-cta-txt { display: flex; flex-direction: column; gap: 4px; flex: 1; min-width: 0; }
.work-cta-txt strong { font-size: 16px; font-weight: 800; color: #4c1d95; }
.work-cta-txt small { font-size: 12px; color: #7e6ca8; }
.work-cta-arrow {
  width: 38px;
  height: 38px;
  border-radius: 999px;
  background: #fff;
  color: #6d28d9;
  display: grid;
  place-items: center;
  box-shadow: 0 4px 12px rgb(124 58 237 / 0.14);
  flex-shrink: 0;
}
.gallery-empty { text-align: center; color: #71717a; font-size: 14px; padding: 40px 0; }

/* ================= CTA ================= */
.cta {
  position: relative;
  overflow: hidden;
  width: min(1200px, calc(100% - 48px));
  margin: 96px auto 88px;
  padding: 78px 32px;
  border-radius: 32px;
  text-align: center;
  background: linear-gradient(135deg, #8b5cf6 0%, #7c3aed 52%, #6d28d9 100%);
  box-shadow: 0 32px 72px -24px rgb(124 58 237 / 0.6), inset 0 1px 0 rgb(255 255 255 / 0.3);
}
.cta-bg {
  position: absolute;
  inset: 0;
  pointer-events: none;
  background-image:
    linear-gradient(to right, rgb(255 255 255 / 0.09) 1px, transparent 1px),
    linear-gradient(to bottom, rgb(255 255 255 / 0.09) 1px, transparent 1px);
  background-size: 40px 40px;
  -webkit-mask-image: radial-gradient(60% 80% at 50% 50%, #000, transparent 85%);
  mask-image: radial-gradient(60% 80% at 50% 50%, #000, transparent 85%);
}
.cta::after {
  content: '';
  position: absolute;
  width: 420px; height: 420px;
  right: -120px; top: -200px;
  border-radius: 50%;
  background: radial-gradient(circle, rgb(255 255 255 / 0.18), transparent 70%);
  pointer-events: none;
}
.cta h2 { position: relative; margin: 0; font-size: clamp(28px, 3.4vw, 40px); font-weight: 850; letter-spacing: -0.03em; color: #fff; }
.cta p { position: relative; margin: 14px 0 30px; font-size: 15.5px; color: rgb(255 255 255 / 0.84); }
.cta-btn {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 52px;
  padding: 0 32px;
  border-radius: 14px;
  background: #fff;
  color: #6d28d9;
  font-size: 15px;
  font-weight: 800;
  text-decoration: none;
  box-shadow: 0 16px 32px -12px rgb(20 8 40 / 0.5);
  transition: transform 0.15s ease, box-shadow 0.15s ease;
}
.cta-btn:hover { transform: translateY(-2px); box-shadow: 0 20px 40px -12px rgb(20 8 40 / 0.6); }

/* ================= FOOTER ================= */
.foot { background: #fff; border-top: 1px solid rgb(24 24 27 / 0.07); }
.foot-inner { max-width: 1200px; margin: 0 auto; padding: 56px 24px 32px; }
.f-grid { display: grid; grid-template-columns: 2.2fr 1fr 1fr 1fr; gap: 36px; }
.f-logo { display: flex; align-items: center; gap: 10px; }
.f-logo-img { width: 30px; height: 30px; border-radius: 8px; }
.f-word { font-size: 19px; font-weight: 800; color: #0f0d1a; }
.f-desc { margin: 16px 0 0; max-width: 340px; font-size: 13px; line-height: 1.7; color: #6b7280; }
.f-social { margin-top: 18px; display: flex; gap: 8px; }
.fs-item {
  width: 34px; height: 34px;
  border-radius: 10px;
  display: grid; place-items: center;
  background: #f7f7f9;
  border: 1px solid rgb(24 24 27 / 0.06);
  color: #52525b;
  cursor: pointer;
  transition: color 0.14s ease, border-color 0.14s ease, background 0.14s ease;
}
.fs-item:hover { color: #6d28d9; border-color: rgb(124 58 237 / 0.3); background: #f5f3ff; }
.f-col { display: flex; flex-direction: column; gap: 11px; }
.f-col-h { font-size: 13px; font-weight: 800; color: #18181b; margin-bottom: 4px; }
.f-link { font-size: 13px; color: #6b7280; text-decoration: none; transition: color 0.14s ease; width: fit-content; }
.f-link:hover { color: #7c3aed; }
.f-bottom {
  margin-top: 44px;
  padding-top: 22px;
  border-top: 1px solid rgb(24 24 27 / 0.06);
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  color: #9ca3af;
}

/* 滚动入场 */
.reveal { opacity: 0; translate: 0 22px; transition: opacity 0.55s ease, translate 0.55s cubic-bezier(0.2, 0.8, 0.2, 1); }
.reveal.in { opacity: 1; translate: 0 0; }
@media (prefers-reduced-motion: reduce) { .reveal { opacity: 1; translate: none; transition: none; } }

@media (max-width: 960px) {
  .hero { padding-top: 100px; }
  .hero-deck { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 18px; max-width: 680px; margin-left: auto; margin-right: auto; }
  .deck-card.d1, .deck-card.d3 { margin-top: 0; }
  .art-float { left: 50%; transform: translateX(-50%); bottom: -26px; }
  .hero-stats { margin-top: 64px; }
  .hstat { min-width: 120px; padding: 0 18px; margin-bottom: 14px; }
  .bento { grid-template-columns: 1fr; }
  .work-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .work-card--hero { grid-column: span 2; grid-row: auto; }
  .work-card--hero .work-img { aspect-ratio: 16 / 9; flex: none; }
  .work-cta { grid-column: span 2; }
  .f-grid { grid-template-columns: 1fr 1fr; }
  .f-brand { grid-column: 1 / -1; }
}

@media (max-width: 600px) {
  .hero { padding: 92px 16px 56px; }
  .title { font-size: 40px; letter-spacing: -0.03em; }
  .subtitle { font-size: 15px; }
  .composer { border-radius: 18px; padding: 7px 7px 7px 12px; gap: 8px; }
  .composer input { font-size: 13.5px; height: 40px; }
  .composer-go { height: 44px; padding: 0 16px; font-size: 14px; }
  .hero-deck { gap: 12px; margin-top: 36px; }
  .deck-mat { padding: 6px; border-radius: 18px; }
  .deck-img { border-radius: 13px; }
  .deck-cap { padding: 8px 4px 4px; }
  .deck-use { display: none; }
  .art-float { bottom: -34px; padding: 9px 13px 9px 10px; }
  .hero-stats { gap: 6px 0; padding-top: 20px; }
  .hstat { min-width: 33.333%; padding: 6px 4px; border-right: 0; }
  .hstat strong { font-size: 22px; }
  .section-head { flex-direction: column; align-items: flex-start; margin-bottom: 22px; width: calc(100% - 32px); }
  .section-head h2 { font-size: 27px; }
  .bento, .work-grid, .cta { width: calc(100% - 32px); }
  .features, .gallery { padding-top: 64px; }
  .bcard { padding: 20px; border-radius: 22px; }
  .bhead { align-items: flex-start; gap: 12px; }
  .f-icon { width: 42px; height: 42px; border-radius: 12px; }
  .bhead h3 { font-size: 17px; }
  .widget { padding: 14px; min-height: 120px; }
  .w-ratio { gap: 12px; }
  .ratio-shapes { gap: 6px; }
  .rs { min-width: 44px; padding: 6px 5px 5px; font-size: 10px; }
  .qual-pills { flex-direction: row; flex-wrap: wrap; }
  .qual-pills span { min-width: 48px; height: 28px; }
  .wf-line { width: 24px; }
  .work-grid { grid-template-columns: 1fr; }
  .work-card--hero, .work-cta { grid-column: auto; }
  .work-use { opacity: 1; transform: none; }
  .cta { margin-top: 64px; margin-bottom: 56px; padding: 52px 22px; border-radius: 24px; }
  .f-grid { grid-template-columns: 1fr 1fr; gap: 28px; }
  .f-bottom { flex-direction: column; align-items: flex-start; gap: 8px; }
}
</style>
