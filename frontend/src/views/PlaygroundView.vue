<script setup>
import { ref, reactive, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { api, jsonBody, generatedUrl } from '../api'
import { auth, refreshMe } from '../auth'
import { draft } from '../playground'
import Icon from '../components/Icon.vue'
import SelectMenu from '../components/SelectMenu.vue'
import MediaLightbox from '../components/MediaLightbox.vue'
import { pointsLabel } from '../credits'
import { sortResolutions } from '../utils/format'
import { copyText } from '../utils/clipboard'
import { sellableQualities } from '../videoCaps'

const route = useRoute()

// ---- credits: the logged-in user's REAL server-side balance ----
const credits = computed(() => Number(auth.user?.credits || 0))

const allModels = ref([])      // managed-models list
const presets = ref([])        // video family presets

// Seed every form field from the shared draft (module-level) so navigating
// away from the page and coming back keeps the prompt + selected model +
// params. Each local ref then syncs back into the draft on change.
const mode = ref(draft.mode || 'image')
const modelId = ref(draft.modelId || '')
const prompt = ref(draft.prompt || '')
const ratio = ref(draft.ratio || '')
const resolution = ref(draft.resolution || '')
const duration = ref(draft.duration || '')
const deai = ref(draft.deai || false)

watch(mode,       (v) => { draft.mode = v })
watch(modelId,    (v) => { draft.modelId = v })
watch(prompt,     (v) => { draft.prompt = v })
watch(ratio,      (v) => { draft.ratio = v })
watch(resolution, (v) => { draft.resolution = v })
watch(duration,   (v) => { draft.duration = v })
watch(deai,       (v) => { draft.deai = v })

const refImages = ref([])      // [{ name, dataUrl }]
const fileInput = ref(null)

// Concurrent generation: each 生成 click fires an INDEPENDENT /generate and adds
// a card — the UI never locks, so several can run at once. `tasks` holds the
// in-session cards (newest first); `history` fills the grid up to 10 with the
// user's recent finished results from the server.
const tasks = ref([])
const history = ref([])
// Gateway-timeout statuses our BACKEND never emits — a CDN/proxy (e.g. EdgeOne
// 524) gave up waiting while the synchronous /generate is STILL rendering. The
// task stays "running" and loadHistory() claims it once the result lands.
const GATEWAY_TIMEOUT = new Set([0, 408, 504, 520, 521, 522, 523, 524, 525])
const error = ref('')
const lightbox = ref(null)
// Videos whose first-frame thumbnail is missing (old videos) — fall back to
// the muted <video> preview for those cards.
const thumbFail = reactive({})
const toast = ref('')
let pollTimer = null

const fileKey = (u) => (u || '').split('?')[0].split('/').pop()
const taskKey = (x) => [x.model, x.kind, (x.prompt || '').trim()].join('|')
// Up to 10 cards (一行五个 × 2): in-session tasks first, then the server's recent
// rows (进行中 + 成功) so the grid stays filled; loadHistory() prunes an optimistic
// task once the server tracks it → never a duplicate. 新的顶掉老的.
const displayItems = computed(() => [...tasks.value, ...history.value].slice(0, 5))

// ---- 大图 + 缩略图条焦点导航 ----
// 焦点默认最新一张(下标 0);点缩略图/大图箭头/键盘 ←→ 切换。新任务进来时
// run() 把焦点重置到最新;焦点项被删除或淘汰出窗口时回落到剩余最新一张。
const focusIdx = ref(0)
const focused = computed(() => displayItems.value[focusIdx.value] || null)
watch(displayItems, (list) => {
  if (focusIdx.value >= list.length) focusIdx.value = Math.max(0, list.length - 1)
})
function focusStep(d) {
  const n = focusIdx.value + d
  if (n < 0 || n >= displayItems.value.length) return
  focusIdx.value = n
}

// ---- derived ----
const models = computed(() =>
  allModels.value.filter((m) => m.sellable && m.type === mode.value),
)
const modelOptions = computed(() =>
  models.value.map((m) => ({ value: m.id, label: m.alias || m.name || m.id })),
)
const model = computed(() => allModels.value.find((m) => m.id === modelId.value) || null)
const familyPreset = computed(() => {
  if (mode.value !== 'video' || !model.value) return null
  return presets.value.find((p) => p.key === model.value.id) || null
})

const ratios = computed(() => {
  const fromModel = model.value?.ratios || []
  if (fromModel.length) return fromModel
  return mode.value === 'video' ? ['16x9'] : ['1:1']
})
// Firefly Image 5 instruct-edit derives the aspect ratio from the reference
// image — hide the ratio picker (backend also omits aspectRatio) when a ref is
// attached, otherwise the request is rejected with a validation error.
const showRatio = computed(() => !(modelId.value === 'firefly-image-5' && refImages.value.length > 0))
const resolutions = computed(() => {
  const sellable = sellableQualities(model.value)
  if (sellable.length) return sortResolutions(sellable)
  return mode.value === 'video' ? ['720p'] : ['1K']
})
const durations = computed(() => {
  // 离散时长档来自模型规格（options）；按秒数升序，最短档在前。
  const keys = (model.value?.durations || [])
    .slice()
    .sort((a, b) => parseFloat(a) - parseFloat(b))
  if (keys.length) return keys
  return familyPreset.value?.durations || ['5s']
})

const maxRefs = computed(() => {
  if (mode.value === 'video') {
    const a = Number(familyPreset.value?.max_reference_images || 0)
    const b = Number(model.value?.max_reference_images || 0)
    if (refMode.value === 'frame') return Math.min(Math.max(a, b), 2)
    // preset 模型的 max_reference_images 已是各类资产合计;custom 上游模型
    // 按类分别配置(图/视/音),总上限要相加。
    const extra = familyPreset.value ? 0 : maxVideos.value + maxAudios.value
    return Math.max(a, b) + extra
  }
  // Image-to-image: honor the model's configured max (e.g. 3 or 6 refs, set per
  // model). Fall back to 1 when image_to_image is on but no count was set.
  const m = Number(model.value?.max_reference_images || 0)
  if (m > 0) return m
  return model.value?.image_to_image ? 1 : 0
})
const refModeDefault = computed(() => familyPreset.value?.reference_mode || model.value?.reference_mode || 'none')
const supportsBoth = computed(() => { const m = model.value; return m && m.reference_mode === 'style' && (m.max_reference_images || 0) >= 2 })
const refMode = ref(refModeDefault.value)
watch(refModeDefault, (v) => { refMode.value = v })

// 预设里声明的音/视频参考上限;custom 上游模型直接读模型字段
// (max_reference_videos/audios);两者都没声明 = null → 按模型类型回落
// (seedance 默认 3,其它 0)。
const maxVideosRaw = computed(() => {
  const p = familyPreset.value?.max_videos
  if (p !== undefined && p !== null) return Number(p)
  const m = Number(model.value?.max_reference_videos || 0)
  return m > 0 ? m : null
})
const maxAudiosRaw = computed(() => {
  const p = familyPreset.value?.max_audios
  if (p !== undefined && p !== null) return Number(p)
  const m = Number(model.value?.max_reference_audios || 0)
  return m > 0 ? m : null
})
// seedance 系兜底 3/3 参考上限（模型字段显式声明的上限优先,见 maxVideosRaw）。
const isSeedanceModel = computed(() => /^seedance/.test(model.value?.id || ''))
// 支持图片以外的参考资产（视频/音频）的模型：seedance 系 + 预设声明了音视频上限的
const supportsMediaRefs = computed(() =>
  isSeedanceModel.value || maxVideosRaw.value > 0 || maxAudiosRaw.value > 0)

// 连续时长（range 规格:duration_min/max 且没有离散档）走滑杆;
// 离散 options 档走时长按钮。视频一律按秒计价（档位价 = 每秒价）。
const durIsRange = computed(() =>
  mode.value === 'video' && !!model.value &&
  (model.value.duration_max || 0) > 0 && !(model.value.durations || []).length)
const secsRange = computed(() => {
  if (!durIsRange.value) return null
  return {
    min: Math.max(1, Number(model.value.duration_min) || 1),
    max: Number(model.value.duration_max),
  }
})
const secs = ref(secsRange.value?.min || 5)
watch(secsRange, (r) => { if (r && (secs.value < r.min || secs.value > r.max)) secs.value = r.min })
// Most video models (veo31, luma) support pure text2video, so refs are optional.
// A model can opt into strict image-to-video by declaring `requires_reference`
// in its preset (e.g. runway-gen4-turbo) — then a first-frame image is mandatory.
const refsRequired = computed(() =>
  mode.value === 'video' && !!familyPreset.value?.requires_reference)

// ---- price (per generation, derived from selected model + params) ----
// 代理用户走代理价:某档设了代理价就用它,否则回退普通价(支持的档位始终由普通价决定)。
const isAgent = computed(() => auth.user?.role === 'agent')
function tierPrice(normalMap, agentMap, key) {
  const n = (normalMap || {})[key]
  if (n == null) return null            // 不支持该档(由普通价决定)
  if (isAgent.value) {
    const a = (agentMap || {})[key]
    if (a != null) return Number(a)
  }
  return Number(n)
}
// 去AI特征 per-tier surcharge (loaded from /deai-pricing; defaults 1/2/3 分).
const deaiPricing = ref({ enabled: false, price_1k: 1, price_2k: 2, price_4k: 3 })
const deaiEnabled = computed(() => !!deaiPricing.value.enabled)
const deaiSurcharge = computed(() => {
  const key = { '1K': 'price_1k', '2K': 'price_2k', '4K': 'price_4k' }[resolution.value] || 'price_1k'
  return Number(deaiPricing.value[key] ?? 0)
})
const price = computed(() => {
  if (!model.value) return null
  const m = model.value
  if (mode.value === 'video') {
    // vivid 语义：档位价 = 每秒价,实付 = 单价 × 时长秒数。
    const rate = tierPrice(m.prices, m.prices_agent, resolution.value)
    if (rate == null) return null
    const durSecs = durIsRange.value ? secs.value : parseFloat(duration.value)
    if (!durSecs) return null
    return rate * durSecs
  }
  const base = tierPrice(m.prices, m.prices_agent, resolution.value)
  if (base == null) return null
  return base + (deaiEnabled.value && deai.value ? deaiSurcharge.value : 0)
})
const priceLabel = computed(() => price.value == null ? '—' : pointsLabel(price.value))
const canAfford = computed(() => price.value == null || credits.value >= price.value)
const creditsLabel = computed(() => pointsLabel(credits.value))

const promptIdeas = computed(() => mode.value === 'video'
  ? [
      '雨后霓虹街道，镜头缓慢推进，水洼倒映蓝紫色灯光，电影感',
      '金色麦田随风起伏，无人机俯拍缓缓拉升，黄昏逆光',
      '云海上的漂浮岛屿，瀑布落入云层，晨光渐亮，奇幻史诗感',
    ]
  : [
      '黄昏时分，金色麦田里奔跑的金毛猎犬，电影感，柔和逆光',
      '雨夜霓虹街道中的孤独旅人，蓝紫色调，电影海报构图',
      '云朵之上的漂浮岛屿，晨光穿过瀑布，奇幻插画，细节丰富',
    ])
function usePromptIdea(text) {
  prompt.value = text
  flash('已填入提示词')
}

function ratioStyle(r) {
  const parts = String(r).toLowerCase().replace('x', ':').split(':').map(Number)
  const a = parts[0] || 1
  const b = parts[1] || 1
  const maxW = 20
  const maxH = 17
  let w
  let h
  if (a >= b) {
    w = maxW
    h = Math.max(8, Math.round((maxW * b) / a))
  } else {
    h = maxH
    w = Math.max(8, Math.round((maxH * a) / b))
  }
  return { width: `${w}px`, height: `${h}px` }
}

// ---- helpers ----
function firstOf(arr) {
  return (arr && arr.length) ? arr[0] : ''
}
// Selecting a model (or switching image/video) resets each picker to that
// model's FIRST tier — the default should always be the first option, not
// whatever was carried over from the previously-selected model.
function applyModelDefaults() {
  ratio.value = firstOf(ratios.value)
  resolution.value = firstOf(resolutions.value)
  duration.value = firstOf(durations.value)
  // 切换模型保留已上传的参考图,只按新模型的上限裁剪(上限为 0 则清空)。
  if (refImages.value.length > maxRefs.value) {
    refImages.value = refImages.value.slice(0, maxRefs.value)
  }
}
function selectModel(id) {
  modelId.value = id
  applyModelDefaults()
}

function setMode(m) {
  if (mode.value === m) return
  mode.value = m
  clearRefs()   // 切换生图/生视频清空参考文件
  // pick a default model of the new kind, if any
  const first = allModels.value.find((x) => x.sellable && x.type === m)
  modelId.value = first?.id || ''
  applyModelDefaults()
}

function openPicker() { fileInput.value && fileInput.value.click() }
// Backend rejects reference images over 20MB (maxReferenceImageBytes). Enforce it
// here at pick time so an oversized image fails fast with a clear message instead
// of charging + failing upstream after the upload.
const MAX_REF_BYTES = 20 * 1024 * 1024
// seedance 参考图模式各类上限（预设可覆盖：Leonardo 私有 seedance 只吃 1 段音频）
const maxImages = computed(() =>
  Number(familyPreset.value?.max_images) ||
  Number(model.value?.max_reference_images) ||
  maxRefs.value)
// 参考文件徽标:只列出上限 >0 的类别(图片总是显示)。
const refKindsLabel = computed(() => {
  const parts = [`图片${refCounts.value.imgs}/${maxImages.value}`]
  if (maxVideos.value > 0) parts.push(`视频${refCounts.value.vids}/${maxVideos.value}`)
  if (maxAudios.value > 0) parts.push(`音频${refCounts.value.auds}/${maxAudios.value}`)
  return parts.join(' · ')
})
// 未声明时的回落只适用于 seedance 系(老协议默认 3/3);custom 等显式声明的
// 模型没填 = 0,不再兜底成 3。
const maxVideos = computed(() => (maxVideosRaw.value === null ? (isSeedanceModel.value ? 3 : 0) : maxVideosRaw.value))
const maxAudios = computed(() => (maxAudiosRaw.value === null ? (isSeedanceModel.value ? 3 : 0) : maxAudiosRaw.value))
// 参考视频/音频累计秒数随本次输出时长收缩（vivid 协议：选 5s 生成则参考总计最多 5s）。
// 服务端同样校验，这里只是提交前先拦一下。
function videoRefDurationError() {
  if (mode.value !== 'video') return ''
  const rawLimit = durIsRange.value ? Number(secs.value) : parseFloat(duration.value)
  if (!(rawLimit > 0)) return ''
  const limit = Math.round(rawLimit * 1000) / 1000
  const vTotal = refImages.value
    .filter((r) => r.fileType === 'video')
    .reduce((n, v) => n + (v.duration || 0), 0)
  if (vTotal - limit > 1e-6) return `视频参考总时长 ${vTotal.toFixed(1)} 秒，最多 ${limit} 秒`
  const aTotal = refImages.value
    .filter((r) => r.fileType === 'audio')
    .reduce((n, a) => n + (a.duration || 0), 0)
  if (aTotal - limit > 1e-6) return `音频参考总时长 ${aTotal.toFixed(1)} 秒，最多 ${limit} 秒`
  return ''
}

// seedance 参考图（非首尾帧）模式下允许图片/视频/音频
const fileAccept = computed(() => {
  if (supportsMediaRefs.value && refMode.value !== 'frame' && mode.value === 'video')
    return 'image/*,video/*,audio/*'
  return 'image/*'
})

// 当前各类文件数量
const refCounts = computed(() => {
  const imgs = refImages.value.filter(f => !f.fileType || f.fileType === 'image').length
  const vids = refImages.value.filter(f => f.fileType === 'video').length
  const auds = refImages.value.filter(f => f.fileType === 'audio').length
  return { imgs, vids, auds }
})

function onFiles(ev) {
  addFiles(Array.from(ev.target.files || []))
  if (ev.target) ev.target.value = ''
}
// Shared by the file picker AND drag-and-drop. Honors per-model max + per-type
// limits (image/video/audio) + 20MB cap.
function addFiles(files) {
  const allowMedia = supportsMediaRefs.value && refMode.value !== 'frame' && mode.value === 'video'
  const tooBig = []
  for (const f of files) {
    if (!f || !f.type) continue
    const isImage = f.type.startsWith('image/')
    const isVideo = f.type.startsWith('video/')
    const isAudio = f.type.startsWith('audio/')
    if (!isImage && !(allowMedia && (isVideo || isAudio))) continue
    if (refImages.value.length >= maxRefs.value) break
    if (f.size > MAX_REF_BYTES) { tooBig.push(f.name); continue }
    const { imgs, vids, auds } = refCounts.value
    if (isVideo && vids >= maxVideos.value) continue
    if (isAudio && auds >= maxAudios.value) continue
    if (isImage && allowMedia && imgs >= maxImages.value) continue
    const fileType = isVideo ? 'video' : isAudio ? 'audio' : 'image'
    if (isImage) {
      makeThumb(f).then((thumb) => {
        if (thumb) { refImages.value.push({ name: f.name, file: f, thumb, fileType: 'image' }); return }
        const reader = new FileReader()
        reader.onload = () => refImages.value.push({ name: f.name, file: f, dataUrl: reader.result, fileType: 'image' })
        reader.readAsDataURL(f)
      })
    } else if (isVideo) {
      // 视频：截首帧当缩略图 + 记录时长
      const mediaUrl = URL.createObjectURL(f)
      makeVideoThumb(mediaUrl).then(({ thumb, duration }) => {
        refImages.value.push({ name: f.name, file: f, fileType, thumb, duration, mediaUrl })
      })
    } else {
      // 音频：objectURL 用于内联播放，metadata 拿时长
      const mediaUrl = URL.createObjectURL(f)
      const a = new Audio()
      a.preload = 'metadata'
      a.onloadedmetadata = () => {
        refImages.value.push({ name: f.name, file: f, fileType, mediaUrl, duration: a.duration })
      }
      a.onerror = () => refImages.value.push({ name: f.name, file: f, fileType, mediaUrl })
      a.src = mediaUrl
    }
  }
  error.value = tooBig.length
    ? `文件超过 20MB 已跳过：${tooBig.join('、')}（请压缩后再传）`
    : ''
}
// Downscale an image blob/file to a small display-only thumbnail so the DOM
// never holds a multi-MB original just to render an 80px preview. The original
// bytes are untouched — uploads always use the source file/URL.
function makeThumb(blob, maxSide = 320) {
  return new Promise((resolve) => {
    const url = URL.createObjectURL(blob)
    const img = new Image()
    img.onload = () => {
      try {
        const scale = Math.min(1, maxSide / Math.max(img.width, img.height))
        const w = Math.max(1, Math.round(img.width * scale))
        const h = Math.max(1, Math.round(img.height * scale))
        const canvas = document.createElement('canvas')
        canvas.width = w
        canvas.height = h
        canvas.getContext('2d').drawImage(img, 0, 0, w, h)
        resolve(canvas.toDataURL('image/jpeg', 0.8))
      } catch {
        resolve('')
      } finally {
        URL.revokeObjectURL(url)
      }
    }
    img.onerror = () => { URL.revokeObjectURL(url); resolve('') }
    img.src = url
  })
}

// URL-backed refs (restored / 加入参考图) preview via the server-generated
// thumbnail object (url + '.thumb.jpg', ≤512px). The serving route falls back
// to the original when the thumb is missing, so this is always safe. The plain
// url remains what gets re-submitted.
function serverThumb(u) { return u + '.thumb.jpg' }

// Drag-and-drop onto the reference area.
const dragOver = ref(false)
function onDrop(ev) {
  ev.preventDefault()
  dragOver.value = false
  if (maxRefs.value <= 0) return
  addFiles(Array.from(ev.dataTransfer?.files || []))
}
function onDragOver(ev) {
  ev.preventDefault()
  if (maxRefs.value > 0) dragOver.value = true
}
function onDragLeave(ev) {
  // ignore leave events bubbling from children
  if (ev.currentTarget.contains(ev.relatedTarget)) return
  dragOver.value = false
}
function clearRefs() {
  stopAudio()
  for (const r of refImages.value) if (r.mediaUrl) URL.revokeObjectURL(r.mediaUrl)
  refImages.value = []
}
function removeRef(r) {
  const i = refImages.value.indexOf(r)
  if (i < 0) return
  if (r.mediaUrl) URL.revokeObjectURL(r.mediaUrl)
  if (r === playingAudio.value) stopAudio()
  refImages.value.splice(i, 1)
}

// 参考区分两块渲染：图片/视频走方块缩略图，音频单独一行（可播放条）。
const tileRefs = computed(() => refImages.value.filter((r) => r.fileType !== 'audio'))
const audioRefs = computed(() => refImages.value.filter((r) => r.fileType === 'audio'))

// mm:ss
function fmtDur(s) {
  if (!isFinite(s) || s <= 0) return ''
  const n = Math.round(s)
  return `${Math.floor(n / 60)}:${String(n % 60).padStart(2, '0')}`
}

// 音频内联播放：同一时间只播一条，用一个共享 <audio> 元素。
const playingAudio = ref(null)
const audioEl = new Audio()
audioEl.onended = () => { playingAudio.value = null }
function stopAudio() {
  audioEl.pause()
  playingAudio.value = null
}
function toggleAudio(r) {
  if (playingAudio.value === r) { stopAudio(); return }
  audioEl.src = r.mediaUrl
  audioEl.play().catch(() => {})
  playingAudio.value = r
}

// 截视频首帧做缩略图（objectURL 同源，canvas 不会 taint）。
function makeVideoThumb(url, maxSide = 320) {
  return new Promise((resolve) => {
    const v = document.createElement('video')
    v.muted = true
    v.preload = 'auto'
    v.src = url
    const done = (thumb) => resolve({ thumb, duration: v.duration })
    v.addEventListener('loadeddata', () => {
      try {
        const scale = Math.min(1, maxSide / Math.max(v.videoWidth, v.videoHeight))
        const c = document.createElement('canvas')
        c.width = Math.max(1, Math.round(v.videoWidth * scale))
        c.height = Math.max(1, Math.round(v.videoHeight * scale))
        c.getContext('2d').drawImage(v, 0, 0, c.width, c.height)
        done(c.toDataURL('image/jpeg', 0.8))
      } catch { done('') }
    })
    v.addEventListener('error', () => done(''))
  })
}

// Re-hydrate reference thumbnails from server URLs (after a reload). Fetches
// each /images URL (same-origin, cookie-authed) and converts to a data URL so
// the thumbnail renders AND the ref can be re-submitted unchanged. Shared by
// image and video — both persist their refs the same way server-side.
// Re-display refs by URL only — the thumbnail renders straight from /images/<ref>.
// We DON'T fetch+convert here; conversion to base64 happens lazily at submit time
// (refToBase64), so a ref that's only viewed never needs a network round-trip.
function restoreRefs(urls) {
  if (!Array.isArray(urls) || !urls.length) return
  if (refImages.value.length) return   // don't clobber refs the user already added
  refImages.value = urls.map((u) => ({ name: 'ref', url: u, thumb: serverThumb(u) }))
}

// refToBase64 yields the raw base64 the backend expects, from a freshly picked
// ref (file — the untouched original), a data-URL ref (pasted/frame captures)
// or a restored one (url → fetch). Returns '' on failure.
async function refToBase64(r) {
  try {
    if (r.file) {
      const dataUrl = await new Promise((res, rej) => {
        const fr = new FileReader()
        fr.onload = () => res(fr.result)
        fr.onerror = rej
        fr.readAsDataURL(r.file)
      })
      return dataUrl.replace(/^data:[^,]*,/, '')
    }
    if (r.dataUrl) return r.dataUrl.replace(/^data:[^,]*,/, '')
    if (r.url) {
      const blob = await (await fetch(r.url)).blob()
      const dataUrl = await new Promise((res, rej) => {
        const fr = new FileReader()
        fr.onload = () => res(fr.result)
        fr.onerror = rej
        fr.readAsDataURL(blob)
      })
      return dataUrl.replace(/^data:[^,]*,/, '')
    }
  } catch { /* fall through */ }
  return ''
}

let toastTimer = null
function flash(msg) {
  toast.value = msg
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => (toast.value = ''), 1800)
}

async function copyPrompt(item) {
  const text = (item && item.prompt) || ''
  if (!text.trim()) return
  flash(await copyText(text) ? '指令已复制' : '复制失败')
}

async function copyImage(url) {
  try {
    const blob = await (await fetch(url)).blob()
    const pngBlob = blob.type === 'image/png'
      ? blob
      : await new Promise((resolve, reject) => {
          createImageBitmap(blob).then((bitmap) => {
            const canvas = document.createElement('canvas')
            canvas.width = bitmap.width
            canvas.height = bitmap.height
            const ctx = canvas.getContext('2d')
            if (!ctx) { reject(new Error('no canvas ctx')); return }
            ctx.drawImage(bitmap, 0, 0)
            canvas.toBlob((out) => {
              if (out) resolve(out)
              else reject(new Error('png convert failed'))
            }, 'image/png')
          }).catch(reject)
        })
    await navigator.clipboard.write([new ClipboardItem({ 'image/png': pngBlob })])
    flash('图片已复制')
  } catch {
    flash('复制失败')
  }
}

// ---- generate (concurrent — no lock) ----
// 生图 can request 1–4 images at once: each is an independent task/charge.
const count = ref(1)
const batchCount = computed(() => (mode.value === 'image' ? Math.max(1, Math.min(4, count.value)) : 1))

// Guard against accidental double-clicks: a second run() within 600ms is
// ignored (each click otherwise fires an independent, charged generation).
let lastRunAt = 0
async function run() {
  const now = Date.now()
  if (now - lastRunAt < 600) return
  lastRunAt = now
  if (!modelId.value) { error.value = '请选择模型'; return }
  if (!prompt.value.trim()) { error.value = '请输入提示词'; return }
  if (refsRequired.value && refImages.value.length < 1) {
    error.value = '该视频模型需要至少 1 张参考图 (首帧)'
    return
  }
  const refErr = videoRefDurationError()
  if (refErr) { error.value = refErr; return }
  if (price.value == null) {
    error.value = '该参数组合未定价 (留空 = 不支持)'
    return
  }
  const n = batchCount.value
  if (price.value != null && credits.value < price.value * n) {
    error.value = `积分不足 — 需要 ${pointsLabel(price.value * n)},余额 ${pointsLabel(credits.value)}`
    return
  }
  error.value = ''
  // A new generation clears any lingering real-time error cards.
  tasks.value = tasks.value.filter((t) => t.status !== 'failed')
  // Fire N independent tasks (no await between them → all run concurrently).
  for (let i = 0; i < n; i++) fireOne()
  focusIdx.value = 0 // 焦点跳到新任务
}

async function fireOne() {
  // Snapshot the form NOW — concurrent tasks keep their own params even if the
  // user edits the form (or fires another batch) while this one runs.
  const task = {
    id: Math.random().toString(36).slice(2, 10),
    model: model.value?.alias || modelId.value,
    kind: mode.value,
    prompt: prompt.value,
    ratio: ratio.value,
    resolution: resolution.value,
    duration: mode.value === 'video' ? (durIsRange.value ? secs.value + 's' : duration.value) : '',
    deai: mode.value === 'image' && deaiEnabled.value ? deai.value : false,
    status: 'pending',
    url: '',
    error: '',
    elapsed_ms: 0,
    charged: price.value,
    ts: Date.now(),
  }
  const refsSnapshot = refImages.value.slice()
  const chargedPrice = price.value
  tasks.value.unshift(task)
  if (tasks.value.length > 12) tasks.value = tasks.value.slice(0, 12)

  // Optimistically deduct the price (server debits before generating; a failure
  // refunds + refreshMe reconciles).
  if (auth.user && chargedPrice != null) {
    auth.user.credits = Math.max(0, Number(auth.user.credits || 0) - chargedPrice)
  }

  const payload = {
    model: task.model, prompt: task.prompt, ratio: task.ratio, resolution: task.resolution,
  }
  if (task.kind === 'video') { payload.duration = durIsRange.value ? secs.value + 's' : task.duration; if (refMode.value !== refModeDefault.value) payload.reference_mode = refMode.value }
  if (task.kind === 'image' && task.deai) payload.deai = true
  if (refsSnapshot.length) {
    const refs = await Promise.all(refsSnapshot.map(refToBase64))
    payload.reference_images = refs.filter(Boolean)
  }

  // 同一个任务带固定的 Idempotency-Key:长请求期间连接被重置、浏览器/网关透明
  // 重发 POST 时,后端不会再生成一次、再扣一次积分。
  const opts = jsonBody('POST', payload)
  opts.headers['Idempotency-Key'] = task.id + '-' + task.ts

  try {
    const r = await api('/generate', opts)
    if (r.ok && r.data?.url) {
      task.status = 'done'
      task.url = r.data.url
      task.elapsed_ms = r.data.elapsed_ms
      task.charged = r.data.charged ?? chargedPrice
      if (auth.user && r.data.credits != null) auth.user.credits = r.data.credits
    } else if (r.status === 409 && String(r.data?.detail || '').includes('重复提交')) {
      // 这次响应来自被透明重发的那个 POST —— 原任务还在生成,保持 running,
      // loadHistory() 在结果落库后认领它。
      task.status = 'running'
    } else if (GATEWAY_TIMEOUT.has(r.status)) {
      // CDN/代理回源超时(如 EdgeOne 524)—— 后端仍在生成。保持 running,
      // loadHistory() 在结果落库后认领它。
      task.status = 'running'
    } else {
      await refreshMe()
      task.status = 'failed'
      task.error = r.data?.detail || `失败 (${r.status})`
    }
  } catch (e) {
    await refreshMe()
    task.status = 'failed'
    task.error = String(e)
  }
  loadHistory()
}

// Fill the grid up to 10 with the user's recent rows (进行中 + 成功). Past
// FAILURES are never shown from history — an error is only relevant for the live
// generation the user just ran. Prune optimistic tasks the server now tracks.
let prevPending = 0
async function loadHistory() {
  // Server-side filter: status IN (pending, success), newest 12 — exactly the
  // rows the grid shows, in one query (no client over-fetch).
  const r = await api('/logs?limit=10&statuses=pending,success&source=user&exclude_showcase=1&media=1')
  if (!r.ok) return
  history.value = (r.data?.data || [])
    .filter((e) => e.status === 'pending' || e.file)
    .map((e) => ({
      id: 'srv-' + e.id,
      prompt: e.prompt, model: e.model, kind: e.kind,
      ratio: e.ratio, resolution: e.resolution, duration: e.duration, deai: !!e.deai,
      status: e.status === 'success' ? 'done' : 'running',
      url: e.file ? generatedUrl(e.file) : '',
      error: '',
      elapsed_ms: e.elapsed_ms,
    }))
  // Hand each optimistic task over to the server once it's tracked there: drop a
  // pending task when a matching server pending row exists, a done task once its
  // file is in the server's rows. A FAILED task is a live error — keep it.
  const serverPending = new Set(history.value.filter((h) => h.status === 'running').map(taskKey))
  const serverFiles = new Set(history.value.filter((h) => h.url).map((h) => fileKey(h.url)))
  tasks.value = tasks.value.filter((t) => {
    if (t.status === 'failed') return true
    if (t.status === 'done') return !serverFiles.has(fileKey(t.url))
    return !serverPending.has(taskKey(t))
  })
  if (serverPending.size < prevPending) refreshMe()
  prevPending = serverPending.size
}

// Delete one of my works: remove the stored file (+thumb) server-side, then
// drop the card locally so it disappears before the next history poll.
async function deleteItem(item) {
  if (!item || !item.url) return
  if (!confirm('确定删除这个作品？删除后不可恢复')) return
  const rel = (item.url || '').split('?')[0].split('/images/').pop()
  const r = await api('/my-files?file=' + encodeURIComponent(rel), { method: 'DELETE' })
  if (r.ok) {
    tasks.value = tasks.value.filter((t) => t.id !== item.id)
    history.value = history.value.filter((h) => h.id !== item.id)
    flash('已删除')
  } else {
    flash(r.data?.detail || '删除失败')
  }
}

// Click a generated IMAGE → use it as a reference. Single-ref model: replace the
// existing ref. Multi-ref: append if there's room, else replace the last one.
function useAsRef(item) {
  if (!item || !item.url || item.status !== 'done') return
  if (item.kind === 'video') return
  const cap = maxRefs.value
  if (cap <= 0) { flash('当前模型不支持参考图'); return }
  const ref = { name: 'ref', url: item.url, thumb: serverThumb(item.url) }
  if (cap === 1) {
    refImages.value = [ref]
  } else if (refImages.value.length >= cap) {
    refImages.value.splice(cap - 1, 1, ref)
  } else {
    refImages.value.push(ref)
  }
  flash('已加入参考图')
}

// Grab the LAST frame of a video as a PNG data URL (same-origin → canvas isn't
// tainted). Used to continue a video from where it ended (首尾帧 models).
function lastFrameDataUrl(url) {
  return new Promise((resolve) => {
    const v = document.createElement('video')
    v.crossOrigin = 'anonymous'
    v.muted = true
    v.preload = 'auto'
    v.src = url
    const grab = () => {
      try {
        const c = document.createElement('canvas')
        c.width = v.videoWidth; c.height = v.videoHeight
        c.getContext('2d').drawImage(v, 0, 0)
        resolve(c.toDataURL('image/png'))
      } catch { resolve('') }
    }
    v.addEventListener('loadeddata', () => {
      const t = Math.max(0, (v.duration || 0) - 0.05)
      if (isFinite(t) && t > 0) v.currentTime = t
      else grab()
    })
    v.addEventListener('seeked', grab)
    v.addEventListener('error', () => resolve(''))
  })
}

// Use a generated VIDEO's LAST frame as the 首帧 (first reference) — 首尾帧
// (frame) models only. Triggered by the small button; clicking the video zooms.
async function useVideoFrame(item) {
  if (!item || !item.url) return
  // Prefer the server-stored FULL-RES last-frame still; old videos without one
  // fall back to grabbing the frame from the video via canvas.
  const dataUrl = (await storedLastFrameDataUrl(item.url)) || (await lastFrameDataUrl(item.url))
  if (!dataUrl) { flash('截取末帧失败'); return }
  const ref = { name: 'frame', dataUrl }
  if (refImages.value.length === 0) refImages.value = [ref]
  else refImages.value.splice(0, 1, ref)   // replace the 首帧 slot
  flash('已把视频末帧设为首帧')
}

// Fetch the server-stored last-frame still (url + '.last.jpg'). The server
// falls back to the ORIGINAL VIDEO when the still doesn't exist (old videos),
// so verify the response really is an image before using it.
async function storedLastFrameDataUrl(url) {
  try {
    const r = await fetch(url + '.last.jpg')
    if (!r.ok || !(r.headers.get('content-type') || '').startsWith('image/')) return ''
    const blob = await r.blob()
    return await new Promise((res) => {
      const fr = new FileReader()
      fr.onload = () => res(fr.result)
      fr.onerror = () => res('')
      fr.readAsDataURL(blob)
    })
  } catch { return '' }
}

function onKey(e) {
  if (e.key === 'Escape') { lightbox.value = null; return }
  const t = e.target
  const typing = t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.tagName === 'SELECT' || t.isContentEditable)
  if (typing || lightbox.value) return
  if (e.key === 'ArrowLeft') focusStep(-1)
  else if (e.key === 'ArrowRight') focusStep(1)
}

function onPromptKeydown(e) {
  if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
    e.preventDefault()
    run()
  }
}

function onPaste(e) {
  if (maxRefs.value <= 0) return
  const items = Array.from(e.clipboardData?.items || [])
  const files = items
    .filter((it) => it.kind === 'file' && it.type.startsWith('image/'))
    .map((it) => it.getAsFile())
    .filter(Boolean)
  if (!files.length) return
  e.preventDefault()
  addFiles(files)
  flash('已从剪贴板添加参考图')
}

onMounted(async () => {
  refreshMe()   // pull the latest real balance
  const [mm, pp, dp] = await Promise.all([api('/managed-models'), api('/video-presets'), api('/deai-pricing')])
  allModels.value = mm.data?.data || []
  presets.value = pp.data?.data || []
  if (dp.ok && dp.data) deaiPricing.value = dp.data
  // Pre-fill from query string (?prompt=...&model=...&ratio=...&resolution=...)
  // — used by the home page's promptBox & example cards to seed the form in one click.
  const qPrompt = String(route.query.prompt || '')
  const qModel = String(route.query.model || '')
  const qRatio = String(route.query.ratio || '')
  const qRes = String(route.query.resolution || '')
  if (qPrompt) prompt.value = qPrompt
  let selected = null
  if (qModel) {
    selected = allModels.value.find((m) => m.id === qModel && m.sellable)
  }
  const draftModel = !qModel && modelId.value
    ? allModels.value.find((m) => m.id === modelId.value && m.sellable)
    : null
  if (!selected && !draftModel) {
    selected = allModels.value.find((m) => m.sellable && m.type === 'image')
      || allModels.value.find((m) => m.sellable)
  }
  const chosen = selected || draftModel
  if (chosen) {
    mode.value = chosen.type
    modelId.value = chosen.id
    applyModelDefaults()
    if (qRatio && ratios.value.includes(qRatio)) ratio.value = qRatio
    if (qRes && resolutions.value.includes(qRes)) resolution.value = qRes
  }
  window.addEventListener('keydown', onKey)
  window.addEventListener('paste', onPaste)
  // Fill the grid with the user's recent results, then refresh every 3s so
  // finished tasks (incl. gateway-timed-out ones) land without a reload.
  loadHistory()
  pollTimer = setInterval(loadHistory, 3000)
})
onUnmounted(() => {
  window.removeEventListener('keydown', onKey)
  window.removeEventListener('paste', onPaste)
  clearInterval(pollTimer)
  stopAudio()
  for (const r of refImages.value) if (r.mediaUrl) URL.revokeObjectURL(r.mediaUrl)
})
</script>

<template>
  <section class="theme-text studio-shell relative grid lg:grid-cols-[392px_minmax(0,1fr)] gap-6 xl:gap-7">
    <!-- LEFT: controls — never locked. 生成 fires an independent task each click,
         so several generations can run at once (concurrent). -->
    <div class="studio-panel card relative p-5 md:p-6 space-y-4 lg:sticky lg:top-6 lg:flex lg:max-h-[calc(100vh-3rem)] lg:flex-col self-start overflow-hidden">
      <div class="studio-head">
        <div class="flex items-center gap-2.5">
          <span class="studio-mark"><Icon name="spark" class="w-3.5 h-3.5" /></span>
          <div>
            <div class="text-[15px] font-extrabold tracking-tight text-slate-950">创作工作台</div>
            <div class="text-[11px] text-slate-400 mt-0.5">描述画面，微调参数，立即生成</div>
          </div>
        </div>
        <div class="balance-pill" title="当前余额">
          <Icon name="wallet" class="w-3.5 h-3.5" />
          <span>{{ creditsLabel }}</span>
        </div>
      </div>

      <!-- mode switch -->
      <div class="mode-switch studio-segment grid grid-cols-2 gap-1.5 p-1.5 rounded-2xl">
        <button @click="setMode('image')" type="button"
                class="segment-btn rounded-xl py-2 text-sm font-semibold transition-all disabled:cursor-not-allowed"
                :class="mode === 'image' ? 'mode-on' : 'text-slate-500 hover:text-slate-800'">
          <Icon name="files" class="w-4 h-4 inline -mt-0.5" /> 生图
        </button>
        <button @click="setMode('video')" type="button"
                class="segment-btn rounded-xl py-2 text-sm font-semibold transition-all disabled:cursor-not-allowed"
                :class="mode === 'video' ? 'mode-on' : 'text-slate-500 hover:text-slate-800'">
          <Icon name="video" class="w-4 h-4 inline -mt-0.5" /> 生视频
        </button>
      </div>

      <div class="studio-controls space-y-3 lg:min-h-0 lg:flex-1 lg:overflow-y-auto lg:pr-1">
        <!-- model -->
        <div>
          <label class="studio-label">模型</label>
          <SelectMenu v-if="models.length" :model-value="modelId" @update:model-value="selectModel"
                      :options="modelOptions" placeholder="选择模型" mono />
          <div v-else class="rounded-lg border border-dashed border-slate-200 px-3 py-4 text-xs text-slate-400 text-center">
            还没有可用的{{ mode === 'video' ? '视频' : '图像' }}模型 ·
            <router-link to="/admin/models" class="text-slate-700 underline">去添加</router-link>
          </div>
        </div>

        <!-- prompt -->
        <div>
          <div class="flex items-center justify-between mb-1.5">
            <label class="studio-label !mb-0">提示词</label>
            <div class="flex items-center gap-2">
              <button v-if="prompt.trim()" type="button" @click="prompt = ''"
                      class="text-[11px] font-medium text-slate-400 hover:text-violet-600 transition-colors">
                清空
              </button>
              <span class="rounded-full bg-violet-50 px-2 py-0.5 text-[10px] font-semibold tabular-nums text-violet-500">{{ prompt.length }}</span>
            </div>
          </div>
          <div class="prompt-shell">
            <textarea v-model="prompt" rows="4" @keydown="onPromptKeydown"
                      class="field prompt-input resize-none disabled:opacity-60 disabled:cursor-not-allowed"
                      placeholder="描述想要的画面…如：黄昏时分,金色麦田里奔跑的金毛猎犬,电影感（Ctrl/⌘+Enter 生成）"></textarea>
          </div>
        </div>

        <!-- ratio + res + duration. Single-option controls are hidden — the
             value is still set from the model's defaults and sent to the API,
             so the user doesn't have to acknowledge a choice they don't have. -->
        <div v-if="ratios.length > 0 && showRatio">
          <label class="studio-label">比例</label>
          <div class="flex flex-wrap gap-1.5">
            <button v-for="r in ratios" :key="r" type="button" @click="ratio = r"
                    class="studio-chip ratio-chip inline-flex items-center gap-2 rounded-xl px-3 py-1.5 text-xs font-semibold transition-all disabled:opacity-50 disabled:cursor-not-allowed"
                    :class="ratio === r ? 'chip-on' : ''">
              <span class="ratio-glyph" :style="ratioStyle(r)" aria-hidden="true"></span>
              <span>{{ r }}</span>
            </button>
          </div>
        </div>

        <div v-if="resolutions.length > 0">
          <label class="studio-label">{{ mode === 'video' ? '分辨率' : '画质' }}</label>
          <div class="flex flex-wrap gap-1.5">
            <button v-for="r in resolutions" :key="r" type="button" @click="resolution = r"
                    class="studio-chip rounded-xl px-3 py-1.5 text-xs font-semibold transition-all disabled:opacity-50 disabled:cursor-not-allowed"
                    :class="resolution === r ? 'chip-on' : ''">
              {{ r }}
            </button>
          </div>
        </div>

        <!-- 去AI特征 (image only): opt-in post-processing with a per-tier surcharge -->
        <div v-if="mode === 'image' && deaiEnabled" class="flex items-center justify-between">
          <label class="text-xs font-medium text-slate-500">
            去AI特征
            <span class="text-slate-400 font-normal">(+{{ deaiSurcharge }} 积分)</span>
          </label>
          <button type="button" role="switch" :aria-checked="deai" @click="deai = !deai"
                  class="relative inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors"
                  :class="deai ? 'chip-on' : 'bg-slate-200'">
            <span class="inline-block h-4 w-4 transform rounded-full bg-white shadow transition-transform"
                  :class="deai ? 'translate-x-[18px]' : 'translate-x-0.5'"></span>
          </button>
        </div>

        <!-- 连续时长（range 规格）滑杆 -->
        <div v-if="durIsRange && secsRange">
          <div class="flex items-center justify-between mb-2">
            <label class="studio-label !mb-0" for="dur-range-input">时长</label>
            <span class="dur-value">{{ secs }}<span class="text-[11px] font-semibold opacity-75 ml-0.5">秒</span></span>
          </div>
          <input id="dur-range-input" type="range" v-model.number="secs" :min="secsRange.min" :max="secsRange.max" step="1"
                 class="dur-slider" :style="{ '--pct': ((secs - secsRange.min) / Math.max(1, secsRange.max - secsRange.min)) * 100 + '%' }"
                 :aria-valuetext="secs + '秒'" />
          <div class="flex justify-between text-[11px] text-[var(--fg-3)] tabular-nums mt-1.5"><span>{{ secsRange.min }}s</span><span>{{ secsRange.max }}s</span></div>
        </div>
        <div v-if="mode === 'video' && durations.length > 0 && !durIsRange">
          <label class="studio-label">时长</label>
          <div class="flex flex-wrap gap-1.5">
            <button v-for="d in durations" :key="d" type="button" @click="duration = d"
                    class="studio-chip rounded-xl px-3 py-1.5 text-xs font-semibold transition-all disabled:opacity-50 disabled:cursor-not-allowed"
                    :class="duration === d ? 'chip-on' : ''">
              {{ d }}
            </button>
          </div>
        </div>

        <!-- reference images -->
        <div v-if="maxRefs > 0">
          <div class="flex items-center justify-between gap-2 mb-1.5">
            <label class="studio-label !mb-0">
              {{ refMode === 'frame' && mode === 'video' ? '首尾帧' : '参考图' }}
              <span class="text-slate-400 font-normal">
                (最多 {{ maxRefs }} 张{{ supportsMediaRefs && refMode !== 'frame' && mode === 'video' ? ` · ${refKindsLabel}` : '' }}{{ refMode === 'frame' && mode === 'video' ? (maxRefs >= 2 ? ' · 首帧/末帧' : ' · 首帧') : '' }} · ≤20MB)
              </span>
              <span v-if="refsRequired" class="text-rose-500">*</span>
            </label>
            <button v-if="refImages.length" type="button" @click="clearRefs"
                    class="text-[11px] font-medium text-slate-400 hover:text-rose-500 transition-colors shrink-0">
              清空
            </button>
          </div>
          <!-- 参考图 / 首尾帧 分段切换 — 仅两种模式都支持时显示，单独一行 -->
          <div v-if="supportsBoth" class="inline-flex p-0.5 mb-2 rounded-lg bg-slate-100 gap-0.5">
            <button v-for="opt in [{ v: 'asset', label: '参考图' }, { v: 'frame', label: '首尾帧' }]" :key="opt.v"
                    type="button" @click="if ((refMode === 'frame' ? 'frame' : 'asset') !== opt.v) { refMode = opt.v; clearRefs() }"
                    class="rounded-md px-3 py-1 text-[11px] font-medium transition-colors"
                    :class="(refMode === 'frame' ? 'frame' : 'asset') === opt.v ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-700'">
              {{ opt.label }}
            </button>
          </div>
          <div class="flex gap-2 flex-wrap items-start rounded-lg transition-colors"
               :class="dragOver ? 'ring-2 ring-violet-400 ring-offset-2 bg-violet-50/60' : ''"
               @drop="onDrop" @dragover="onDragOver" @dragleave="onDragLeave">
            <div v-for="(img, i) in tileRefs" :key="img.mediaUrl || img.url || img.name + i"
                 class="relative w-20 h-20 rounded-lg overflow-hidden border border-slate-200 bg-slate-50 transition-all">
              <!-- 图片预览 -->
              <img v-if="!img.fileType || img.fileType === 'image'" :src="img.thumb || img.dataUrl || img.url" class="w-full h-full object-cover" />
              <!-- 视频预览：首帧缩略图 + "视频"角标，无缩略图时退回图标 -->
              <template v-else-if="img.fileType === 'video'">
                <img v-if="img.thumb" :src="img.thumb" class="w-full h-full object-cover" />
                <div v-else class="w-full h-full grid place-items-center bg-slate-800 text-white">
                  <Icon name="video" class="w-6 h-6 opacity-80" />
                </div>
                <span class="absolute top-1 left-1 rounded bg-slate-900/70 text-white text-[9px] px-1 py-0.5">
                  视频
                </span>
              </template>
              <button type="button" @click="removeRef(img)"
                      class="absolute top-1 right-1 w-5 h-5 rounded-full bg-slate-900/70 text-white hover:bg-rose-500 grid place-items-center disabled:opacity-40 disabled:cursor-not-allowed">
                <Icon name="close" class="w-3 h-3" />
              </button>
              <div v-if="refMode === 'frame' && mode === 'video' && maxRefs >= 2"
                   class="absolute bottom-0 inset-x-0 text-[10px] text-white bg-slate-900/60 text-center py-0.5">
                {{ i === 0 ? '首帧' : (i === 1 ? '末帧' : '') }}
              </div>
            </div>
            <button v-if="refImages.length < maxRefs" type="button" @click="openPicker"
                    class="upload-tile w-20 h-20 rounded-xl border-2 border-dashed border-slate-200 text-slate-400 hover:text-violet-600 hover:bg-violet-50/60 hover:border-violet-300 grid place-items-center transition-all disabled:opacity-40 disabled:cursor-not-allowed"
                    :title="dragOver ? '松开以添加' : '点击或拖拽图片到此'">
              <Icon :name="dragOver ? 'download' : 'plus'" class="w-5 h-5" />
            </button>
          </div>
          <!-- 音频：单独一行可播放条 -->
          <div v-if="audioRefs.length" class="mt-2 space-y-1.5">
            <div v-for="a in audioRefs" :key="a.mediaUrl"
                 class="flex items-center gap-2 rounded-lg border border-slate-200 bg-slate-50 px-2.5 py-1.5">
              <button type="button" @click="toggleAudio(a)" :title="playingAudio === a ? '暂停' : '播放'"
                      class="w-7 h-7 shrink-0 rounded-full grid place-items-center transition-colors"
                      :class="playingAudio === a ? 'chip-on' : 'bg-slate-200 text-slate-600 hover:bg-slate-300'">
                <Icon :name="playingAudio === a ? 'pause' : 'play'" class="w-3 h-3" />
              </button>
              <Icon name="music" class="w-3.5 h-3.5 shrink-0 text-slate-400" />
              <span class="flex-1 min-w-0 truncate text-xs text-slate-600">{{ a.name }}</span>
              <span v-if="fmtDur(a.duration)" class="text-[10px] tabular-nums text-slate-400 shrink-0">{{ fmtDur(a.duration) }}</span>
              <button type="button" @click="removeRef(a)" title="移除"
                      class="w-5 h-5 shrink-0 rounded-full text-slate-400 hover:text-rose-500 grid place-items-center">
                <Icon name="close" class="w-3 h-3" />
              </button>
            </div>
          </div>
          <input ref="fileInput" type="file" :accept="fileAccept" multiple class="hidden" @change="onFiles" />
        </div>

        <!-- 生图张数 1–4 (image only) — each is a separate concurrent generation. -->
        <div v-if="mode === 'image'">
          <label class="studio-label">张数</label>
          <div class="flex gap-1.5">
            <button v-for="n in [1, 2, 3, 4]" :key="n" type="button" @click="count = n"
                    class="studio-chip flex-1 rounded-xl py-1.5 text-xs font-semibold transition-all"
                    :class="count === n ? 'chip-on' : ''">
              {{ n }}
            </button>
          </div>
        </div>
      </div>

      <button @click="run" :disabled="!models.length || price == null || !canAfford"
              class="btn-primary generate-btn w-full !py-3 flex items-center justify-center gap-2 leading-none">
        <Icon name="spark" class="w-4 h-4 shrink-0" />
        <span class="leading-none">生成<span v-if="batchCount > 1"> {{ batchCount }} 张</span></span>
        <span v-if="price != null" class="generate-cost text-xs tabular-nums leading-none">{{ batchCount > 1 ? pointsLabel(price * batchCount) : priceLabel }}</span>
        <span v-if="price != null && !canAfford" class="text-xs text-rose-200 leading-none">积分不足</span>
      </button>

      <div v-if="price != null && !canAfford" class="flex items-center justify-between text-xs px-1">
        <span class="text-rose-500">当前余额 {{ creditsLabel }}，还差 {{ pointsLabel(price * batchCount - credits) }}</span>
        <router-link to="/settings" class="font-bold text-violet-600 hover:underline">去充值 →</router-link>
      </div>

      <!-- Validation / upload errors (model/prompt/ref/price/credits/oversized
           image). The `error` ref had no render target before, so these messages
           were silently swallowed. -->
      <p v-if="error" class="text-xs text-rose-500 break-all">{{ error }}</p>

    </div>

    <!-- RIGHT: 大图预览 + 缩略图条(最近 5 张)。点缩略图/箭头/键盘 ←→ 切换焦点;
         大图点击仍开 Lightbox,小图 hover 保留下载/参考/删除操作。 -->
    <div class="min-w-0">
      <template v-if="displayItems.length">
        <div class="stage-bar">
          <div class="flex items-center gap-2.5">
            <span class="stage-bar-dot"></span>
            <span class="stage-bar-title">作品预览</span>
            <span class="stage-count tabular-nums">{{ focusIdx + 1 }} / {{ displayItems.length }}</span>
          </div>
          <div v-if="focused && focused.status === 'done' && focused.url" class="flex items-center gap-1.5 flex-wrap">
            <button v-if="focused.kind !== 'video'" type="button" class="stage-act" @click="copyImage(focused.url)" title="复制图片">
              <Icon name="copy" class="w-3.5 h-3.5" /> 复制图
            </button>
            <button v-if="focused.kind === 'video' ? (refMode === 'frame' && maxRefs > 0) : (maxRefs > 0)"
                    type="button" class="stage-act"
                    @click="focused.kind === 'video' ? useVideoFrame(focused) : useAsRef(focused)"
                    :title="focused.kind === 'video' ? '把末帧设为首帧' : '加入参考图'">
              <Icon name="plus" class="w-3.5 h-3.5" /> {{ focused.kind === 'video' ? '末帧作首帧' : '作参考图' }}
            </button>
            <button v-if="focused.prompt" type="button" class="stage-act" @click="copyPrompt(focused)" title="复制提示词">
              <Icon name="copy" class="w-3.5 h-3.5" /> 提示词
            </button>
            <a :href="focused.url" :download="(focused.url || '').split('/').pop()" class="stage-act" title="下载">
              <Icon name="download" class="w-3.5 h-3.5" /> 下载
            </a>
            <button v-if="focused.kind !== 'video'" type="button" class="stage-act" @click="lightbox = focused" title="放大查看">
              <Icon name="image" class="w-3.5 h-3.5" /> 放大
            </button>
            <button type="button" class="stage-act stage-act--danger" @click="deleteItem(focused)" title="删除作品">
              <Icon name="trash" class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>

        <!-- 大图预览区:黑底 contain,各种比例不裁切 -->
        <div class="group/stage stage-frame relative rounded-[24px] overflow-hidden bg-[#08060f] aspect-video">
          <template v-if="focused">
            <!-- done: image / video -->
            <template v-if="focused.status === 'done' && focused.url">
              <!-- 环境光 backdrop:同图缩略图放大模糊,填满黑边 -->
              <img :key="'amb-' + focused.id" :src="serverThumb(focused.url)" alt="" aria-hidden="true"
                   class="absolute inset-0 w-full h-full object-cover scale-[1.45] blur-[42px] brightness-[.45] saturate-[1.5] pointer-events-none select-none" />
              <video v-if="focused.kind === 'video'" :key="focused.id" :src="focused.url" controls muted loop
                     class="absolute inset-0 w-full h-full object-contain z-[1] stage-in"></video>
              <img v-else :key="focused.id" :src="focused.url" alt="" @click="lightbox = focused" title="点击放大"
                   class="absolute inset-0 w-full h-full object-contain z-[1] cursor-zoom-in stage-in" />
              <span v-if="focused.kind === 'video'"
                    class="absolute top-2.5 left-2.5 rounded-full bg-black/35 backdrop-blur-md ring-1 ring-white/15 text-[#fafafa] text-[10px] px-2.5 py-1 pointer-events-none z-[2]">
                视频
              </span>
            </template>
            <!-- pending / running -->
            <div v-else-if="focused.status === 'pending' || focused.status === 'running'"
                 class="absolute inset-0 grid place-items-center text-slate-400 text-xs px-6 text-center">
              <div class="flex flex-col items-center gap-2">
                <span class="w-10 h-10 rounded-xl bg-white/10 grid place-items-center animate-pulse"><Icon name="spark" class="w-4 h-4" /></span>
                {{ focused.kind === 'video' ? '生成视频中…' : '生成中…' }}
                <span class="text-[10px] text-slate-400/80 line-clamp-1 max-w-full">{{ focused.prompt }}</span>
              </div>
            </div>
            <!-- failed -->
            <div v-else class="absolute inset-0 grid place-items-center text-rose-500 text-xs px-6 text-center">
              <div>
                <Icon name="close" class="w-6 h-6 mx-auto mb-1 opacity-60" />
                <div>生成失败</div>
                <div v-if="focused.error" class="text-[10px] text-rose-400 line-clamp-2 mt-1">{{ focused.error }}</div>
              </div>
            </div>
            <!-- 图内信息层:底部渐变 + prompt/参数(仅完成态) -->
            <template v-if="focused.status === 'done' && focused.url">
              <div class="absolute inset-x-0 bottom-0 h-1/2 bg-gradient-to-t from-black/80 via-black/25 to-transparent pointer-events-none z-[2]"></div>
              <div class="absolute inset-x-0 bottom-0 p-4 z-[2] pointer-events-none">
                <div class="text-[13.5px] leading-snug font-semibold text-[#fafafa] line-clamp-2 [text-shadow:0_1px_4px_rgb(0_0_0/0.55)]"
                     :class="focused.prompt ? 'pointer-events-auto cursor-pointer' : ''"
                     :title="focused.prompt ? '点击复制提示词' : ''"
                     @click.stop="copyPrompt(focused)">{{ focused.prompt }}</div>
                <div class="text-[10px] mt-1.5 tracking-[0.14em] text-[#d4d4d8] truncate [text-shadow:0_1px_3px_rgb(0_0_0/0.6)]">
                  {{ focused.model }}<span v-if="focused.deai"> · 去AI</span><span v-if="focused.ratio"> · {{ focused.ratio }}</span><span v-if="focused.resolution"> · {{ focused.resolution }}</span><span v-if="focused.elapsed_ms"> · {{ (focused.elapsed_ms / 1000).toFixed(1) }}s</span>
                </div>
              </div>
            </template>

            <!-- 左右切换:hover 显现 -->
            <template v-if="displayItems.length > 1">
              <button type="button" @click="focusStep(-1)" :disabled="focusIdx <= 0" title="上一张"
                      class="absolute left-3 top-1/2 -translate-y-1/2 z-[3] w-10 h-10 rounded-full bg-black/30 backdrop-blur-md ring-1 ring-white/20 text-[#fafafa] grid place-items-center
                             opacity-50 group-hover/stage:opacity-100 transition-all duration-200 hover:bg-black/55 hover:scale-105 active:scale-95 disabled:!opacity-0">
                <Icon name="back" class="w-4 h-4" />
              </button>
              <button type="button" @click="focusStep(1)" :disabled="focusIdx >= displayItems.length - 1" title="下一张"
                      class="absolute right-3 top-1/2 -translate-y-1/2 z-[3] w-10 h-10 rounded-full bg-black/30 backdrop-blur-md ring-1 ring-white/20 text-[#fafafa] grid place-items-center
                             opacity-50 group-hover/stage:opacity-100 transition-all duration-200 hover:bg-black/55 hover:scale-105 active:scale-95 disabled:!opacity-0">
                <Icon name="back" class="w-4 h-4 rotate-180" />
              </button>
            </template>
          </template>
        </div>

        <!-- 缩略图条:固定 5 个一屏,无滚动条,焦点高亮 -->
        <div class="grid grid-cols-3 sm:grid-cols-5 gap-3 mt-5 px-0.5">
          <div v-for="(item, i) in displayItems" :key="item.id" @click="focusIdx = i"
               class="thumb-card group relative min-w-0 aspect-[4/3] rounded-xl overflow-hidden bg-slate-100 cursor-pointer transition-all duration-200 hover:-translate-y-0.5 hover:shadow-md"
               :class="i === focusIdx ? 'thumb-on opacity-100' : 'opacity-60 hover:opacity-100'">
            <template v-if="item.status === 'done' && item.url">
              <div v-if="item.kind === 'video' && !thumbFail[item.id]"
                   :style="{ backgroundImage: `url(${item.url}.thumb.jpg)` }"
                   class="absolute inset-0 w-full h-full bg-cover bg-center">
                <img :src="item.url + '.thumb.jpg'" class="hidden" @error="thumbFail[item.id] = true" />
              </div>
              <video v-else-if="item.kind === 'video'" :src="item.url" muted preload="metadata"
                     class="absolute inset-0 w-full h-full object-cover" />
              <div v-else :style="{ backgroundImage: `url(${item.url}.thumb.jpg)` }"
                   class="absolute inset-0 w-full h-full bg-cover bg-center"></div>
              <span v-if="item.kind === 'video'"
                    class="absolute top-1 left-1 rounded bg-black/55 text-[#fafafa] text-[8px] px-1 py-px pointer-events-none">视频</span>
              <!-- hover 迷你操作 -->
              <div class="absolute inset-x-0 bottom-0 flex justify-center gap-1 pb-1.5 pt-4 bg-gradient-to-t from-black/60 to-transparent
                          opacity-0 group-hover:opacity-100 transition-opacity" @click.stop>
                <button v-if="item.kind !== 'video'" @click.stop.prevent="copyImage(item.url)" title="复制图片"
                        class="thumb-action w-5 h-5 rounded-lg backdrop-blur-md grid place-items-center">
                  <Icon name="copy" class="w-2.5 h-2.5" />
                </button>
                <a :href="item.url" :download="(item.url || '').split('/').pop()" @click.stop title="下载"
                   class="thumb-action w-5 h-5 rounded-lg backdrop-blur-md grid place-items-center">
                  <Icon name="download" class="w-2.5 h-2.5" />
                </a>
                <button v-if="item.kind === 'video' ? (refMode === 'frame' && maxRefs > 0) : (maxRefs > 0)"
                        @click.stop="item.kind === 'video' ? useVideoFrame(item) : useAsRef(item)"
                        :title="item.kind === 'video' ? '把末帧设为首帧' : '作为参考图'"
                        class="thumb-action w-5 h-5 rounded-lg backdrop-blur-md grid place-items-center">
                  <Icon name="plus" class="w-2.5 h-2.5" />
                </button>
                <button @click.stop.prevent="deleteItem(item)" title="删除"
                        class="thumb-action thumb-action-danger w-5 h-5 rounded-lg backdrop-blur-md grid place-items-center">
                  <Icon name="trash" class="w-2.5 h-2.5" />
                </button>
              </div>
            </template>
            <!-- pending / running -->
            <div v-else-if="item.status === 'pending' || item.status === 'running'"
                 class="absolute inset-0 grid place-items-center">
              <span class="w-5 h-5 rounded-md bg-white grid place-items-center animate-pulse shadow-sm"><Icon name="spark" class="w-2.5 h-2.5 text-slate-400" /></span>
            </div>
            <!-- failed -->
            <div v-else class="absolute inset-0 grid place-items-center bg-rose-50">
              <Icon name="close" class="w-4 h-4 text-rose-400" />
            </div>
          </div>
          <div v-for="n in Math.max(0, 5 - displayItems.length)" :key="'empty-thumb-' + n" aria-hidden="true"
               class="thumb-empty hidden sm:grid aspect-[4/3] rounded-xl place-items-center">
            <Icon name="image" class="w-4 h-4" />
          </div>
        </div>
      </template>

      <template v-else>
        <div class="empty-stage relative aspect-video min-h-[430px] lg:min-h-0 overflow-hidden rounded-[28px]">
          <div class="empty-aurora empty-aurora-a"></div>
          <div class="empty-aurora empty-aurora-b"></div>
          <div class="empty-aurora empty-aurora-c"></div>
          <div class="relative z-10 flex h-full flex-col items-center justify-center px-6 py-10 text-center">
            <div class="empty-icon"><Icon name="spark" class="w-5 h-5" /></div>
            <div class="empty-kicker">AI STUDIO</div>
            <h2 class="empty-title mt-2 text-2xl md:text-[28px] font-extrabold tracking-tight">第一张作品，从一句描述开始</h2>
            <p class="empty-subcopy mt-2 max-w-xl text-sm leading-6">
              在左侧输入画面、风格、光线和构图细节；也可以先点一个灵感，改写成你的创意。
            </p>
            <div class="mt-7 grid w-full max-w-3xl gap-2.5 sm:grid-cols-3">
              <button v-for="idea in promptIdeas" :key="idea" type="button" @click="usePromptIdea(idea)"
                      class="idea-card group/idea">
                <span class="line-clamp-2">{{ idea }}</span>
                <Icon name="arrow" class="h-3.5 w-3.5 shrink-0 transition-transform group-hover/idea:translate-x-0.5" />
              </button>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- Lightbox — shared component, consistent with 图片管理 / 日志 -->
    <MediaLightbox
      v-if="lightbox"
      :src="lightbox.url"
      :kind="lightbox.kind"
      :prompt="lightbox.prompt"
      :meta="[lightbox.model, lightbox.ratio, lightbox.resolution, (lightbox.kind === 'video' ? lightbox.duration : '')].filter(Boolean).join(' · ')"
      :download-name="(lightbox.url || '').split('/').pop()"
      @close="lightbox = null" />

    <!-- Toast -->
    <transition name="fade">
      <div v-if="toast"
           class="fixed bottom-6 left-1/2 -translate-x-1/2 z-[60] bg-slate-900 text-white text-xs px-4 py-2 rounded-lg shadow-lg">
        {{ toast }}
      </div>
    </transition>
  </section>
</template>

<style scoped>
@keyframes stage-in { from { opacity: 0; transform: scale(0.985); } to { opacity: 1; transform: none; } }
@keyframes float-soft {
  0%, 100% { transform: translate3d(0, 0, 0) scale(1); }
  50% { transform: translate3d(12px, -14px, 0) scale(1.05); }
}
.stage-in { animation: stage-in 0.35s ease both; }
.fade-enter-active, .fade-leave-active { transition: opacity 0.15s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }

.studio-panel.card {
  border-radius: 22px;
  border: 1px solid rgb(255 255 255 / 0.78);
  background:
    radial-gradient(28rem 16rem at 100% 0%, rgb(124 58 237 / 0.075), transparent 58%),
    linear-gradient(180deg, rgb(255 255 255 / 0.96), rgb(255 255 255 / 0.9));
  box-shadow:
    0 1px 2px rgb(24 24 27 / 0.04),
    0 24px 64px -34px rgb(76 29 149 / 0.26),
    inset 0 1px 0 rgb(255 255 255 / 0.9);
}
.studio-panel::before {
  content: "";
  position: absolute;
  width: 180px;
  height: 180px;
  right: -92px;
  top: -92px;
  border-radius: 999px;
  background: radial-gradient(circle, rgb(139 92 246 / 0.16), transparent 68%);
  pointer-events: none;
}
.studio-panel > * { position: relative; z-index: 1; }

.studio-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding-bottom: 10px;
  border-bottom: 1px solid rgb(24 24 27 / 0.065);
}
.studio-mark {
  width: 32px;
  height: 32px;
  flex: none;
  display: grid;
  place-items: center;
  border-radius: 12px;
  color: #fff;
  background: linear-gradient(145deg, #a78bfa, #7c3aed 58%, #5b21b6);
  box-shadow: 0 8px 20px -8px rgb(124 58 237 / 0.68), inset 0 1px 0 rgb(255 255 255 / 0.28);
}
.balance-pill {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 28px;
  padding: 0 10px;
  border-radius: 999px;
  color: #6d28d9;
  background: rgb(124 58 237 / 0.075);
  border: 1px solid rgb(124 58 237 / 0.12);
  font-size: 11px;
  font-weight: 750;
  font-variant-numeric: tabular-nums;
}

.studio-label {
  display: block;
  margin-bottom: 7px;
  color: rgb(63 63 70 / 0.78);
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.01em;
}
.studio-controls {
  overscroll-behavior: contain;
  scrollbar-width: thin;
  scrollbar-color: rgb(124 58 237 / 0.18) transparent;
}
.studio-controls::-webkit-scrollbar { width: 6px; }
.studio-controls::-webkit-scrollbar-track { background: transparent; }
.studio-controls::-webkit-scrollbar-thumb {
  border-radius: 999px;
  background: rgb(124 58 237 / 0.18);
}

.studio-segment {
  background: linear-gradient(180deg, #ececf1, #e7e7ee) !important;
  border: 1px solid rgb(24 24 27 / 0.065);
  box-shadow: inset 0 1px 3px rgb(24 24 27 / 0.07);
}
.segment-btn:not(.mode-on):hover { background: rgb(255 255 255 / 0.54); }
.studio-segment .mode-on {
  background: linear-gradient(140deg, #8b5cf6, #6d28d9) !important;
  color: #fff !important;
  box-shadow:
    0 8px 18px -8px rgb(124 58 237 / 0.65),
    inset 0 1px 0 rgb(255 255 255 / 0.22) !important;
}

.prompt-shell {
  border-radius: 15px;
  padding: 1px;
  background: linear-gradient(145deg, rgb(124 58 237 / 0.18), rgb(24 24 27 / 0.08) 42%, rgb(56 189 248 / 0.13));
  transition: box-shadow 0.16s ease, background 0.16s ease;
}
.prompt-shell:focus-within {
  background: linear-gradient(145deg, rgb(124 58 237 / 0.48), rgb(124 58 237 / 0.18) 48%, rgb(56 189 248 / 0.28));
  box-shadow: 0 0 0 4px rgb(124 58 237 / 0.09);
}
.prompt-input {
  min-height: 76px;
  border: 0 !important;
  border-radius: 14px !important;
  background: linear-gradient(180deg, #fff, #fcfcff) !important;
  box-shadow: inset 0 1px 2px rgb(24 24 27 / 0.035);
  line-height: 1.65;
}
.prompt-input:focus,
.prompt-input:focus-visible { box-shadow: inset 0 1px 2px rgb(24 24 27 / 0.035) !important; }

.studio-chip {
  color: rgb(63 63 70 / 0.78);
  background: linear-gradient(180deg, #f8f8fa, #f1f1f5);
  border: 1px solid rgb(24 24 27 / 0.07);
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.88), 0 1px 2px rgb(24 24 27 / 0.035);
}
.studio-chip:hover {
  color: #3f3f46;
  background: #fff;
  border-color: rgb(124 58 237 / 0.24);
  transform: translateY(-1px);
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.9), 0 5px 12px -8px rgb(76 29 149 / 0.24);
}
.studio-chip:active { transform: translateY(0) scale(0.98); }

.dur-value {
  display: inline-flex;
  align-items: baseline;
  padding: 2px 10px;
  border-radius: 999px;
  font-size: 13px;
  font-weight: 800;
  color: var(--accent-fg);
  background: var(--accent-soft);
  border: 1px solid rgb(124 58 237 / 0.16);
  font-variant-numeric: tabular-nums;
}
.dur-slider {
  -webkit-appearance: none;
  appearance: none;
  width: 100%;
  height: 6px;
  border-radius: 999px;
  background: linear-gradient(90deg, #8b5cf6, #7c3aed) 0 / var(--pct, 0%) 100% no-repeat, #e9e9ee;
  box-shadow: inset 0 1px 2px rgb(24 24 27 / 0.08);
  cursor: pointer;
  display: block;
}
.dur-slider::-webkit-slider-thumb {
  -webkit-appearance: none;
  appearance: none;
  width: 20px;
  height: 20px;
  border-radius: 999px;
  background: #7c3aed;
  border: 3px solid #fff;
  box-shadow: 0 2px 8px rgb(124 58 237 / 0.45), 0 0 0 1px rgb(124 58 237 / 0.25);
  transition: transform 0.15s ease, box-shadow 0.15s ease;
}
.dur-slider::-moz-range-thumb {
  width: 20px;
  height: 20px;
  border-radius: 999px;
  background: #7c3aed;
  border: 3px solid #fff;
  box-shadow: 0 2px 8px rgb(124 58 237 / 0.45), 0 0 0 1px rgb(124 58 237 / 0.25);
}
.dur-slider:hover::-webkit-slider-thumb { transform: scale(1.08); }
.dur-slider:focus-visible { outline: 2px solid var(--accent); outline-offset: 6px; }
.chip-on {
  border-color: transparent !important;
  box-shadow: 0 6px 16px -6px rgb(124 58 237 / 0.58), inset 0 1px 0 rgb(255 255 255 / 0.2) !important;
}
.ratio-glyph {
  flex: none;
  display: inline-block;
  border: 1.5px solid currentColor;
  border-radius: 3px;
  opacity: 0.62;
  box-shadow: inset 0 0 0 1px rgb(255 255 255 / 0.16);
}
.chip-on .ratio-glyph { opacity: 0.95; }

.upload-tile { border-radius: 14px; }
.upload-tile:hover { transform: translateY(-1px); box-shadow: 0 8px 18px -12px rgb(124 58 237 / 0.42); }

.generate-btn {
  position: relative;
  min-height: 48px;
  overflow: hidden;
  border-radius: 15px;
  letter-spacing: 0.01em;
}
.generate-btn::before {
  content: "";
  position: absolute;
  inset: 0;
  background: linear-gradient(105deg, transparent 15%, rgb(255 255 255 / 0.24) 46%, transparent 72%);
  transform: translateX(-115%);
  transition: transform 0.7s ease;
  pointer-events: none;
}
.generate-btn:hover:not(:disabled)::before { transform: translateX(115%); }
.generate-btn > * { position: relative; z-index: 1; }
.generate-cost {
  margin-left: 2px;
  padding: 4px 8px;
  border-radius: 999px;
  color: rgb(255 255 255 / 0.88);
  background: rgb(255 255 255 / 0.15);
  box-shadow: inset 0 0 0 1px rgb(255 255 255 / 0.12);
}
.generate-btn:disabled .generate-cost {
  color: rgb(63 63 70 / 0.56);
  background: rgb(24 24 27 / 0.055);
  box-shadow: none;
}
.generate-btn:disabled .text-rose-200 { color: rgb(225 29 72 / 0.72) !important; }

.stage-frame {
  isolation: isolate;
  border: 1px solid rgb(24 24 27 / 0.09);
  box-shadow:
    0 30px 80px -38px rgb(76 29 149 / 0.42),
    0 12px 34px -22px rgb(24 24 27 / 0.28);
}
.stage-frame::before {
  content: "";
  position: absolute;
  inset: 0;
  z-index: 4;
  border-radius: inherit;
  box-shadow:
    inset 0 0 0 1px rgb(255 255 255 / 0.1),
    inset 0 1px 0 rgb(255 255 255 / 0.14);
  pointer-events: none;
}
.thumb-card {
  border: 1px solid rgb(24 24 27 / 0.07);
  box-shadow: 0 1px 2px rgb(24 24 27 / 0.05), inset 0 0 0 1px rgb(255 255 255 / 0.18);
}
.thumb-on {
  box-shadow:
    0 0 0 2px #7c3aed,
    0 10px 24px -12px rgb(124 58 237 / 0.55),
    inset 0 0 0 1px rgb(255 255 255 / 0.2) !important;
}
.thumb-empty {
  border: 1px dashed rgb(124 58 237 / 0.16);
  color: rgb(124 58 237 / 0.24);
  background:
    radial-gradient(circle at center, rgb(124 58 237 / 0.055), transparent 62%),
    rgb(255 255 255 / 0.52);
}
.thumb-action {
  color: #fff;
  cursor: pointer;
  background: rgb(0 0 0 / 0.42);
  box-shadow: inset 0 0 0 1px rgb(255 255 255 / 0.14);
  transition: transform 0.15s ease, background 0.15s ease, box-shadow 0.15s ease;
}
.thumb-action:hover {
  transform: scale(1.12);
  background: rgb(124 58 237 / 0.94);
  box-shadow:
    inset 0 0 0 1px rgb(221 214 254 / 0.72),
    0 5px 16px rgb(124 58 237 / 0.38);
}
.thumb-action:active { transform: scale(0.95); }
.thumb-action:focus-visible { outline: 2px solid #c4b5fd; outline-offset: 1px; }
.thumb-action-danger:hover {
  background: rgb(225 29 72 / 0.94);
  box-shadow:
    inset 0 0 0 1px rgb(254 205 211 / 0.72),
    0 5px 16px rgb(225 29 72 / 0.36);
}

.empty-stage {
  isolation: isolate;
  border: 1px solid rgb(24 24 27 / 0.08);
  background:
    radial-gradient(circle at 24% 16%, rgb(124 58 237 / 0.42), transparent 34%),
    radial-gradient(circle at 78% 76%, rgb(56 189 248 / 0.24), transparent 35%),
    linear-gradient(135deg, #0d0a18, #18112e 52%, #080711);
  box-shadow:
    0 30px 80px -38px rgb(76 29 149 / 0.46),
    0 12px 34px -22px rgb(24 24 27 / 0.28);
}
.empty-stage::before {
  content: "";
  position: absolute;
  inset: 0;
  z-index: 1;
  opacity: 0.16;
  background-image:
    linear-gradient(rgb(255 255 255 / 0.11) 1px, transparent 1px),
    linear-gradient(90deg, rgb(255 255 255 / 0.11) 1px, transparent 1px);
  background-size: 44px 44px;
  mask-image: radial-gradient(circle at center, black, transparent 78%);
  pointer-events: none;
}
.empty-stage::after {
  content: "";
  position: absolute;
  inset: 0;
  z-index: 2;
  background: radial-gradient(ellipse at center, transparent 34%, rgb(0 0 0 / 0.28));
  pointer-events: none;
}
.empty-aurora {
  position: absolute;
  z-index: 1;
  width: 230px;
  height: 230px;
  border-radius: 999px;
  filter: blur(30px);
  opacity: 0.46;
  animation: float-soft 8s ease-in-out infinite;
  pointer-events: none;
}
.empty-aurora-a { left: -58px; top: -44px; background: #7c3aed; }
.empty-aurora-b { right: -66px; bottom: -58px; background: #0ea5e9; animation-delay: -2.5s; }
.empty-aurora-c { right: 18%; top: 8%; width: 150px; height: 150px; background: #f472b6; opacity: 0.28; animation-delay: -5s; }
.empty-icon {
  width: 52px;
  height: 52px;
  display: grid;
  place-items: center;
  border-radius: 18px;
  color: #fff;
  background: linear-gradient(145deg, #a78bfa, #7c3aed 58%, #5b21b6);
  box-shadow: 0 0 0 8px rgb(124 58 237 / 0.1), 0 18px 38px -14px rgb(124 58 237 / 0.78);
}
.empty-kicker {
  margin-top: 16px;
  color: #c4b5fd !important;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.32em;
}
.empty-title { color: #fff !important; }
.empty-subcopy { color: rgb(255 255 255 / 0.62) !important; }
.idea-card {
  min-height: 78px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 13px 14px;
  border-radius: 16px;
  border: 1px solid rgb(255 255 255 / 0.12);
  color: rgb(255 255 255 / 0.78);
  background: rgb(255 255 255 / 0.075);
  -webkit-backdrop-filter: blur(14px);
  backdrop-filter: blur(14px);
  font-size: 12px;
  line-height: 1.55;
  text-align: left;
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.08);
  transition: transform 0.16s ease, border-color 0.16s ease, background 0.16s ease, color 0.16s ease;
}
.idea-card:hover {
  transform: translateY(-2px);
  color: #fff;
  border-color: rgb(167 139 250 / 0.48);
  background: rgb(255 255 255 / 0.12);
}

@media (max-width: 640px) {
  .empty-stage { aspect-ratio: auto; min-height: 460px; }
  .empty-icon { width: 46px; height: 46px; border-radius: 16px; }
  .idea-card { min-height: 66px; }
}

/* Card captions sit on a dark gradient — keep them white even in light theme.
   The global `.theme-text` remap would otherwise darken them (it turns
   over-image whites dark for the marketing pages), making them unreadable here. */
.pg-cap { color: #fff !important; }
.pg-cap.cursor-pointer:hover { color: rgb(255 255 255 / 0.75) !important; }
.pg-cap-sub { color: rgb(255 255 255 / 0.62) !important; }

/* v3 控制台与画廊舞台精修 */
.studio-panel.card {
  border-radius: 20px;
  background: #fff;
  border-color: rgb(24 24 27 / 0.08);
  box-shadow: 0 1px 2px rgb(24 24 27 / 0.04), 0 24px 48px -32px rgb(76 29 149 / 0.22);
}
.studio-panel.card::before { display: none; }
.studio-panel.card::after {
  content: "";
  position: absolute;
  top: 0; left: 24px; right: 24px;
  height: 3px;
  border-radius: 0 0 4px 4px;
  background: linear-gradient(90deg, #8b5cf6, #7c3aed, #6d28d9);
}
.studio-head { padding-bottom: 14px; border-bottom-color: rgb(24 24 27 / 0.07); }
.studio-mark { width: 36px; height: 36px; border-radius: 11px; background: linear-gradient(135deg, #8b5cf6, #6d28d9); }
.studio-label { color: #52525b; font-size: 12px; font-weight: 700; letter-spacing: 0.02em; margin-bottom: 8px; }

.studio-chip {
  border-radius: 10px !important;
  color: #52525b;
  background: #f6f6f8;
  border: 1px solid rgb(24 24 27 / 0.065);
  box-shadow: none;
}
.studio-chip:hover {
  color: #18181b;
  background: #fff;
  border-color: rgb(124 58 237 / 0.36);
  transform: none;
  box-shadow: 0 0 0 3px rgb(124 58 237 / 0.06);
}
.chip-on {
  box-shadow: 0 6px 16px -6px rgb(124 58 237 / 0.6), inset 0 1px 0 rgb(255 255 255 / 0.22) !important;
}
.prompt-shell { background: rgb(124 58 237 / 0.16); border-radius: 15px; }
.prompt-shell:focus-within {
  background: linear-gradient(135deg, #8b5cf6, #7c3aed);
  box-shadow: 0 0 0 4px rgb(124 58 237 / 0.1);
}
.prompt-input { background: #fcfcfd !important; }

.generate-btn {
  min-height: 52px !important;
  border-radius: 14px !important;
  font-size: 15px;
  letter-spacing: 0.02em;
  box-shadow: 0 16px 30px -12px rgb(124 58 237 / 0.65), 0 4px 10px -4px rgb(124 58 237 / 0.3), inset 0 1px 0 rgb(255 255 255 / 0.26);
}
.generate-cost {
  background: rgb(255 255 255 / 0.19);
  box-shadow: inset 0 0 0 1px rgb(255 255 255 / 0.2);
  font-weight: 700;
  padding: 4px 10px;
}

.stage-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 12px;
  padding: 0 2px;
}
.stage-bar-title { font-size: 14px; font-weight: 800; color: var(--fg); letter-spacing: -0.01em; }
.stage-bar-dot { width: 8px; height: 8px; border-radius: 50%; background: #7c3aed; box-shadow: 0 0 0 3px rgb(124 58 237 / 0.14); margin-right: -3px; }
.stage-count {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 11px;
  font-weight: 600;
  color: var(--fg-3);
  background: #fff;
  border: 1px solid rgb(24 24 27 / 0.08);
  border-radius: 999px;
  padding: 2px 8px;
}
.stage-act {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 31px;
  padding: 0 11px;
  border-radius: 9px;
  background: #fff;
  border: 1px solid rgb(24 24 27 / 0.09);
  color: var(--fg-2);
  font-size: 12px;
  font-weight: 600;
  text-decoration: none;
  box-shadow: 0 1px 2px rgb(24 24 27 / 0.04);
  transition: color .15s ease, border-color .15s ease, background .15s ease;
}
.stage-act:hover { color: #6d28d9; border-color: rgb(124 58 237 / 0.35); background: #faf8ff; }
.stage-act--danger:hover { color: #dc2626; border-color: rgb(225 29 72 / 0.35); background: #fff1f2; }
@media (hover: none) {
  .thumb-card .opacity-0 { opacity: 1 !important; }
}

.stage-frame {
  box-shadow:
    0 0 0 5px #ffffff,
    0 0 0 6px rgb(24 24 27 / 0.08),
    0 32px 70px -30px rgb(76 29 149 / 0.34),
    0 12px 28px -18px rgb(24 24 27 / 0.2);
}
.stage-frame::before { display: none; }

</style>
