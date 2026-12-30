<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { api, jsonBody } from '../api'
import { sortResolutions } from '../utils/format'
import Icon from './Icon.vue'
import SelectMenu from './SelectMenu.vue'

const props = defineProps({
  // null → add mode; an object (managed-model record) → edit mode
  model: { type: Object, default: null },
})
const emit = defineEmits(['close', 'saved'])

const isEdit = computed(() => !!props.model)

const REF_MODE_LABEL = { none: '无', frame: '首帧/首尾帧', asset: '参考图模式' }

// provider=custom 的模型没有目录约束,档位由价格表本身决定——编辑时给出
// 完整候选面板(与 CustomModelModal 的 VID_RES/IMG_RES/DUR_OPTS 保持一致),
// 留空的档位 = 不支持。已存的自定义档(如 "540p"/"12s")也会并入显示。
const CUSTOM_IMG_RES = ['1K', '2K', '4K']
const CUSTOM_VID_RES = ['720p', '768p', '1080p', '2K', '4K']
const CUSTOM_DUR = ['5s', '6s', '8s', '10s', '15s']
const bySeconds = (a, b) => parseFloat(a) - parseFloat(b)

const catalog = ref([])
const loading = ref(true)
const selectedId = ref(props.model?.id || '')
const alias = ref(props.model?.alias || '')
const imagePrices = ref({})        // 普通价 { '1K': '', '2K': '', ... } keyed by resolutions
const imagePricesAgent = ref({})   // 代理价(留空 = 跟随普通价)
// 自定义视频模型的可选时长档（渠道导入模型的时长规格来自上游,不可改）。
const durPicks = ref([])
// Display weight — admin-set (NOT a catalog param): higher = higher up the
// dropdown / model list. Defaults to the stored value in edit mode, else 0.
const weight = ref(Number(props.model?.weight) || 0)
const error = ref('')
const saving = ref(false)

// The entry whose params drive the form: in edit mode it's the stored record,
// in add mode it's the catalog row for the picked id. All generation params are
// read straight off it — the admin never types them, only the price.
const entry = computed(() => {
  if (isEdit.value) return props.model
  return catalog.value.find((e) => e.id === selectedId.value) || null
})
const isVideo = computed(() => entry.value?.type === 'video')
const isCustom = computed(() => entry.value?.provider === 'custom')
// Display tiers in canonical ascending order (720p before 1080p; 1K<2K<4K)
// regardless of how the catalog/stored record happens to list them. For
// custom models the stored list is just the currently-priced subset — merge
// in the full palette so the admin can light up a new tier (e.g. 768p) by
// typing a price, or retire one by blanking it.
const resolutions = computed(() => {
  const stored = entry.value?.resolutions || []
  if (!isCustom.value) return sortResolutions(stored)
  const palette = isVideo.value ? CUSTOM_VID_RES : CUSTOM_IMG_RES
  return sortResolutions([...new Set([...palette, ...stored])])
})
// Read-only summary shows what's actually supported (stored list), not the
// offerable palette — for custom models the palette is just the input grid.
const storedResolutions = computed(() => sortResolutions(entry.value?.resolutions || []))
// 视频定价语义对齐 vivid：档位价 = 每秒价，实付 = 单价 × 时长秒数。
// 没有单独的时长价目表；时长只是参数规格（离散 options / 连续 range）。
const customDurOpts = computed(() =>
  [...new Set([...CUSTOM_DUR, ...(entry.value?.durations || [])])].sort(bySeconds))
function toggleDur(d) {
  durPicks.value = durPicks.value.includes(d)
    ? durPicks.value.filter((x) => x !== d)
    : [...durPicks.value, d].sort(bySeconds)
}

// Dropdown options: catalog rows not already in the managed store.
const addOptions = computed(() =>
  catalog.value
    .filter((e) => !e.added)
    .map((e) => ({ value: e.id, label: `${e.id}　·　${e.type === 'video' ? '视频' : (e.type === 'text' ? '文本' : '图像')}` }))
)

function resetPrices(e) {
  imagePrices.value = {}
  imagePricesAgent.value = {}
  durPicks.value = []
  if (!e) return
  for (const r of resolutions.value) { imagePrices.value[r] = ''; imagePricesAgent.value[r] = '' }
  if (e.type === 'video' && e.provider === 'custom') durPicks.value = [...(e.durations || [])]
}

// In add mode, switching the selected model rebuilds the price inputs to match
// that model's resolution / duration tiers.
watch(selectedId, () => { if (!isEdit.value) resetPrices(entry.value) })

onMounted(async () => {
  const r = await api('/catalog')
  catalog.value = r.data?.data || []
  loading.value = false
  if (isEdit.value) {
    const m = props.model
    // Resolution prices apply to both kinds — for video each is a per-second
    // rate. Agent prices are an optional overlay (blank = follows normal).
    // Iterate the DISPLAYED tier lists (for custom models that's the full
    // palette ∪ stored), so unpriced-but-offerable tiers get blank inputs.
    for (const r of resolutions.value) {
      imagePrices.value[r] = m.prices?.[r] ?? ''
      imagePricesAgent.value[r] = m.prices_agent?.[r] ?? ''
    }
    if (m.type === 'video' && m.provider === 'custom') durPicks.value = [...(m.durations || [])]
  }
})

async function save() {
  const e = entry.value
  if (!e) { error.value = '请选择模型'; return }
  error.value = ''

  // Collect sellable (>=1) numeric prices; blank or below-1 means the tier is not offered.
  const collect = (src, keys) => {
    const out = {}
    for (const k of keys) {
      const raw = String(src[k] ?? '').trim()
      if (raw === '') continue
      const n = Number(raw)
      if (!isNaN(n) && n >= 1) out[k] = n
    }
    return out
  }

  let payload
  if (e.type === 'video') {
    const prices = collect(imagePrices.value, resolutions.value)
    const prices_agent = collect(imagePricesAgent.value, resolutions.value)
    payload = {
      type: 'video',
      provider: e.provider,
      ratios: e.ratios || [],
      // catalog models keep their declared tier list; custom models' supported
      // tiers ARE the priced keys — a blanked price retires the tier.
      resolutions: isCustom.value ? sortResolutions(Object.keys(prices)) : (e.resolutions || []),
      prices,
      // 时长是参数规格不是价格维度：渠道模型随上游带入，自定义模型点选。
      durations: isCustom.value ? durPicks.value : (e.durations || []),
      // 清掉旧版逐时长价目表——视频统一按秒计价。
      duration_prices: {},
      prices_agent,
      duration_prices_agent: {},
      alias: alias.value.trim(),
      max_reference_images: e.max_reference_images || 0,
      max_reference_videos: e.max_reference_videos || 0,
      max_reference_audios: e.max_reference_audios || 0,
      reference_mode: e.reference_mode || 'none',
      weight: Number(weight.value) || 0,
    }
  } else {
    const prices = collect(imagePrices.value, resolutions.value)
    const prices_agent = collect(imagePricesAgent.value, resolutions.value)
    payload = {
      type: e.type,
      provider: e.provider,
      ratios: e.ratios || [],
      // Capability tiers stay intact when some tiers are unpriced. Only legacy
      // custom models still derive their capability list from priced keys.
      resolutions: isCustom.value ? sortResolutions(Object.keys(prices)) : (e.resolutions || []),
      prices,
      prices_agent,
      image_to_image: !!e.image_to_image,
      alias: alias.value.trim(),
      // 多参考图:把目录定义的张数(gpt=3/seedream=6/flux=4 …)写进模型,
      // 否则后端仍按旧值(默认 1)限制。
      max_reference_images: e.max_reference_images || 0,
      reference_mode: e.reference_mode || 'none',
      weight: Number(weight.value) || 0,
    }
  }

  saving.value = true
  const r = isEdit.value
    ? await api(`/managed-models/${encodeURIComponent(e.id)}`, jsonBody('PATCH', payload))
    : await api('/managed-models', jsonBody('POST', { id: e.id, ...payload }))
  saving.value = false
  if (r.ok) emit('saved')
  else error.value = r.data?.detail || `保存失败 (${r.status})`
}
</script>

<template>
  <!-- v5 右侧滑出抽屉：编辑模型时保留左侧列表上下文 -->
  <div class="fixed inset-0 z-50 bg-black/35 backdrop-blur-[2px] flex justify-end"
       @click.self="emit('close')">
    <div class="w-full max-w-[480px] h-full bg-white border-l border-[#e7e7e9] shadow-2xl flex flex-col drawer-in">
      <div class="px-5 py-4 border-b border-[#e7e7e9] flex items-center justify-between shrink-0">
        <div>
          <h2 class="text-[15px] font-extrabold text-[#111113]">{{ isEdit ? '编辑模型 · ' + (entry?.id || '') : '新增模型' }}</h2>
          <p class="text-[11px] text-[#8d8d94] mt-0.5">保存后画图台与 API 接口立即生效</p>
        </div>
        <button @click="emit('close')" class="w-8 h-8 rounded-lg grid place-items-center text-[var(--fg-3)] hover:bg-[#f1f1f2] hover:text-[#111113] transition-colors">
          <Icon name="close" class="w-4 h-4" />
        </button>
      </div>

      <div class="p-5 space-y-4 flex-1 overflow-y-auto">
        <div v-if="loading" class="text-center text-sm text-[var(--fg-3)] py-8">加载支持的模型…</div>

        <template v-else>
          <!-- model id: dropdown when adding, fixed label when editing -->
          <div>
            <label class="lbl">模型</label>
            <SelectMenu v-if="!isEdit" v-model="selectedId" :options="addOptions"
                        placeholder="选择一个支持的模型" />
            <div v-else class="field font-mono !cursor-default bg-[#f7f7f9]">{{ entry?.id }}</div>
            <p v-if="!isEdit && !addOptions.length" class="text-[11px] text-amber-600 mt-1.5">
              模型经「渠道管理 → 拉取上游模型」导入。
            </p>
          </div>

          <div>
            <label class="lbl">别名</label>
            <input v-model="alias" class="field font-mono" placeholder="可选，对外名" />
            <p class="text-[11px] text-[var(--fg-3)] mt-1.5">设置后原模型名将不可调用,画图台 / API / 文档都改用别名</p>
          </div>

          <!-- read-only param summary, straight from the loaded catalog -->
          <div v-if="entry" class="rounded-xl bg-[#f6f6f6] border border-[#e7e7e9] p-3.5 space-y-2.5">
            <div class="flex items-center gap-2">
              <span class="inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-[11px] font-semibold"
                    :class="isVideo ? 'bg-sky-500/10 text-sky-700'
                                    : 'bg-[#111113] text-white'">
                {{ isVideo ? '生视频' : (entry.type === 'text' ? '文本' : '生图') }}
              </span>
              <span class="text-[11px] text-[var(--fg-3)] capitalize">{{ entry.provider }}</span>
              <span class="ml-auto text-[10px] text-[var(--fg-3)]">{{ isCustom ? '档位由价格表决定 · 留空=不上架' : '参数自动加载,普通价留空=该档不上架' }}</span>
            </div>

            <div class="grid grid-cols-[3.5rem_1fr] gap-x-3 gap-y-1.5 text-[11px]">
              <span class="text-[var(--fg-3)]">比例</span>
              <div class="flex flex-wrap gap-1">
                <span v-for="r in (entry.ratios || [])" :key="r" class="ro-chip">{{ r }}</span>
                <span v-if="!(entry.ratios || []).length" class="text-[var(--fg-faint)]">—</span>
              </div>

              <template v-if="isVideo">
                <span class="text-[var(--fg-3)]">分辨率</span>
                <div class="flex flex-wrap gap-1">
                  <span v-for="r in storedResolutions" :key="r" class="ro-chip">{{ r }}</span>
                  <span v-if="!storedResolutions.length" class="text-[var(--fg-faint)]">—</span>
                </div>
                <span class="text-[var(--fg-3)]">时长</span>
                <div class="flex flex-wrap gap-1">
                  <span v-for="d in (entry.durations || [])" :key="d" class="ro-chip">{{ d }}</span>
                  <span v-if="!(entry.durations || []).length && (entry.duration_max || 0) > 0" class="ro-chip">{{ entry.duration_min }}–{{ entry.duration_max }}s（区间）</span>
                  <span v-if="!(entry.durations || []).length && !(entry.duration_max || 0)" class="text-[var(--fg-faint)]">—</span>
                </div>
                <span class="text-[var(--fg-3)]">参考图</span>
                <div class="text-[var(--fg-2)]">
                  {{ entry.max_reference_images > 0
                      ? `${entry.max_reference_images} 张 · ${REF_MODE_LABEL[entry.reference_mode] || entry.reference_mode}`
                      : '不支持' }}
                </div>
              </template>

              <template v-else>
                <span class="text-[var(--fg-3)]">画质</span>
                <div class="flex flex-wrap gap-1">
                  <span v-for="r in storedResolutions" :key="r" class="ro-chip">{{ r }}</span>
                  <span v-if="!storedResolutions.length" class="text-[var(--fg-faint)]">—</span>
                </div>
                <span class="text-[var(--fg-3)]">参考图</span>
                <div class="text-[var(--fg-2)]">{{ entry.max_reference_images > 0 ? `${entry.max_reference_images} 张` : (entry.image_to_image ? '支持' : '不支持') }}</div>
              </template>
            </div>
          </div>

          <!-- 自定义视频模型：可选时长档（渠道模型时长由上游规格带入,只读） -->
          <div v-if="entry && isVideo && isCustom">
            <label class="lbl">支持时长 <span class="text-[var(--fg-faint)]">(点选;全不选 = 不限制)</span></label>
            <div class="flex flex-wrap gap-1.5">
              <button v-for="d in customDurOpts" :key="d" type="button" @click="toggleDur(d)"
                      class="dur-chip" :class="{ on: durPicks.includes(d) }">{{ d }}</button>
            </div>
          </div>

          <!-- ===== PRICE: 档位价 — image=每次价, video=每秒价(vivid 语义) ===== -->
          <template v-if="entry">
            <div class="space-y-4">
              <div>
                <label class="lbl">{{ isVideo ? '每秒价格' : (entry.type === 'text' ? '按次价格' : '画质价格') }} <span class="text-[var(--fg-faint)]">(普通价留空 = 该档不上架;代理价留空 = 跟随普通价)</span></label>
                <div class="space-y-2">
                  <div v-if="resolutions.length" class="flex items-center gap-2 text-[10px] text-[var(--fg-3)] pl-14">
                    <span class="flex-1">普通价</span>
                    <span class="flex-1">代理价</span>
                  </div>
                  <div v-for="r in resolutions" :key="r" class="flex items-center gap-2">
                    <div class="w-12 shrink-0 text-sm text-[var(--fg)] font-semibold font-mono">{{ r }}</div>
                    <div class="relative flex-1">
                      <input v-model="imagePrices[r]" type="number" min="1" step="1" class="field !pr-11" placeholder="普通价" />
                      <span class="absolute right-2.5 top-1/2 -translate-y-1/2 text-[var(--fg-faint)] text-[10px]">{{ isVideo ? '积分/s' : '积分' }}</span>
                    </div>
                    <div class="relative flex-1">
                      <input v-model="imagePricesAgent[r]" type="number" min="1" step="1" class="field !pr-10" placeholder="跟随普通" />
                      <span class="absolute right-2.5 top-1/2 -translate-y-1/2 text-amber-600 text-[10px]">代理</span>
                    </div>
                  </div>
                  <p v-if="!resolutions.length" class="text-xs text-[var(--fg-3)]">该模型未声明档位</p>
                </div>
              </div>

              <p v-if="isVideo" class="text-[11px] text-[var(--fg-3)]">实付 = 每秒价 × 时长秒数(例:720p 12 积分/s × 8s = 96 积分)</p>

              <!-- display weight: admin-set ordering (not a catalog param) -->
              <div>
                <label class="lbl">展示权重 <span class="text-[var(--fg-faint)]">(数值越大,在下拉 / 列表中越靠前;相同权重按新建时间)</span></label>
                <input v-model="weight" type="number" step="1" class="field" placeholder="0" />
              </div>
            </div>
          </template>

          <p v-if="error" class="text-xs text-rose-600">{{ error }}</p>
        </template>
      </div>

      <div v-if="!loading" class="px-5 py-3.5 border-t border-[#e7e7e9] bg-[#fafafa] flex justify-end gap-2 shrink-0">
        <button @click="emit('close')" class="btn-soft">取消</button>
        <button @click="save" :disabled="saving || !entry" class="btn-primary">{{ saving ? '保存中…' : '保存配置' }}</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
@keyframes drawer-in {
  from { opacity: 0; transform: translateX(20px); }
  to { opacity: 1; transform: none; }
}
.drawer-in { animation: drawer-in 0.2s cubic-bezier(0.2, 0.8, 0.2, 1) both; }
.lbl {
  display: block;
  font-size: 0.72rem;
  font-weight: 600;
  color: var(--fg-3);
  margin-bottom: 0.4rem;
}

/* custom video duration pick chip */
.dur-chip {
  display: inline-flex; align-items: center;
  padding: 0.3rem 0.75rem;
  font-size: 0.75rem; font-weight: 600;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  border-radius: 0.55rem;
  color: #4f4f55;
  background: #f1f1f2;
  transition: background 0.15s ease, color 0.15s ease, box-shadow 0.15s ease;
}
.dur-chip:hover { color: #111113; }
.dur-chip.on {
  background: #111113;
  color: #fff;
}

/* read-only param chip */
.ro-chip {
  display: inline-flex;
  align-items: center;
  padding: 0.12rem 0.48rem;
  font-size: 0.68rem;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  border-radius: 0.4rem;
  color: #4f4f55;
  background: #fff;
  border: 1px solid #e7e7e9;
}
</style>
