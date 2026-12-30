<template>
  <div class="home">

    <!-- Hero：v3 极简宣言 + 双层创作指挥台 + 五列错落全幅画廊 -->
    <section class="hero">
      <div class="hero-bg" aria-hidden="true"></div>

      <div class="hero-inner">
        <router-link to="/user" class="status-pill">
          <i class="status-dot"></i>
          <span>{{ modelsLoaded ? `${onlineModels.length} 个模型在线` : '多模型在线' }} · {{ hasVideo ? '图像与视频' : '图像' }}一站创作</span>
          <Icon name="arrow" :size="12" />
        </router-link>

        <h1 class="hero-title">让想象，<span class="hero-accent">即刻成画</span></h1>
        <p class="hero-sub">{{ site.subtitle || '输入一句话，或拖入一张图，生成你的专属视觉作品' }}</p>

        <!-- v3 PromptBox：多行输入 + 底部模式/模型/参数栏 + 紫罗兰生成按钮 -->
        <div class="composer-wrap">
          <div class="prompt-box" :class="{ focused: boxFocused }">
            <textarea
              ref="inputRef"
              v-model="prompt"
              rows="2"
              class="prompt-input"
              placeholder="描述你想要的画面，如：黄昏麦田里奔跑的金毛…"
              @focus="boxFocused = true"
              @blur="boxFocused = false"
              @keydown="onPromptKeydown"
            ></textarea>

            <div class="prompt-bar">
              <!-- 生图 / 生视频 分段切换 -->
              <div class="v3-seg" role="tablist" aria-label="创作模式">
                <button
                  type="button"
                  role="tab"
                  :aria-selected="heroMode === 'image'"
                  class="v3-seg-btn"
                  :class="{ on: heroMode === 'image' }"
                  @click="setHeroMode('image')"
                >
                  <Icon name="image" :size="13" />
                  <span>生图</span>
                </button>
                <button
                  v-if="hasVideo"
                  type="button"
                  role="tab"
                  :aria-selected="heroMode === 'video'"
                  class="v3-seg-btn"
                  :class="{ on: heroMode === 'video' }"
                  @click="setHeroMode('video')"
                >
                  <Icon name="video" :size="13" />
                  <span>生视频</span>
                </button>
              </div>

              <!-- 模型选择器 -->
              <div v-if="modeModels.length" class="bar-select">
                <SelectMenu
                  v-model="selectedModelId"
                  :options="modelOptions"
                  placeholder="选择模型"
                  mono
                  compact
                />
              </div>

              <!-- 比例 · 画质 / 分辨率 联合胶囊 -->
              <div ref="paramMenuRef" class="relative bar-param-wrap">
                <button
                  type="button"
                  class="param-trigger"
                  :aria-expanded="paramOpen"
                  @click.stop="paramOpen = !paramOpen"
                >
                  <span>{{ paramSummary }}</span>
                  <Icon name="chevron" :size="13" class="param-chev" :class="{ open: paramOpen }" />
                </button>

                <transition name="pop">
                  <div v-if="paramOpen" class="param-popover" @click.stop>
                    <div v-if="availableRatios.length" class="pp-group">
                      <div class="pp-label">比例</div>
                      <div class="pp-opts">
                        <button
                          v-for="r in availableRatios"
                          :key="r"
                          type="button"
                          class="pp-opt"
                          :class="{ on: selectedRatio === r }"
                          @click="selectedRatio = r"
                        >{{ r }}</button>
                      </div>
                    </div>
                    <div v-if="availableQualities.length" class="pp-group">
                      <div class="pp-label">{{ heroMode === 'video' ? '分辨率' : '画质' }}</div>
                      <div class="pp-opts">
                        <button
                          v-for="q in availableQualities"
                          :key="q"
                          type="button"
                          class="pp-opt"
                          :class="{ on: selectedQuality === q }"
                          @click="selectedQuality = q"
                        >{{ q }}</button>
                      </div>
                    </div>
                  </div>
                </transition>
              </div>

              <span class="bar-spacer"></span>

              <button type="button" class="gen-btn" @click="go" aria-label="生成">
                <span>生成</span>
                <Icon name="arrow" :size="14" class="gen-arrow" />
              </button>
            </div>
          </div>

          <!-- 灵感胶囊 -->
          <div class="ideas">
            <button
              v-for="t in tips"
              :key="t"
              type="button"
              class="idea-pill"
              @click="prompt = t; go()"
            >{{ t }}</button>
          </div>
        </div>
      </div>

      <!-- v3 五列错落全幅画廊舞台 -->
      <div v-if="heroSlots.length" class="stage-wrap">
        <div class="hero-stage">
          <figure
            v-for="(a, i) in heroSlots"
            :key="a.id"
            class="stage-card"
            :class="[a.ph ? 'ph' : '', i % 2 === 1 ? 'tall' : 'offset']"
            role="button"
            tabindex="0"
            :title="a.prompt ? `用「${a.title}」的提示词去创作` : a.title"
            @click="!a.ph && goStudio(a.prompt)"
            @keydown.enter="!a.ph && goStudio(a.prompt)"
          >
            <img v-if="!a.ph" :src="imgSrc(a.image)" :alt="a.title" />
            <figcaption class="stage-cap">
              <span class="stage-title">{{ a.title || '灵感作品' }}</span>
              <span class="stage-use">创作 <Icon name="arrow" :size="11" /></span>
            </figcaption>
          </figure>
        </div>

        <div class="stage-stats">
          <div class="hstat"><strong>{{ modelsLoaded ? onlineModels.length : '—' }}</strong><span>在线模型</span></div>
          <div class="hstat"><strong>{{ imageQualities.length || 3 }}</strong><span>图像档位</span></div>
          <div class="hstat"><strong>{{ maxRefImages || 6 }}</strong><span>参考素材上限</span></div>
          <div class="hstat"><strong>/v1</strong><span>开放 API</span></div>
          <div class="hstat"><strong>0 风险</strong><span>失败自动退款</span></div>
        </div>
      </div>
    </section>

    <!-- 01 · 能力矩阵 -->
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
            <router-link :to="{ path: '/user', query: { ratio: previewRatio, resolution: previewQuality } }" class="bgo" aria-label="去画图像"><Icon name="arrow" :size="15" /></router-link>
          </div>
          <div class="widget w-ratio">
            <div class="ratio-shapes">
              <button
                v-for="r in ['1:1', '16:9', '9:16', '4:3']"
                :key="r"
                type="button"
                class="rs"
                :class="{ on: previewRatio === r }"
                @click="previewRatio = r"
              >
                <i class="box" :class="'b' + r.replace(':', '')"></i>
                <span>{{ r }}</span>
              </button>
            </div>
            <div class="qual-pills">
              <button
                v-for="q in (imageQualities.length ? imageQualities : ['1K', '2K', '4K'])"
                :key="q"
                type="button"
                :class="{ on: previewQuality === q }"
                @click="previewQuality = q"
              >{{ q }}</button>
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
                <div class="t-fill" :style="{ width: ((previewSecs - 5) / 10) * 100 + '%' }"></div>
                <i class="t-head" :style="{ left: ((previewSecs - 5) / 10) * 100 + '%' }"></i>
              </div>
              <span class="t-val">{{ previewSecs }}s</span>
            </div>
            <div class="t-meta">
              <span class="t-range">区间 5s – 15s · 自由拉杆</span>
              <div class="t-chips">
                <button v-for="s in [5, 10, 15]" :key="s" type="button" :class="{ on: previewSecs === s }" @click="previewSecs = s">{{ s }}s</button>
              </div>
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
            <pre class="codebody"><code><span class="p">{</span> <span class="k">"model"</span><span class="p">:</span> <span class="s">"gemini-3-pro"</span><span class="p">,</span> <span class="k">"size"</span><span class="p">:</span> <span class="s">"2K"</span> <span class="p">}</span></code></pre>
          </div>
        </div>
      </div>
    </section>

    <!-- 02 · 灵感作品 -->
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
            <figcaption class="work-overlay">
              <span class="work-name">{{ w.title }}</span>
              <span class="work-use">用此提示词 <Icon name="arrow" :size="12" /></span>
            </figcaption>
          </div>
        </figure>
        <router-link to="/user" class="work-cta" :class="workCtaClass">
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
            <p class="f-desc">按需计费的 AI 视觉创作平台——{{ modelsLoaded ? `${onlineModels.length} 个模型在线，` : '' }}按真实模型档位计费，只为实际生成的内容付费。</p>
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
import SelectMenu from '../components/SelectMenu.vue'
import { api, generatedUrl } from '../api'
import { site } from '../site'
import { isAuthed, openLogin } from '../auth'
import { sellableQualities } from '../videoCaps'
import { sortResolutions } from '../utils/format'

const router = useRouter()
const prompt = ref('')
const inputRef = ref(null)
const boxFocused = ref(false)
const onlineModels = ref([])
const modelsLoaded = ref(false)

const hasVideo = computed(() => onlineModels.value.some(m => m.type === 'video'))
const imageModels = computed(() => onlineModels.value.filter(m => m.type === 'image'))
const videoModels = computed(() => onlineModels.value.filter(m => m.type === 'video'))
const textModels = computed(() => onlineModels.value.filter(m => m.type === 'text'))
const imageQualities = computed(() => [...new Set(imageModels.value.flatMap(m => sellableQualities(m)))])
const maxRefImages = computed(() => Math.max(0, ...imageModels.value.map(m => Number(m.max_reference_images || 0))))

// v3 PromptBox controls
const heroMode = ref('image')
const selectedModelId = ref('')
const selectedRatio = ref('1:1')
const selectedQuality = ref('1K')
const paramOpen = ref(false)
const paramMenuRef = ref(null)

const modeModels = computed(() => heroMode.value === 'video' ? videoModels.value : imageModels.value)
const modelOptions = computed(() => modeModels.value.map(m => ({ value: m.id, label: m.alias || m.name || m.id })))
const selectedModel = computed(() => modeModels.value.find(m => m.id === selectedModelId.value) || modeModels.value[0] || null)

const availableRatios = computed(() => {
  const r = selectedModel.value?.ratios || []
  if (r.length) return r
  return heroMode.value === 'video' ? ['16:9', '9:16', '1:1'] : ['1:1', '3:4', '4:3', '9:16', '16:9']
})
const availableQualities = computed(() => {
  const q = sellableQualities(selectedModel.value)
  if (q.length) return sortResolutions(q)
  return heroMode.value === 'video' ? ['720p', '1080p'] : ['1K', '2K', '4K']
})

const paramSummary = computed(() => {
  const r = selectedRatio.value || availableRatios.value[0] || '1:1'
  const q = selectedQuality.value || availableQualities.value[0] || ''
  return q ? `${r} · ${q}` : r
})

function syncModelDefaults() {
  if (!modeModels.value.some(m => m.id === selectedModelId.value)) {
    selectedModelId.value = modeModels.value[0]?.id || ''
  }
  if (!availableRatios.value.includes(selectedRatio.value)) {
    selectedRatio.value = availableRatios.value[0] || '1:1'
  }
  if (!availableQualities.value.includes(selectedQuality.value)) {
    selectedQuality.value = availableQualities.value[0] || ''
  }
}

watch(selectedModelId, syncModelDefaults)
function setHeroMode(m) {
  if (heroMode.value === m) return
  heroMode.value = m
  selectedModelId.value = (m === 'video' ? videoModels.value[0]?.id : imageModels.value[0]?.id) || ''
  syncModelDefaults()
}

// Interactive preview state in Bento card 1 & 2
const previewRatio = ref('1:1')
const previewQuality = ref('2K')
const previewSecs = ref(10)
watch(imageQualities, (qs) => {
  if (qs.length && !qs.includes(previewQuality.value)) {
    previewQuality.value = qs[1] || qs[0]
  }
}, { immediate: true })

// 展示位：Hero 舞台固定 5 列错落展示（hero → work → 内置兜底补足 5 张）
const carouselItems = ref([])
const carouselLoading = ref(true)
const PH_SLOTS = Array.from({ length: 5 }, (_, i) => ({ id: 'ph-' + (i + 1), ph: true }))
const heroSlots = computed(() => (carouselLoading.value && !carouselItems.value.length) ? PH_SLOTS : carouselItems.value.slice(0, 5))
const inspireItems = ref([])
const workCtaClass = computed(() => {
  const n = inspireItems.value.length
  if (n < 5) return 'work-cta--span2'
  const rem = (n - 5) % 4
  if (rem === 0) return 'work-cta--span4'
  if (rem === 1) return 'work-cta--span3'
  if (rem === 2) return 'work-cta--span2'
  return 'work-cta--span1'
})

const FALLBACK_HERO = [
  { id: 'fb-h1', title: '熔金落日', prompt: '熔金色落日余晖，湖面微光', image: '/showcase/hero-3.svg' },
  { id: 'fb-h2', title: '霓虹都市', prompt: '雨夜霓虹街道，赛博朋克光影', image: '/showcase/hero-1.svg' },
  { id: 'fb-h3', title: '深海蓝调', prompt: '深海蓝调梦境，光斑浮动', image: '/showcase/hero-2.svg' },
  { id: 'fb-h4', title: '翡翠星野', prompt: '翡翠色星野与极光', image: '/showcase/hero-4.svg' },
  { id: 'fb-h5', title: '水墨远山', prompt: '东方水墨远山，云雾缭绕，极简意境', image: '/showcase/work-1.svg' },
]
const FALLBACK_WORKS = [1, 2, 3, 4, 5, 6, 7].map(i => ({
  id: 'fb-w' + i, title: '灵感作品 ' + i, prompt: '', image: `/showcase/work-${i}.svg`,
}))

let revealObs = null
let revealFallbackTimer = null

function onDocClick(e) {
  if (paramOpen.value && paramMenuRef.value && !paramMenuRef.value.contains(e.target)) {
    paramOpen.value = false
  }
}

onMounted(async () => {
  document.addEventListener('mousedown', onDocClick)
  try {
    const [m, sc] = await Promise.all([
      api('/managed-models'),
      api('/showcase'),
    ])
    onlineModels.value = (m.data?.data || []).filter(model => model.sellable)
    syncModelDefaults()
    const data = sc.data?.data || {}
    const pool = [...(data.hero || []), ...(data.work || [])].filter(i => i.image)
    const filled = [...pool]
    for (const fb of FALLBACK_HERO) {
      if (filled.length >= 5) break
      if (!filled.some(x => x.image === fb.image)) filled.push(fb)
    }
    carouselItems.value = filled.slice(0, 5)
    inspireItems.value = (data.work || []).length ? data.work : FALLBACK_WORKS
    carouselLoading.value = false
  } catch {
    carouselItems.value = FALLBACK_HERO
    inspireItems.value = FALLBACK_WORKS
    carouselLoading.value = false
  } finally {
    modelsLoaded.value = true
  }
  await nextTick()
  if (typeof IntersectionObserver === 'undefined') {
    document.querySelectorAll('.home .reveal').forEach(el => el.classList.add('in'))
    return
  }
  revealObs = new IntersectionObserver((entries) => {
    for (const en of entries) {
      if (en.isIntersecting) {
        en.target.classList.add('in')
        revealObs.unobserve(en.target)
      }
    }
  }, { threshold: 0.05 })
  document.querySelectorAll('.home .reveal').forEach(el => revealObs.observe(el))
  // Safety fallback so scrolled sections never stay hidden in edge environments
  revealFallbackTimer = setTimeout(() => {
    document.querySelectorAll('.home .reveal').forEach(el => el.classList.add('in'))
  }, 1600)
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onDocClick)
  revealObs?.disconnect()
  clearTimeout(revealFallbackTimer)
})

function buildTarget(withPrompt = '', includeParams = false) {
  const query = {}
  const text = String(withPrompt || '').trim()
  if (text) query.prompt = text
  if (includeParams) {
    if (selectedModelId.value) query.model = selectedModelId.value
    if (selectedRatio.value) query.ratio = selectedRatio.value
    if (selectedQuality.value) query.resolution = selectedQuality.value
  }
  return Object.keys(query).length ? { path: '/user', query } : { path: '/user' }
}

function goStudio(withPrompt = '', includeParams = false) {
  const target = buildTarget(withPrompt, includeParams)
  if (isAuthed()) { router.push(target); return }
  openLogin(router.resolve(target).fullPath)
}

function go() {
  goStudio(prompt.value, true)
}

function onPromptKeydown(e) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    go()
  }
}

const tips = ['雨夜东京小巷', '雪山极光', '和服少女', '水墨神龙', '深海幻境']

function imgSrc(image) {
  if (!image) return ''
  if (/^https?:\/\//i.test(image)) return image
  if (image.startsWith('/')) return image
  return generatedUrl(image)
}

async function copyQqGroup() {
  const g = (site.contact?.qq_group || '').trim()
  if (!g) return
  try {
    await navigator.clipboard.writeText(g)
  } catch { /* ignore */ }
}
</script>

<style scoped>
.home {
  --v3-bg: #f7f7f9;
  --v3-card: #ffffff;
  --v3-soft: #f3f3f5;
  --v3-line: #e9e8ee;
  --v3-fg: #14131a;
  --v3-fg2: #57555f;
  --v3-fg3: #918f9a;
  --v3-p: #7c3aed;
  --v3-pd: #6d28d9;
  --v3-grad: linear-gradient(135deg, #8b5cf6 0%, #7c3aed 52%, #6d28d9 100%);
  --v3-tint: rgba(124, 58, 237, 0.09);
  --v3-ok: #15803d;
  --v3-okb: rgba(34, 197, 94, 0.12);
  background: var(--v3-bg);
  color: var(--v3-fg);
  overflow-x: hidden;
}

/* ================= HERO ================= */
.hero {
  position: relative;
  padding: 48px 24px 24px;
}
.hero-bg {
  position: absolute;
  inset: 0 0 auto 0;
  height: 760px;
  pointer-events: none;
  background:
    radial-gradient(48% 42% at 50% 8%, rgba(139, 92, 246, 0.13), transparent 72%),
    radial-gradient(30% 30% at 15% 28%, rgba(124, 58, 237, 0.055), transparent 75%),
    radial-gradient(30% 30% at 86% 26%, rgba(124, 58, 237, 0.055), transparent 75%);
}
.hero-inner {
  position: relative;
  z-index: 2;
  width: min(920px, 100%);
  margin: 0 auto;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 28px;
  padding: 0 13px;
  border-radius: 999px;
  background: var(--v3-okb);
  color: var(--v3-ok);
  font-size: 12px;
  font-weight: 700;
  text-decoration: none;
  transition: transform 0.15s ease, filter 0.15s ease;
}
.status-pill:hover { filter: brightness(0.96); transform: translateY(-1px); }
.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #16a34a;
  box-shadow: 0 0 0 3px rgba(34, 197, 94, 0.22);
}

.hero-title {
  margin: 16px 0 0;
  font-size: clamp(38px, 4.8vw, 56px);
  font-weight: 900;
  line-height: 1.14;
  letter-spacing: -0.025em;
  color: var(--v3-fg);
}
.hero-accent {
  background: var(--v3-grad);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}
.hero-sub {
  margin: 8px auto 0;
  font-size: 15.5px;
  color: var(--v3-fg2);
  max-width: 620px;
  text-wrap: balance;
}

/* ================= v3 PromptBox ================= */
.composer-wrap {
  width: min(760px, 100%);
  margin: 22px auto 0;
}
.prompt-box {
  background: var(--v3-card);
  border: 1px solid var(--v3-line);
  border-radius: 18px;
  padding: 14px 14px 12px;
  box-shadow: 0 20px 44px -28px rgba(60, 20, 140, 0.45), 0 2px 6px rgba(20, 19, 26, 0.03);
  transition: border-color 0.16s ease, box-shadow 0.16s ease;
  text-align: left;
}
.prompt-box.focused {
  border-color: var(--v3-p);
  box-shadow: 0 0 0 4px rgba(124, 58, 237, 0.11), 0 24px 52px -26px rgba(60, 20, 140, 0.5);
}
.prompt-input {
  width: 100%;
  min-height: 58px;
  padding: 4px 6px;
  border: 0;
  outline: none;
  resize: none;
  background: transparent;
  font-family: inherit;
  font-size: 15px;
  line-height: 1.55;
  color: var(--v3-fg);
}
.prompt-input::placeholder { color: var(--v3-fg3); }

.prompt-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
  padding-top: 10px;
  border-top: 1px solid #f2f1f6;
  flex-wrap: wrap;
}
.v3-seg {
  display: inline-flex;
  padding: 3px;
  border-radius: 11px;
  background: var(--v3-soft);
  gap: 2px;
  flex-shrink: 0;
}
.v3-seg-btn {
  height: 30px;
  padding: 0 12px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--v3-fg3);
  cursor: pointer;
  white-space: nowrap;
  transition: background 0.15s ease, color 0.15s ease, box-shadow 0.15s ease;
}
.v3-seg-btn:hover { color: var(--v3-fg2); }
.v3-seg-btn.on {
  background: var(--v3-card);
  color: var(--v3-fg);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.1);
}

.bar-select {
  min-width: 142px;
  max-width: 210px;
}
.bar-select :deep(.field) {
  height: 36px !important;
  border-radius: 10px !important;
  border-color: var(--v3-line) !important;
  font-size: 12.5px !important;
  font-weight: 600;
  color: var(--v3-fg);
}

.param-trigger {
  height: 36px;
  padding: 0 12px;
  border-radius: 10px;
  border: 1px solid var(--v3-line);
  background: var(--v3-card);
  color: var(--v3-fg);
  font-size: 12.5px;
  font-weight: 600;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  white-space: nowrap;
  cursor: pointer;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}
.param-trigger:hover { border-color: rgba(124, 58, 237, 0.4); }
.param-chev { color: var(--v3-fg3); transition: transform 0.18s ease; }
.param-chev.open { transform: rotate(180deg); color: var(--v3-p); }

.param-popover {
  position: absolute;
  left: 0;
  top: calc(100% + 8px);
  z-index: 30;
  width: 256px;
  padding: 12px;
  border-radius: 16px;
  background: var(--v3-card);
  border: 1px solid var(--v3-line);
  box-shadow: 0 20px 44px -16px rgba(20, 10, 50, 0.25);
}
.pp-group + .pp-group { margin-top: 10px; padding-top: 10px; border-top: 1px solid #f2f1f6; }
.pp-label { font-size: 11px; font-weight: 700; color: var(--v3-fg3); margin-bottom: 6px; }
.pp-opts { display: flex; flex-wrap: wrap; gap: 6px; }
.pp-opt {
  min-width: 44px;
  height: 28px;
  padding: 0 10px;
  border: 0;
  border-radius: 8px;
  background: var(--v3-soft);
  color: var(--v3-fg2);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.14s ease, color 0.14s ease;
}
.pp-opt:hover { color: var(--v3-fg); }
.pp-opt.on {
  background: var(--v3-tint);
  color: var(--v3-pd);
  box-shadow: inset 0 0 0 1.5px var(--v3-p);
}

.bar-spacer { flex: 1; min-width: 4px; }

.gen-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 36px;
  padding: 0 16px;
  border: 0;
  border-radius: 10px;
  background: var(--v3-grad);
  color: #fff;
  font-size: 13px;
  font-weight: 700;
  white-space: nowrap;
  cursor: pointer;
  box-shadow: 0 8px 16px -10px rgba(124, 58, 237, 0.85), inset 0 1px 0 rgba(255, 255, 255, 0.25);
  transition: transform 0.14s ease, filter 0.14s ease, box-shadow 0.14s ease;
}
.gen-btn:hover {
  transform: translateY(-1px);
  filter: brightness(1.06);
  box-shadow: 0 12px 22px -10px rgba(124, 58, 237, 0.9);
}
.gen-btn:active { transform: translateY(0) scale(0.98); }
.gen-arrow { transform: rotate(-90deg); }

/* 灵感胶囊 */
.ideas {
  margin-top: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 8px;
}
.idea-pill {
  height: 32px;
  padding: 0 14px;
  border-radius: 99px;
  background: var(--v3-card);
  border: 1px solid var(--v3-line);
  font-size: 12.5px;
  font-weight: 600;
  color: var(--v3-fg2);
  cursor: pointer;
  transition: border-color 0.14s ease, color 0.14s ease, background 0.14s ease;
}
.idea-pill:hover {
  color: var(--v3-pd);
  background: #f5f3ff;
  border-color: rgba(124, 58, 237, 0.35);
}

/* ================= 五列错落全幅舞台 ================= */
.stage-wrap {
  position: relative;
  z-index: 1;
  width: min(1200px, calc(100% - 48px));
  margin: 30px auto 0;
}
.hero-stage {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 14px;
  align-items: start;
}
.stage-card {
  position: relative;
  margin: 0;
  border-radius: 14px;
  overflow: hidden;
  background: linear-gradient(135deg, #ede9fe, #f5f3ff);
  box-shadow: 0 16px 36px -22px rgba(20, 10, 50, 0.35);
  cursor: pointer;
  outline: none;
  transition: transform 0.24s cubic-bezier(0.2, 0.8, 0.2, 1), box-shadow 0.24s ease;
}
.stage-card.offset { height: 228px; margin-top: 26px; }
.stage-card.tall { height: 260px; margin-top: 0; }
.stage-card:hover,
.stage-card:focus-visible {
  transform: translateY(-6px);
  box-shadow: 0 24px 48px -20px rgba(124, 58, 237, 0.42);
}
.stage-card img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  transition: transform 0.4s ease;
}
.stage-card:hover img { transform: scale(1.05); }
.stage-card.ph { animation: shimmer 1.5s ease infinite; }
@keyframes shimmer { 50% { opacity: 0.65; } }
.stage-cap {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 32px 12px 10px;
  background: linear-gradient(transparent, rgba(16, 12, 28, 0.76));
  color: #fff;
}
.stage-title {
  font-size: 12.5px;
  font-weight: 700;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.stage-use {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  font-size: 11px;
  font-weight: 600;
  color: #ddd6fe;
  opacity: 0;
  transform: translateX(-4px);
  transition: opacity 0.16s ease, transform 0.16s ease;
  flex-shrink: 0;
}
.stage-card:hover .stage-use,
.stage-card:focus-visible .stage-use { opacity: 1; transform: translateX(0); }

/* 细线指标带 */
.stage-stats {
  margin-top: 28px;
  padding: 15px 8px;
  border-radius: 16px;
  background: var(--v3-card);
  border: 1px solid var(--v3-line);
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
}
.hstat {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 3px;
  padding: 4px 12px;
  border-right: 1px solid var(--v3-line);
}
.hstat:last-child { border-right: 0; }
.hstat strong { font-size: 22px; font-weight: 800; letter-spacing: -0.02em; color: var(--v3-fg); font-variant-numeric: tabular-nums; }
.hstat span { font-size: 12px; font-weight: 600; color: var(--v3-fg3); }

/* ================= 通用 SECTION ================= */
.section-head {
  width: min(1200px, calc(100% - 48px));
  margin: 0 auto 26px;
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 20px;
}
.eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 0.1em;
  color: var(--v3-p);
}
.eyebrow::before { content: ''; width: 18px; height: 2px; border-radius: 2px; background: var(--v3-p); }
.section-head h2 {
  margin: 10px 0 0;
  font-size: 30px;
  font-weight: 850;
  letter-spacing: -0.03em;
  color: var(--v3-fg);
}
.sec-sub { margin: 8px 0 0; font-size: 14px; color: var(--v3-fg2); }
.more {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 36px;
  padding: 0 14px;
  border-radius: 10px;
  background: var(--v3-card);
  border: 1px solid var(--v3-line);
  color: var(--v3-pd);
  font-size: 13px;
  font-weight: 700;
  text-decoration: none;
  transition: background 0.14s ease, border-color 0.14s ease;
}
.more:hover { background: #f5f3ff; border-color: rgba(124, 58, 237, 0.32); }

/* ================= BENTO 能力矩阵 ================= */
.features { padding: 76px 0 16px; }
.bento {
  width: min(1200px, calc(100% - 48px));
  margin: 0 auto;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 18px;
}
.bcard {
  position: relative;
  padding: 24px;
  border-radius: 18px;
  background: var(--v3-card);
  border: 1px solid var(--v3-line);
  box-shadow: 0 2px 6px rgba(20, 19, 26, 0.02), 0 16px 36px -28px rgba(76, 29, 149, 0.16);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 20px;
  overflow: hidden;
  transition: transform 0.2s ease, box-shadow 0.2s ease, border-color 0.2s ease;
}
.bcard:hover {
  transform: translateY(-2px);
  border-color: rgba(124, 58, 237, 0.22);
  box-shadow: 0 8px 20px rgba(20, 19, 26, 0.04), 0 24px 48px -26px rgba(124, 58, 237, 0.22);
}
.bcard-top { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; }
.bhead { display: flex; align-items: center; gap: 14px; }
.f-icon {
  width: 44px;
  height: 44px;
  border-radius: 12px;
  background: var(--v3-grad);
  color: #fff;
  display: grid;
  place-items: center;
  flex-shrink: 0;
  box-shadow: 0 10px 20px -8px rgba(124, 58, 237, 0.6);
}
.bhead h3 { margin: 0; font-size: 18px; font-weight: 800; letter-spacing: -0.01em; color: var(--v3-fg); }
.bhead p { margin: 4px 0 0; font-size: 13px; color: var(--v3-fg2); line-height: 1.5; }
.bgo {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  color: var(--v3-pd);
  background: var(--v3-tint);
  text-decoration: none;
  flex-shrink: 0;
  transition: background 0.14s ease, color 0.14s ease;
}
.bgo:hover { background: var(--v3-p); color: #fff; }

.widget {
  border-radius: 14px;
  background: var(--v3-bg);
  border: 1px solid var(--v3-line);
  padding: 18px;
  min-height: 132px;
  display: flex;
  align-items: center;
}
.w-ratio { justify-content: space-between; gap: 18px; flex-wrap: wrap; }
.ratio-shapes { display: flex; align-items: flex-end; gap: 10px; }
.rs {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  height: 76px;
  padding: 8px 9px 6px;
  border-radius: 11px;
  background: var(--v3-card);
  border: 1px solid var(--v3-line);
  min-width: 52px;
  font-size: 11px;
  font-weight: 700;
  color: var(--v3-fg2);
  cursor: pointer;
  transition: border-color 0.14s ease, background 0.14s ease, color 0.14s ease;
}
.rs .box { display: block; border: 2px solid #a1a1aa; border-radius: 3px; background: var(--v3-soft); }
.rs .b11 { width: 26px; height: 26px; }
.rs .b169 { width: 34px; height: 20px; }
.rs .b916 { width: 17px; height: 28px; }
.rs .b43 { width: 30px; height: 23px; }
.rs.on { background: var(--v3-tint); border-color: var(--v3-p); color: var(--v3-pd); }
.rs.on .box { border-color: var(--v3-p); background: #ede9fe; }

.qual-pills { display: flex; flex-direction: column; gap: 7px; }
.qual-pills button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 62px;
  height: 30px;
  padding: 0 14px;
  border-radius: 9px;
  background: var(--v3-card);
  border: 1px solid var(--v3-line);
  font-size: 12px;
  font-weight: 700;
  color: var(--v3-fg2);
  cursor: pointer;
  transition: all 0.14s ease;
}
.qual-pills button.on {
  background: var(--v3-grad);
  border-color: transparent;
  color: #fff;
  box-shadow: 0 6px 14px -4px rgba(124, 58, 237, 0.55);
}

.w-time { flex-direction: column; align-items: stretch; justify-content: center; gap: 16px; }
.time-row { display: flex; align-items: center; gap: 14px; }
.t-play {
  width: 32px; height: 32px; border-radius: 999px;
  background: #ede9fe; color: var(--v3-pd);
  display: grid; place-items: center; flex-shrink: 0;
}
.t-track { position: relative; flex: 1; height: 6px; border-radius: 999px; background: #e6e3ef; }
.t-fill { position: absolute; left: 0; top: 0; bottom: 0; width: 50%; border-radius: 999px; background: var(--v3-p); transition: width 0.2s ease; }
.t-head {
  position: absolute; left: 50%; top: 50%; transform: translate(-50%, -50%);
  width: 18px; height: 18px; border-radius: 50%;
  background: #fff; border: 4px solid var(--v3-p);
  box-shadow: 0 2px 8px rgba(124, 58, 237, 0.4);
  transition: left 0.2s ease;
}
.t-val {
  font-size: 12px; font-weight: 800; color: var(--v3-pd);
  background: var(--v3-tint); padding: 3px 9px; border-radius: 7px; font-variant-numeric: tabular-nums;
}
.t-meta { display: flex; align-items: center; justify-content: space-between; gap: 10px; flex-wrap: wrap; }
.t-range { font-size: 11.5px; font-weight: 600; color: var(--v3-fg3); }
.t-chips { display: flex; gap: 6px; }
.t-chips button {
  font-size: 11px; font-weight: 700; color: var(--v3-fg2);
  background: var(--v3-card); border: 1px solid var(--v3-line); border-radius: 7px; padding: 3px 10px;
  cursor: pointer; transition: color 0.14s ease, background 0.14s ease, border-color 0.14s ease;
}
.t-chips button:hover { color: var(--v3-fg); border-color: rgba(124, 58, 237, 0.3); }
.t-chips button.on { color: var(--v3-pd); background: var(--v3-tint); border-color: rgba(124, 58, 237, 0.35); }

.w-flow { justify-content: center; gap: 22px; }
.wf-stack { position: relative; width: 84px; height: 76px; flex-shrink: 0; }
.wf-thumb {
  position: absolute; width: 52px; height: 52px; border-radius: 13px;
  border: 3px solid #fff; box-shadow: 0 6px 16px -6px rgba(20, 19, 26, 0.22);
}
.wf-thumb.t1 { left: 0; top: 16px; background: linear-gradient(135deg, #e9d5ff, #c4b5fd); transform: rotate(-10deg); }
.wf-thumb.t2 { left: 20px; top: 6px; background: linear-gradient(135deg, #ddd6fe, #a78bfa); transform: rotate(4deg); }
.wf-thumb.t3 {
  left: 38px; top: 22px; background: #fff; border: 1.5px dashed #a78bfa;
  color: var(--v3-p); font-size: 18px; font-weight: 700; display: grid; place-items: center;
}
.wf-line { display: flex; align-items: center; width: 52px; }
.wf-line span { position: relative; width: 100%; height: 2px; background: linear-gradient(90deg, #c4b5fd, var(--v3-p)); }
.wf-line span::after {
  content: ''; position: absolute; right: 0; top: 50%; width: 8px; height: 8px;
  border-top: 2px solid var(--v3-p); border-right: 2px solid var(--v3-p); transform: translateY(-50%) rotate(45deg);
}
.wf-card { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 6px; font-size: 11.5px; font-weight: 700; color: var(--v3-pd); }
.wf-main {
  width: 76px; height: 76px; border-radius: 16px;
  background: linear-gradient(135deg, #f5f3ff, #ede9fe);
  border: 1.5px solid rgba(124, 58, 237, 0.35);
}

.bcard--dark {
  background:
    radial-gradient(110% 90% at 100% 0%, rgba(139, 92, 246, 0.25), transparent 65%),
    linear-gradient(145deg, #1b1429 0%, #130e1d 100%);
  border-color: rgba(139, 92, 246, 0.22);
  box-shadow: 0 24px 52px -26px rgba(27, 20, 41, 0.6);
}
.bcard--dark h3 { color: #fff; }
.bcard--dark .bhead p { color: rgba(255, 255, 255, 0.62); }
.f-icon--glass {
  background: rgba(139, 92, 246, 0.22);
  border: 1px solid rgba(167, 139, 250, 0.3);
  color: #e9d5ff;
  box-shadow: none;
}
.bgo--dark { background: rgba(255, 255, 255, 0.08); color: #ddd6fe; }
.bgo--dark:hover { background: #8b5cf6; color: #fff; }
.codebox {
  border-radius: 14px;
  background: #17151f;
  border: 1px solid rgba(167, 139, 250, 0.18);
  overflow: hidden;
  min-height: 132px;
  display: flex;
  flex-direction: column;
  justify-content: center;
}
.codebar {
  display: flex; align-items: center; gap: 10px; padding: 12px 16px;
  border-bottom: 1px solid rgba(167, 139, 250, 0.14);
}
.method {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 10.5px; font-weight: 800; letter-spacing: 0.06em; padding: 2px 8px; border-radius: 6px;
  color: #4ade80; background: rgba(34, 197, 94, 0.14); border: 1px solid rgba(74, 222, 128, 0.24);
}
.endpoint { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12.5px; color: #e4e4e7; }
.codebody { margin: 0; padding: 14px 16px 4px; font-size: 12.5px; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; line-height: 1.7; }
.codebody .p { color: #71717a; }
.codebody .k { color: #c4b5fd; }
.codebody .s { color: #f5d0fe; }

/* ================= 02 · 灵感画廊 ================= */
.gallery { padding: 76px 0 16px; }
.work-grid {
  width: min(1200px, calc(100% - 48px));
  margin: 0 auto;
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  grid-auto-rows: 204px;
  grid-auto-flow: dense;
  gap: 16px;
}
.work-card {
  margin: 0;
  border-radius: 16px;
  overflow: hidden;
  background: var(--v3-card);
  border: 1px solid var(--v3-line);
  padding: 6px;
  cursor: pointer;
  outline: none;
  display: flex;
  flex-direction: column;
  transition: transform 0.22s cubic-bezier(0.2, 0.8, 0.2, 1), box-shadow 0.22s ease, border-color 0.22s ease;
}
.work-card--hero { grid-column: span 2; grid-row: span 2; }
.work-card:hover, .work-card:focus-visible {
  transform: translateY(-4px);
  border-color: rgba(124, 58, 237, 0.28);
  box-shadow: 0 22px 44px -22px rgba(124, 58, 237, 0.3);
}
.work-img {
  position: relative;
  flex: 1;
  width: 100%;
  height: 100%;
  min-height: 0;
  border-radius: 11px;
  overflow: hidden;
  background: var(--v3-soft);
}
.work-img img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; display: block; transition: transform 0.4s ease; }
.work-card:hover .work-img img { transform: scale(1.04); }
.work-idx {
  position: absolute; top: 10px; left: 10px; padding: 3px 8px; border-radius: 7px;
  background: rgba(20, 16, 32, 0.56); backdrop-filter: blur(6px);
  color: #fff; font-size: 10.5px; font-weight: 700; font-variant-numeric: tabular-nums;
}
.work-overlay {
  position: absolute; left: 0; right: 0; bottom: 0;
  display: flex; align-items: center; justify-content: space-between; gap: 8px;
  padding: 28px 12px 10px;
  background: linear-gradient(transparent, rgba(16, 12, 28, 0.72));
  color: #fff;
}
.work-name { font-size: 12.5px; font-weight: 700; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.work-use {
  display: inline-flex; align-items: center; gap: 4px;
  font-size: 11px; font-weight: 600; color: #ddd6fe; flex-shrink: 0;
  opacity: 0; transform: translateX(-4px); transition: opacity 0.16s ease, transform 0.16s ease;
}
.work-card:hover .work-use, .work-card:focus-visible .work-use { opacity: 1; transform: translateX(0); }

.work-cta {
  grid-column: span 2;
  display: flex; align-items: center; gap: 16px; padding: 20px 24px;
  border-radius: 16px; text-decoration: none;
  background: linear-gradient(135deg, #f5f3ff 0%, #ede9fe 100%);
  border: 1.5px dashed rgba(124, 58, 237, 0.35);
  transition: border-color 0.16s ease, border-style 0.16s ease;
}
.work-cta--span4 { grid-column: span 4; }
.work-cta--span3 { grid-column: span 3; }
.work-cta--span2 { grid-column: span 2; }
.work-cta--span1 { grid-column: span 1; flex-direction: column; align-items: flex-start; justify-content: space-between; padding: 18px; }
.work-cta--span1 .work-cta-arrow { align-self: flex-end; }
.work-cta:hover { border-color: var(--v3-p); border-style: solid; }
.work-cta-ic {
  width: 46px; height: 46px; border-radius: 13px;
  background: var(--v3-grad); color: #fff; display: grid; place-items: center; flex-shrink: 0;
  box-shadow: 0 10px 20px -8px rgba(124, 58, 237, 0.55);
}
.work-cta-txt { display: flex; flex-direction: column; gap: 3px; flex: 1; min-width: 0; }
.work-cta-txt strong { font-size: 15.5px; font-weight: 800; color: #4c1d95; }
.work-cta-txt small { font-size: 12px; color: #6d5a9e; }
.work-cta-arrow {
  width: 36px; height: 36px; border-radius: 999px; background: #fff; color: var(--v3-pd);
  display: grid; place-items: center; box-shadow: 0 4px 12px rgba(124, 58, 237, 0.14); flex-shrink: 0;
}
.gallery-empty { text-align: center; color: var(--v3-fg3); font-size: 14px; padding: 40px 0; }

/* ================= CTA ================= */
.cta {
  position: relative;
  overflow: hidden;
  width: min(1200px, calc(100% - 48px));
  margin: 76px auto 72px;
  padding: 68px 32px;
  border-radius: 26px;
  text-align: center;
  background: var(--v3-grad);
  box-shadow: 0 28px 64px -24px rgba(124, 58, 237, 0.6), inset 0 1px 0 rgba(255, 255, 255, 0.3);
}
.cta-bg {
  position: absolute; inset: 0; pointer-events: none;
  background-image:
    linear-gradient(to right, rgba(255, 255, 255, 0.08) 1px, transparent 1px),
    linear-gradient(to bottom, rgba(255, 255, 255, 0.08) 1px, transparent 1px);
  background-size: 40px 40px;
  mask-image: radial-gradient(60% 80% at 50% 50%, #000, transparent 85%);
}
.cta h2 { position: relative; margin: 0; font-size: clamp(26px, 3.2vw, 38px); font-weight: 850; letter-spacing: -0.03em; color: #fff; }
.cta p { position: relative; margin: 12px 0 26px; font-size: 15px; color: rgba(255, 255, 255, 0.85); }
.cta-btn {
  position: relative; display: inline-flex; align-items: center; gap: 8px; height: 48px; padding: 0 28px;
  border-radius: 12px; background: #fff; color: var(--v3-pd); font-size: 14.5px; font-weight: 800;
  text-decoration: none; box-shadow: 0 14px 28px -12px rgba(20, 8, 40, 0.5);
  transition: transform 0.15s ease, box-shadow 0.15s ease;
}
.cta-btn:hover { transform: translateY(-2px); box-shadow: 0 18px 36px -12px rgba(20, 8, 40, 0.6); }

/* ================= FOOTER ================= */
.foot { background: var(--v3-card); border-top: 1px solid var(--v3-line); }
.foot-inner { max-width: 1200px; margin: 0 auto; padding: 52px 24px 28px; }
.f-grid { display: grid; grid-template-columns: 2.2fr 1fr 1fr 1fr; gap: 36px; }
.f-logo { display: flex; align-items: center; gap: 10px; }
.f-logo-img { width: 30px; height: 30px; border-radius: 8px; }
.f-word { font-size: 19px; font-weight: 800; color: var(--v3-fg); }
.f-desc { margin: 14px 0 0; max-width: 340px; font-size: 13px; line-height: 1.7; color: var(--v3-fg2); }
.f-social { margin-top: 16px; display: flex; gap: 8px; }
.fs-item {
  width: 34px; height: 34px; border-radius: 10px; display: grid; place-items: center;
  background: var(--v3-bg); border: 1px solid var(--v3-line); color: var(--v3-fg2); cursor: pointer;
  transition: color 0.14s ease, border-color 0.14s ease, background 0.14s ease;
}
.fs-item:hover { color: var(--v3-pd); border-color: rgba(124, 58, 237, 0.3); background: #f5f3ff; }
.f-col { display: flex; flex-direction: column; gap: 10px; }
.f-col-h { font-size: 13px; font-weight: 800; color: var(--v3-fg); margin-bottom: 4px; }
.f-link { font-size: 13px; color: var(--v3-fg2); text-decoration: none; transition: color 0.14s ease; width: fit-content; }
.f-link:hover { color: var(--v3-p); }
.f-bottom {
  margin-top: 40px; padding-top: 20px; border-top: 1px solid var(--v3-line);
  display: flex; align-items: center; justify-content: space-between; font-size: 12px; color: var(--v3-fg3);
}

.pop-enter-active, .pop-leave-active { transition: opacity 0.15s ease, transform 0.15s ease; }
.pop-enter-from, .pop-leave-to { opacity: 0; transform: translateY(-4px); }

/* 滚动入场 */
.reveal { opacity: 0; translate: 0 20px; transition: opacity 0.5s ease, translate 0.5s cubic-bezier(0.2, 0.8, 0.2, 1); }
.reveal.in { opacity: 1; translate: 0 0; }
@media (prefers-reduced-motion: reduce) { .reveal { opacity: 1; translate: none; transition: none; } }

@media (max-width: 960px) {
  .hero { padding-top: 48px; }
  .stage-wrap { width: calc(100% - 32px); }
  .hero-stage { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
  .stage-card.offset, .stage-card.tall { height: 220px; margin-top: 0; }
  .stage-card:nth-child(5) { display: none; }
  .stage-stats { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px 0; }
  .hstat:nth-child(3) { border-right: 0; }
  .bento { grid-template-columns: 1fr; }
  .work-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); grid-auto-rows: auto; }
  .work-img { height: auto; flex: none; aspect-ratio: 3 / 2; }
  .work-card--hero { grid-column: span 2; grid-row: auto; }
  .work-card--hero .work-img { aspect-ratio: 16 / 9; flex: none; min-height: 0; }
  .work-cta,
  .work-cta--span1, .work-cta--span2, .work-cta--span3, .work-cta--span4 {
    grid-column: span 2;
    flex-direction: row;
    align-items: center;
  }
  .work-cta--span1 .work-cta-arrow { align-self: auto; }
  .f-grid { grid-template-columns: 1fr 1fr; }
  .f-brand { grid-column: 1 / -1; }
}

@media (max-width: 600px) {
  .hero { padding: 28px 16px 24px; }
  .hero-title { font-size: 34px; }
  .hero-sub { font-size: 14px; }
  .prompt-box { padding: 12px; border-radius: 16px; }
  .prompt-input { min-height: 48px; font-size: 14px; }
  .bar-select { min-width: 118px; flex: 1; }
  .param-popover { left: auto; right: 0; }
  .stage-wrap { width: calc(100% - 32px); margin-top: 26px; }
  .stage-card.offset, .stage-card.tall { height: 196px; }
  .stage-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .hstat { border-right: 0; }
  .hstat:last-child { grid-column: span 2; }
  .section-head { flex-direction: column; align-items: flex-start; margin-bottom: 20px; width: calc(100% - 32px); }
  .section-head h2 { font-size: 25px; }
  .bento, .work-grid, .cta { width: calc(100% - 32px); }
  .features, .gallery { padding-top: 56px; }
  .bcard { padding: 18px; }
  .widget { padding: 14px; min-height: 114px; }
  .w-ratio { gap: 12px; }
  .ratio-shapes { gap: 6px; }
  .rs { min-width: 44px; padding: 6px 5px 5px; font-size: 10px; }
  .qual-pills { flex-direction: row; flex-wrap: wrap; }
  .qual-pills button { min-width: 48px; height: 28px; }
  .wf-line { width: 24px; }
  .work-grid { grid-template-columns: 1fr; }
  .work-img, .work-card--hero .work-img { aspect-ratio: 4 / 3; }
  .work-card--hero,
  .work-cta, .work-cta--span1, .work-cta--span2, .work-cta--span3, .work-cta--span4 { grid-column: auto; }
  .work-use { opacity: 1; transform: none; }
  .cta { margin-top: 56px; margin-bottom: 48px; padding: 48px 20px; border-radius: 20px; }
  .f-grid { grid-template-columns: 1fr 1fr; gap: 26px; }
  .f-bottom { flex-direction: column; align-items: flex-start; gap: 8px; }
}
</style>
