<template>
  <div class="home">

    <!-- Hero：v5 H3 杂志双栏排版（左 540px 宣言 + PromptBox + 3 条灵感；右 1 大 + 3 小错落画廊） -->
    <section class="h3-hero">
      <div class="h3-left">
        <div class="h3-status">
          <i class="status-dot"></i>
          <span>{{ modelsLoaded ? `${onlineModels.length} 个模型在线` : '多模型在线' }} · {{ hasVideo ? '图像与视频一站创作' : '图像创作' }}</span>
        </div>

        <h1 class="h3-slogan">想到，<br>就看到。</h1>
        <p class="h3-sub">{{ site.subtitle || '写一句话，或放一张图。' }}</p>

        <!-- PromptBox -->
        <div class="pbox" :class="{ focused: boxFocused }">
          <textarea
            ref="inputRef"
            v-model="prompt"
            rows="3"
            class="pbox-input"
            placeholder="描述你想要的画面…"
            @focus="boxFocused = true"
            @blur="boxFocused = false"
            @keydown="onPromptKeydown"
          ></textarea>

          <div class="pbox-bar">
            <div class="v5-seg" role="tablist" aria-label="创作模式">
              <button
                type="button"
                role="tab"
                :aria-selected="heroMode === 'image'"
                class="v5-seg-btn"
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
                class="v5-seg-btn"
                :class="{ on: heroMode === 'video' }"
                @click="setHeroMode('video')"
              >
                <Icon name="video" :size="13" />
                <span>生视频</span>
              </button>
            </div>

            <div v-if="modeModels.length" class="bar-select">
              <SelectMenu
                v-model="selectedModelId"
                :options="modelOptions"
                placeholder="选择模型"
                mono
                compact
              />
            </div>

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

        <!-- 3 条极简分隔线灵感列表 -->
        <div class="h3-tips">
          <button
            v-for="tip in heroPromptRows"
            :key="tip"
            type="button"
            class="h3-tip-row"
            @click="prompt = tip; go()"
          >
            <span class="ell">{{ tip }}</span>
            <Icon name="arrow" :size="13" class="h3-tip-ic" />
          </button>
        </div>
      </div>

      <!-- 右侧：1 大主画 + 3 小叠放杂志网格 -->
      <div v-if="heroSlots.length" class="h3-right">
        <figure
          class="h3-main-pic"
          :class="{ ph: heroSlots[0]?.ph }"
          role="button"
          tabindex="0"
          @click="heroSlots[0] && !heroSlots[0].ph && goStudio(heroSlots[0].prompt)"
          @keydown.enter="heroSlots[0] && !heroSlots[0].ph && goStudio(heroSlots[0].prompt)"
        >
          <img v-if="heroSlots[0] && !heroSlots[0].ph" :src="imgSrc(heroSlots[0].image)" :alt="heroSlots[0].title" />
          <figcaption v-if="heroSlots[0] && !heroSlots[0].ph" class="h3-cap h3-cap--lg">
            <strong>{{ heroSlots[0].title || '精选作品' }}<span v-if="heroSlots[0].prompt"> · {{ heroSlots[0].prompt }}</span></strong>
            <span class="h3-cap-go">创作 <Icon name="arrow" :size="12" /></span>
          </figcaption>
        </figure>

        <div class="h3-side-pics">
          <figure
            v-for="a in heroSlots.slice(1, 4)"
            :key="a.id"
            class="h3-side-pic"
            :class="{ ph: a.ph }"
            role="button"
            tabindex="0"
            :title="a.prompt ? `用「${a.title}」的提示词去创作` : a.title"
            @click="!a.ph && goStudio(a.prompt)"
            @keydown.enter="!a.ph && goStudio(a.prompt)"
          >
            <img v-if="!a.ph" :src="imgSrc(a.image)" :alt="a.title" />
            <figcaption v-if="!a.ph" class="h3-cap">
              <span class="ell">{{ a.title || '灵感作品' }}</span>
              <Icon name="arrow" :size="11" class="h3-cap-arrow" />
            </figcaption>
          </figure>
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
            <router-link :to="{ path: '/user', query: { ratio: previewRatio, resolution: previewQuality } }" class="bgo" aria-label="去画图像">
              <Icon name="arrow" :size="15" />
            </router-link>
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

        <!-- 开放 API：极黑代码卡 -->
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
              <span class="endpoint">/v1/generate</span>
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
          <span class="work-cta-ic"><Icon name="spark" :size="20" /></span>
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
          <span class="f-slogan">想到，就看到。</span>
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

const previewRatio = ref('1:1')
const previewQuality = ref('2K')
const previewSecs = ref(10)
watch(imageQualities, (qs) => {
  if (qs.length && !qs.includes(previewQuality.value)) {
    previewQuality.value = qs[1] || qs[0]
  }
}, { immediate: true })

const carouselItems = ref([])
const carouselLoading = ref(true)
const PH_SLOTS = Array.from({ length: 4 }, (_, i) => ({ id: 'ph-' + (i + 1), ph: true }))
const heroSlots = computed(() => (carouselLoading.value && !carouselItems.value.length) ? PH_SLOTS : carouselItems.value.slice(0, 4))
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

const DEFAULT_TIPS = [
  '元宵灯会的古镇长街，雨后石板路映着红灯笼',
  '工笔松鹤图，绢本设色，留白',
  '穿宇航服的小猫趴在舷窗边看地球',
]
const heroPromptRows = computed(() => {
  const fromHero = carouselItems.value.map(i => (i.prompt || '').trim()).filter(Boolean)
  const list = []
  for (const t of [...fromHero, ...DEFAULT_TIPS]) {
    if (!list.includes(t)) list.push(t)
    if (list.length >= 3) break
  }
  return list
})

const FALLBACK_HERO = [
  { id: 'fb-h1', title: '松鹤图', prompt: '工笔松鹤图，绢本设色，留白', image: '/showcase/hero-1.svg' },
  { id: 'fb-h2', title: '宇航小猫', prompt: '穿宇航服的小猫趴在舷窗边看地球', image: '/showcase/hero-2.svg' },
  { id: 'fb-h3', title: '熔金落日', prompt: '熔金色落日余晖，湖面微光', image: '/showcase/hero-3.svg' },
  { id: 'fb-h4', title: '翡翠竹林', prompt: '雨中翠竹小径，水墨意境', image: '/showcase/hero-4.svg' },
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
      if (filled.length >= 4) break
      if (!filled.some(x => x.image === fb.image)) filled.push(fb)
    }
    carouselItems.value = filled.slice(0, 4)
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
  --v5-bg: #f6f6f6;
  --v5-card: #ffffff;
  --v5-soft: #f1f1f2;
  --v5-line: #e7e7e9;
  --v5-fg: #111113;
  --v5-fg2: #4f4f55;
  --v5-fg3: #8d8d94;
  --v5-p: #111113;
  --v5-tint: rgba(0, 0, 0, 0.065);
  --v5-ok: #15803d;
  --v5-okb: rgba(34, 197, 94, 0.12);
  background: var(--v5-bg);
  color: var(--v5-fg);
  overflow-x: hidden;
}

/* ================= H3 杂志排版首屏 ================= */
.h3-hero {
  display: flex;
  align-items: stretch;
  min-height: 100vh;
  max-height: 980px;
}

.h3-left {
  width: 540px;
  flex: none;
  padding: 28px 46px;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.h3-status {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  width: fit-content;
  height: 26px;
  padding: 0 11px;
  border-radius: 999px;
  background: var(--v5-okb);
  color: var(--v5-ok);
  font-size: 11.5px;
  font-weight: 700;
  margin-bottom: 18px;
}
.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #16a34a;
  box-shadow: 0 0 0 3px rgba(34, 197, 94, 0.22);
}

.h3-slogan {
  margin: 0;
  font-size: clamp(50px, 5vw, 74px);
  font-weight: 900;
  line-height: 1.12;
  letter-spacing: -0.035em;
  color: var(--v5-fg);
}

.h3-sub {
  margin: 16px 0 28px;
  font-size: 15.5px;
  color: var(--v5-fg2);
  line-height: 1.6;
}

/* PromptBox */
.pbox {
  background: var(--v5-card);
  border: 1px solid var(--v5-line);
  border-radius: 18px;
  padding: 14px 14px 12px;
  box-shadow: 0 20px 44px -28px rgba(0, 0, 0, 0.22), 0 2px 6px rgba(17, 17, 19, 0.03);
  transition: border-color 0.16s ease, box-shadow 0.16s ease;
}
.pbox.focused {
  border-color: var(--v5-p);
  box-shadow: 0 0 0 3.5px rgba(17, 17, 19, 0.09), 0 24px 52px -26px rgba(0, 0, 0, 0.28);
}
.pbox-input {
  width: 100%;
  min-height: 66px;
  padding: 4px 6px;
  border: 0;
  outline: none;
  resize: none;
  background: transparent;
  font-family: inherit;
  font-size: 15px;
  line-height: 1.55;
  color: var(--v5-fg);
}
.pbox-input::placeholder { color: var(--v5-fg3); }

.pbox-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
  padding-top: 10px;
  border-top: 1px solid var(--v5-line);
  flex-wrap: wrap;
}
.v5-seg {
  display: inline-flex;
  padding: 3px;
  border-radius: 11px;
  background: var(--v5-soft);
  gap: 2px;
  flex-shrink: 0;
}
.v5-seg-btn {
  height: 30px;
  padding: 0 11px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--v5-fg3);
  cursor: pointer;
  white-space: nowrap;
  transition: background 0.15s ease, color 0.15s ease, box-shadow 0.15s ease;
}
.v5-seg-btn:hover { color: var(--v5-fg2); }
.v5-seg-btn.on {
  background: var(--v5-card);
  color: var(--v5-fg);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.1);
}

.bar-select {
  min-width: 128px;
  max-width: 184px;
}
.bar-select :deep(.field) {
  height: 36px !important;
  border-radius: 10px !important;
  border-color: var(--v5-line) !important;
  font-size: 12.5px !important;
  font-weight: 600;
  color: var(--v5-fg);
}

.param-trigger {
  height: 36px;
  padding: 0 11px;
  border-radius: 10px;
  border: 1px solid var(--v5-line);
  background: var(--v5-card);
  color: var(--v5-fg);
  font-size: 12.5px;
  font-weight: 600;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  white-space: nowrap;
  cursor: pointer;
  transition: border-color 0.15s ease;
}
.param-trigger:hover { border-color: rgba(17, 17, 19, 0.35); }
.param-chev { color: var(--v5-fg3); transition: transform 0.18s ease; }
.param-chev.open { transform: rotate(180deg); color: var(--v5-p); }

.param-popover {
  position: absolute;
  left: 0;
  top: calc(100% + 8px);
  z-index: 30;
  width: 252px;
  padding: 12px;
  border-radius: 16px;
  background: var(--v5-card);
  border: 1px solid var(--v5-line);
  box-shadow: 0 20px 44px -16px rgba(0, 0, 0, 0.22);
}
.pp-group + .pp-group { margin-top: 10px; padding-top: 10px; border-top: 1px solid var(--v5-line); }
.pp-label { font-size: 11px; font-weight: 700; color: var(--v5-fg3); margin-bottom: 6px; }
.pp-opts { display: flex; flex-wrap: wrap; gap: 6px; }
.pp-opt {
  min-width: 44px;
  height: 28px;
  padding: 0 10px;
  border: 0;
  border-radius: 8px;
  background: var(--v5-soft);
  color: var(--v5-fg2);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.14s ease, color 0.14s ease;
}
.pp-opt:hover { color: var(--v5-fg); }
.pp-opt.on {
  background: var(--v5-tint);
  color: var(--v5-fg);
  box-shadow: inset 0 0 0 1.5px var(--v5-p);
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
  background: var(--v5-p);
  color: #fff;
  font-size: 13px;
  font-weight: 700;
  white-space: nowrap;
  cursor: pointer;
  box-shadow: 0 8px 16px -10px rgba(0, 0, 0, 0.35);
  transition: transform 0.14s ease, background 0.14s ease;
}
.gen-btn:hover { background: #27272a; transform: translateY(-1px); }
.gen-btn:active { transform: translateY(0) scale(0.98); }
.gen-arrow { transform: rotate(-90deg); }

/* 3 条灵感提示词列表 */
.h3-tips {
  margin-top: 26px;
  display: flex;
  flex-direction: column;
}
.h3-tip-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  height: 44px;
  border: 0;
  border-top: 1px solid var(--v5-line);
  background: transparent;
  padding: 0 4px;
  font-size: 13px;
  font-weight: 500;
  color: var(--v5-fg2);
  text-align: left;
  cursor: pointer;
  transition: color 0.14s ease, padding-left 0.14s ease;
}
.h3-tip-row:hover {
  color: var(--v5-fg);
  padding-left: 8px;
}
.h3-tip-ic {
  flex-shrink: 0;
  color: var(--v5-fg3);
  transition: transform 0.14s ease, color 0.14s ease;
}
.h3-tip-row:hover .h3-tip-ic {
  color: var(--v5-fg);
  transform: translateX(3px);
}
.ell { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }

/* 右侧 1 大 + 3 小画廊网格 */
.h3-right {
  flex: 1;
  min-width: 0;
  display: flex;
  gap: 12px;
  padding: 14px 14px 14px 0;
  align-items: stretch;
}
.h3-main-pic {
  flex: 1.7;
  min-width: 0;
  margin: 0;
  border-radius: 18px;
  overflow: hidden;
  position: relative;
  background: var(--v5-soft);
  cursor: pointer;
}
.h3-side-pics {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.h3-side-pic {
  flex: 1;
  min-height: 0;
  margin: 0;
  border-radius: 18px;
  overflow: hidden;
  position: relative;
  background: var(--v5-soft);
  cursor: pointer;
}
.h3-main-pic img,
.h3-side-pic img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  transition: transform 0.45s cubic-bezier(0.2, 0.8, 0.2, 1);
}
.h3-main-pic:hover img,
.h3-side-pic:hover img {
  transform: scale(1.03);
}
.h3-main-pic.ph,
.h3-side-pic.ph {
  animation: shimmer 1.5s ease infinite;
}
@keyframes shimmer { 50% { opacity: 0.65; } }

.h3-cap {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 36px 14px 12px;
  background: linear-gradient(transparent, rgba(0, 0, 0, 0.72));
  color: #fff;
  font-size: 12.5px;
  font-weight: 600;
}
.h3-cap--lg {
  padding: 56px 22px 18px;
  font-size: 14px;
}
.h3-cap--lg strong {
  font-weight: 700;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.h3-cap--lg strong span { font-weight: 500; opacity: 0.85; }
.h3-cap-go {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  font-weight: 700;
  flex-shrink: 0;
  opacity: 0;
  transform: translateX(-4px);
  transition: opacity 0.16s ease, transform 0.16s ease;
}
.h3-main-pic:hover .h3-cap-go { opacity: 1; transform: translateX(0); }
.h3-cap-arrow {
  opacity: 0;
  transform: translateX(-3px);
  transition: opacity 0.16s ease, transform 0.16s ease;
  flex-shrink: 0;
}
.h3-side-pic:hover .h3-cap-arrow { opacity: 1; transform: translateX(0); }

/* ================= 通用 SECTION ================= */
.section-head {
  width: min(1240px, calc(100% - 48px));
  margin: 0 auto 24px;
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 20px;
}
.eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 11.5px;
  font-weight: 800;
  letter-spacing: 0.1em;
  color: var(--v5-fg3);
}
.eyebrow::before { content: ''; width: 18px; height: 2px; border-radius: 2px; background: var(--v5-fg); }
.section-head h2 {
  margin: 8px 0 0;
  font-size: 28px;
  font-weight: 850;
  letter-spacing: -0.03em;
  color: var(--v5-fg);
}
.sec-sub { margin: 6px 0 0; font-size: 14px; color: var(--v5-fg2); }
.more {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 36px;
  padding: 0 14px;
  border-radius: 10px;
  background: var(--v5-card);
  border: 1px solid var(--v5-line);
  color: var(--v5-fg);
  font-size: 13px;
  font-weight: 700;
  text-decoration: none;
  transition: background 0.14s ease, border-color 0.14s ease;
}
.more:hover { background: var(--v5-soft); border-color: rgba(17, 17, 19, 0.25); }

/* ================= BENTO 能力矩阵 ================= */
.features { padding: 72px 0 16px; }
.bento {
  width: min(1240px, calc(100% - 48px));
  margin: 0 auto;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}
.bcard {
  position: relative;
  padding: 24px;
  border-radius: 18px;
  background: var(--v5-card);
  border: 1px solid var(--v5-line);
  box-shadow: 0 2px 6px rgba(17, 17, 19, 0.02), 0 12px 28px -24px rgba(17, 17, 19, 0.12);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 20px;
  overflow: hidden;
  transition: transform 0.2s ease, box-shadow 0.2s ease, border-color 0.2s ease;
}
.bcard:hover {
  transform: translateY(-2px);
  border-color: rgba(17, 17, 19, 0.22);
  box-shadow: 0 14px 36px -24px rgba(17, 17, 19, 0.2);
}
.bcard-top { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; }
.bhead { display: flex; align-items: center; gap: 14px; }
.f-icon {
  width: 44px;
  height: 44px;
  border-radius: 12px;
  background: var(--v5-p);
  color: #fff;
  display: grid;
  place-items: center;
  flex-shrink: 0;
}
.bhead h3 { margin: 0; font-size: 18px; font-weight: 800; letter-spacing: -0.01em; color: var(--v5-fg); }
.bhead p { margin: 4px 0 0; font-size: 13px; color: var(--v5-fg2); line-height: 1.5; }
.bgo {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  color: var(--v5-fg);
  background: var(--v5-soft);
  text-decoration: none;
  flex-shrink: 0;
  transition: background 0.14s ease, color 0.14s ease;
}
.bgo:hover { background: var(--v5-p); color: #fff; }

.widget {
  border-radius: 14px;
  background: var(--v5-bg);
  border: 1px solid var(--v5-line);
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
  background: var(--v5-card);
  border: 1px solid var(--v5-line);
  min-width: 52px;
  font-size: 11px;
  font-weight: 700;
  color: var(--v5-fg2);
  cursor: pointer;
  transition: border-color 0.14s ease, background 0.14s ease, color 0.14s ease;
}
.rs .box { display: block; border: 2px solid #a1a1aa; border-radius: 3px; background: var(--v5-soft); }
.rs .b11 { width: 26px; height: 26px; }
.rs .b169 { width: 34px; height: 20px; }
.rs .b916 { width: 17px; height: 28px; }
.rs .b43 { width: 30px; height: 23px; }
.rs.on { background: var(--v5-tint); border-color: var(--v5-p); color: var(--v5-fg); }
.rs.on .box { border-color: var(--v5-p); background: #e4e4e7; }

.qual-pills { display: flex; flex-direction: column; gap: 7px; }
.qual-pills button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 62px;
  height: 30px;
  padding: 0 14px;
  border-radius: 9px;
  background: var(--v5-card);
  border: 1px solid var(--v5-line);
  font-size: 12px;
  font-weight: 700;
  color: var(--v5-fg2);
  cursor: pointer;
  transition: all 0.14s ease;
}
.qual-pills button.on {
  background: var(--v5-p);
  border-color: var(--v5-p);
  color: #fff;
}

.w-time { flex-direction: column; align-items: stretch; justify-content: center; gap: 16px; }
.time-row { display: flex; align-items: center; gap: 14px; }
.t-play {
  width: 32px; height: 32px; border-radius: 999px;
  background: #e4e4e7; color: var(--v5-fg);
  display: grid; place-items: center; flex-shrink: 0;
}
.t-track { position: relative; flex: 1; height: 6px; border-radius: 999px; background: #e4e4e7; }
.t-fill { position: absolute; left: 0; top: 0; bottom: 0; width: 50%; border-radius: 999px; background: var(--v5-p); transition: width 0.2s ease; }
.t-head {
  position: absolute; left: 50%; top: 50%; transform: translate(-50%, -50%);
  width: 18px; height: 18px; border-radius: 50%;
  background: #fff; border: 4px solid var(--v5-p);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.25);
  transition: left 0.2s ease;
}
.t-val {
  font-size: 12px; font-weight: 800; color: var(--v5-fg);
  background: var(--v5-tint); padding: 3px 9px; border-radius: 7px; font-variant-numeric: tabular-nums;
}
.t-meta { display: flex; align-items: center; justify-content: space-between; gap: 10px; flex-wrap: wrap; }
.t-range { font-size: 11.5px; font-weight: 600; color: var(--v5-fg3); }
.t-chips { display: flex; gap: 6px; }
.t-chips button {
  font-size: 11px; font-weight: 700; color: var(--v5-fg2);
  background: var(--v5-card); border: 1px solid var(--v5-line); border-radius: 7px; padding: 3px 10px;
  cursor: pointer; transition: color 0.14s ease, background 0.14s ease, border-color 0.14s ease;
}
.t-chips button:hover { color: var(--v5-fg); border-color: rgba(17, 17, 19, 0.3); }
.t-chips button.on { color: #fff; background: var(--v5-p); border-color: var(--v5-p); }

.w-flow { justify-content: center; gap: 22px; }
.wf-stack { position: relative; width: 84px; height: 76px; flex-shrink: 0; }
.wf-thumb {
  position: absolute; width: 52px; height: 52px; border-radius: 13px;
  border: 3px solid #fff; box-shadow: 0 6px 16px -6px rgba(17, 17, 19, 0.22);
}
.wf-thumb.t1 { left: 0; top: 16px; background: linear-gradient(135deg, #e4e4e7, #d4d4d8); transform: rotate(-10deg); }
.wf-thumb.t2 { left: 20px; top: 6px; background: linear-gradient(135deg, #d4d4d8, #a1a1aa); transform: rotate(4deg); }
.wf-thumb.t3 {
  left: 38px; top: 22px; background: #fff; border: 1.5px dashed #71717a;
  color: var(--v5-p); font-size: 18px; font-weight: 700; display: grid; place-items: center;
}
.wf-line { display: flex; align-items: center; width: 52px; }
.wf-line span { position: relative; width: 100%; height: 2px; background: linear-gradient(90deg, #a1a1aa, var(--v5-p)); }
.wf-line span::after {
  content: ''; position: absolute; right: 0; top: 50%; width: 8px; height: 8px;
  border-top: 2px solid var(--v5-p); border-right: 2px solid var(--v5-p); transform: translateY(-50%) rotate(45deg);
}
.wf-card { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 6px; font-size: 11.5px; font-weight: 700; color: var(--v5-fg); }
.wf-main {
  width: 76px; height: 76px; border-radius: 16px;
  background: #ffffff;
  border: 1.5px solid var(--v5-p);
}

.bcard--dark {
  background: #111113;
  border-color: #27272a;
  box-shadow: 0 24px 52px -26px rgba(0, 0, 0, 0.45);
}
.bcard--dark h3 { color: #fff; }
.bcard--dark .bhead p { color: rgba(255, 255, 255, 0.62); }
.f-icon--glass {
  background: rgba(255, 255, 255, 0.12);
  border: 1px solid rgba(255, 255, 255, 0.2);
  color: #fff;
}
.bgo--dark { background: rgba(255, 255, 255, 0.1); color: #e4e4e7; }
.bgo--dark:hover { background: #fff; color: #111113; }
.codebox {
  border-radius: 14px;
  background: #18181b;
  border: 1px solid rgba(255, 255, 255, 0.12);
  overflow: hidden;
  min-height: 132px;
  display: flex;
  flex-direction: column;
  justify-content: center;
}
.codebar {
  display: flex; align-items: center; gap: 10px; padding: 12px 16px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
}
.method {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 10.5px; font-weight: 800; letter-spacing: 0.06em; padding: 2px 8px; border-radius: 6px;
  color: #4ade80; background: rgba(34, 197, 94, 0.14); border: 1px solid rgba(74, 222, 128, 0.24);
}
.endpoint { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12.5px; color: #e4e4e7; }
.codebody { margin: 0; padding: 14px 16px 4px; font-size: 12.5px; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; line-height: 1.7; }
.codebody .p { color: #71717a; }
.codebody .k { color: #e4e4e7; }
.codebody .s { color: #a1a1aa; }

/* ================= 02 · 灵感画廊 ================= */
.gallery { padding: 72px 0 16px; }
.work-grid {
  width: min(1240px, calc(100% - 48px));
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
  background: var(--v5-card);
  border: 1px solid var(--v5-line);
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
  border-color: rgba(17, 17, 19, 0.28);
  box-shadow: 0 22px 44px -22px rgba(0, 0, 0, 0.25);
}
.work-img {
  position: relative;
  flex: 1;
  width: 100%;
  height: 100%;
  min-height: 0;
  border-radius: 11px;
  overflow: hidden;
  background: var(--v5-soft);
}
.work-img img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; display: block; transition: transform 0.4s ease; }
.work-card:hover .work-img img { transform: scale(1.04); }
.work-idx {
  position: absolute; top: 10px; left: 10px; padding: 3px 8px; border-radius: 7px;
  background: rgba(17, 17, 19, 0.65); backdrop-filter: blur(6px);
  color: #fff; font-size: 10.5px; font-weight: 700; font-variant-numeric: tabular-nums;
}
.work-overlay {
  position: absolute; left: 0; right: 0; bottom: 0;
  display: flex; align-items: center; justify-content: space-between; gap: 8px;
  padding: 28px 12px 10px;
  background: linear-gradient(transparent, rgba(0, 0, 0, 0.72));
  color: #fff;
}
.work-name { font-size: 12.5px; font-weight: 700; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.work-use {
  display: inline-flex; align-items: center; gap: 4px;
  font-size: 11px; font-weight: 600; color: #e4e4e7; flex-shrink: 0;
  opacity: 0; transform: translateX(-4px); transition: opacity 0.16s ease, transform 0.16s ease;
}
.work-card:hover .work-use, .work-card:focus-visible .work-use { opacity: 1; transform: translateX(0); }

.work-cta {
  grid-column: span 2;
  display: flex; align-items: center; gap: 16px; padding: 20px 24px;
  border-radius: 16px; text-decoration: none;
  background: #ffffff;
  border: 1.5px dashed #d4d4d8;
  transition: border-color 0.16s ease, border-style 0.16s ease;
}
.work-cta--span4 { grid-column: span 4; }
.work-cta--span3 { grid-column: span 3; }
.work-cta--span2 { grid-column: span 2; }
.work-cta--span1 { grid-column: span 1; flex-direction: column; align-items: flex-start; justify-content: space-between; padding: 18px; }
.work-cta--span1 .work-cta-arrow { align-self: flex-end; }
.work-cta:hover { border-color: var(--v5-p); border-style: solid; }
.work-cta-ic {
  width: 44px; height: 44px; border-radius: 12px;
  background: var(--v5-p); color: #fff; display: grid; place-items: center; flex-shrink: 0;
}
.work-cta-txt { display: flex; flex-direction: column; gap: 3px; flex: 1; min-width: 0; }
.work-cta-txt strong { font-size: 15.5px; font-weight: 800; color: var(--v5-fg); }
.work-cta-txt small { font-size: 12px; color: var(--v5-fg2); }
.work-cta-arrow {
  width: 36px; height: 36px; border-radius: 999px; background: var(--v5-soft); color: var(--v5-fg);
  display: grid; place-items: center; flex-shrink: 0;
}
.gallery-empty { text-align: center; color: var(--v5-fg3); font-size: 14px; padding: 40px 0; }

/* ================= CTA ================= */
.cta {
  width: min(1240px, calc(100% - 48px));
  margin: 72px auto 64px;
  padding: 64px 32px;
  border-radius: 24px;
  text-align: center;
  background: #111113;
  box-shadow: 0 28px 64px -26px rgba(0, 0, 0, 0.35);
}
.cta h2 { margin: 0; font-size: clamp(26px, 3.2vw, 38px); font-weight: 850; letter-spacing: -0.03em; color: #fff; }
.cta p { margin: 12px 0 26px; font-size: 15px; color: rgba(255, 255, 255, 0.72); }
.cta-btn {
  display: inline-flex; align-items: center; gap: 8px; height: 46px; padding: 0 26px;
  border-radius: 12px; background: #fff; color: #111113; font-size: 14.5px; font-weight: 800;
  text-decoration: none;
  transition: transform 0.15s ease, background 0.15s ease;
}
.cta-btn:hover { transform: translateY(-2px); background: #f4f4f5; }

/* ================= FOOTER ================= */
.foot { background: var(--v5-card); border-top: 1px solid var(--v5-line); }
.foot-inner { max-width: 1240px; margin: 0 auto; padding: 52px 24px 28px; }
.f-grid { display: grid; grid-template-columns: 2.2fr 1fr 1fr 1fr; gap: 36px; }
.f-logo { display: flex; align-items: center; gap: 10px; }
.f-logo-img { width: 30px; height: 30px; border-radius: 8px; }
.f-word { font-size: 19px; font-weight: 800; color: var(--v5-fg); }
.f-desc { margin: 14px 0 0; max-width: 340px; font-size: 13px; line-height: 1.7; color: var(--v5-fg2); }
.f-social { margin-top: 16px; display: flex; gap: 8px; }
.fs-item {
  width: 34px; height: 34px; border-radius: 10px; display: grid; place-items: center;
  background: var(--v5-bg); border: 1px solid var(--v5-line); color: var(--v5-fg2); cursor: pointer;
  transition: color 0.14s ease, border-color 0.14s ease, background 0.14s ease;
}
.fs-item:hover { color: var(--v5-fg); border-color: rgba(17, 17, 19, 0.3); background: var(--v5-soft); }
.f-col { display: flex; flex-direction: column; gap: 10px; }
.f-col-h { font-size: 13px; font-weight: 800; color: var(--v5-fg); margin-bottom: 4px; }
.f-link { font-size: 13px; color: var(--v5-fg2); text-decoration: none; transition: color 0.14s ease; width: fit-content; }
.f-link:hover { color: var(--v5-fg); }
.f-bottom {
  margin-top: 40px; padding-top: 20px; border-top: 1px solid var(--v5-line);
  display: flex; align-items: center; justify-content: space-between; font-size: 12px; color: var(--v5-fg3);
}

.pop-enter-active, .pop-leave-active { transition: opacity 0.15s ease, transform 0.15s ease; }
.pop-enter-from, .pop-leave-to { opacity: 0; transform: translateY(-4px); }

/* 滚动入场 */
.reveal { opacity: 0; translate: 0 20px; transition: opacity 0.5s ease, translate 0.5s cubic-bezier(0.2, 0.8, 0.2, 1); }
.reveal.in { opacity: 1; translate: 0 0; }
@media (prefers-reduced-motion: reduce) { .reveal { opacity: 1; translate: none; transition: none; } }

@media (max-width: 1120px) {
  .h3-left { width: 460px; padding: 24px 32px; }
}

@media (max-width: 960px) {
  .h3-hero {
    flex-direction: column;
    min-height: 0;
    max-height: none;
  }
  .h3-left {
    width: 100%;
    padding: 28px 20px 18px;
  }
  .h3-slogan { font-size: 46px; }
  .h3-sub { margin: 10px 0 20px; }
  .h3-right {
    padding: 0 20px 24px;
    flex-direction: column;
  }
  .h3-main-pic { aspect-ratio: 4 / 5; max-height: 440px; flex: none; }
  .h3-side-pics { flex-direction: row; height: 150px; }
  .h3-side-pic { height: 100%; }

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
  .h3-left { padding: 20px 16px 14px; }
  .h3-slogan { font-size: 40px; }
  .pbox { padding: 12px; border-radius: 16px; }
  .pbox-input { min-height: 48px; font-size: 14px; }
  .bar-select { min-width: 112px; flex: 1; }
  .param-popover { left: auto; right: 0; }
  .h3-right { padding: 0 16px 18px; }
  .h3-main-pic { height: 340px; aspect-ratio: auto; }
  .h3-side-pics { height: 110px; gap: 8px; }

  .section-head { flex-direction: column; align-items: flex-start; margin-bottom: 20px; width: calc(100% - 32px); }
  .section-head h2 { font-size: 24px; }
  .bento, .work-grid, .cta { width: calc(100% - 32px); }
  .features, .gallery { padding-top: 52px; }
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
  .cta { margin-top: 52px; margin-bottom: 44px; padding: 48px 20px; border-radius: 20px; }
  .f-grid { grid-template-columns: 1fr 1fr; gap: 26px; }
  .f-bottom { flex-direction: column; align-items: flex-start; gap: 8px; }
}
</style>
