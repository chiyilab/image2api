<script setup>
import { ref, computed, onMounted } from 'vue'
import { api, jsonBody } from '../api'
import Icon from '../components/Icon.vue'
import SelectMenu from '../components/SelectMenu.vue'
import ModelFormModal from '../components/ModelFormModal.vue'
import TestModal from '../components/TestModal.vue'
import { points } from '../credits'
import { mediaCaps, presetMap } from '../videoCaps'

const models = ref([])
const loading = ref(false)
const showForm = ref(false)
const editing = ref(null) // null = add, object = edit
const testing = ref(null) // model being tested, or null

const kindFilter = ref('')      // '' | 'image' | 'video'
const saleFilter = ref('')      // '' | 'sellable' | 'unsellable'
const KIND_OPTS = [{ value: '', label: '全部类型' }, { value: 'image', label: '图像' }, { value: 'video', label: '视频' }, { value: 'text', label: '文本' }]
const SALE_OPTS = [{ value: '', label: '全部状态' }, { value: 'sellable', label: '已上架' }, { value: 'unsellable', label: '未上架' }]
const search = ref('')

const TYPE_LABEL = { image: '生图', video: '生视频', text: '文本' }
const presets = ref({})   // /video-presets: key → 预设（参考资产分类上限的真源）

function caps(m) { return mediaCaps(m, presets.value[m.id]) }
// 参考图张数:支持音视频参考的模型,max_reference_images 是各类资产合计,图片自己
// 的上限来自预设 max_images。
function refImages(m) { return caps(m)?.images || m.max_reference_images }
const REF_MODE_LABEL = { none: '无', frame: '首帧/首尾帧', asset: '参考图模式' }

function capEmpty(m) {
  if (m.type === 'image') return !(m.ratios || []).length && !m.image_to_image && (m.reference_mode === 'none' || !m.reference_mode)
  return !(m.durations || []).length && !(m.duration_max || 0) && !(m.resolutions || []).length && !m.max_reference_images && !caps(m) && !(m.ratios || []).length
}

async function loadModels() {
  loading.value = true
  const [r, p] = await Promise.all([api('/managed-models'), api('/video-presets')])
  models.value = r.data?.data || []
  presets.value = presetMap(p.data?.data)
  loading.value = false
}

function openEdit(m) { editing.value = { ...m }; showForm.value = true }
function onSaved() { showForm.value = false; loadModels() }

const toggling = ref('')
function pricedTiers(m) {
  return (m.resolutions || []).filter((r) => Number(m.prices?.[r]) >= 1)
}
async function toggleListed(m) {
  if (m.listing_block || toggling.value) return
  toggling.value = m.id
  const r = await api(`/managed-models/${encodeURIComponent(m.id)}`, jsonBody('PATCH', { enabled: !m.enabled }))
  toggling.value = ''
  if (!r.ok) {
    alert(r.data?.detail || '上下架失败')
    return
  }
  await loadModels()
}

async function remove(m) {
  if (!confirm(`模型「${m.id}」已没有渠道绑定，确认删除？历史计数与定价会保留，重新导入即可恢复。`)) return
  await api(`/managed-models/${encodeURIComponent(m.id)}`, { method: 'DELETE' })
  loadModels()
}

const stats = computed(() => {
  const total = models.value.length
  const image = models.value.filter((m) => m.type === 'image').length
  const video = models.value.filter((m) => m.type === 'video').length
  const sellable = models.value.filter((m) => m.sellable).length
  return { total, image, video, sellable }
})

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase()
  return models.value.filter((m) => {
    if (kindFilter.value && m.type !== kindFilter.value) return false
    if (saleFilter.value === 'sellable' && !m.sellable) return false
    if (saleFilter.value === 'unsellable' && m.sellable) return false
    if (q && !(m.id.toLowerCase().includes(q) || (m.alias || '').toLowerCase().includes(q) || (m.name || '').toLowerCase().includes(q))) return false
    return true
  })
})

onMounted(loadModels)
</script>

<template>
  <section class="space-y-4">
    <div class="page-head">
      <div>
        <h2 class="page-title">模型管理</h2>
        <p class="page-sub">模型档位定价、参考能力与渠道并集概览，上下架实时生效</p>
      </div>
      <div class="page-actions"><button @click="loadModels" class="refresh-btn" title="刷新" aria-label="刷新"><Icon name="refresh" :size="18" /></button></div>
    </div>
    <!-- KPI strip -->
    <div class="grid grid-cols-2 md:grid-cols-4 gap-3.5">
      <div class="card p-4 flex items-center gap-3.5">
        <span class="m-kpi-ic"><Icon name="models" :size="18" /></span>
        <div><div class="text-[12px] font-medium text-[var(--fg-3)]">模型总数</div>
          <div class="text-[24px] leading-tight font-extrabold tracking-tight tabular-nums text-[var(--fg)] mt-0.5">{{ stats.total }}</div></div>
      </div>
      <div class="card p-4 flex items-center gap-3.5">
        <span class="m-kpi-ic"><Icon name="image" :size="18" /></span>
        <div><div class="text-[12px] font-medium text-[var(--fg-3)]">图像模型</div>
          <div class="text-[24px] leading-tight font-extrabold tracking-tight tabular-nums text-[var(--fg)] mt-0.5">{{ stats.image }}</div></div>
      </div>
      <div class="card p-4 flex items-center gap-3.5">
        <span class="m-kpi-ic"><Icon name="spark" :size="18" /></span>
        <div><div class="text-[12px] font-medium text-[var(--fg-3)]">视频模型</div>
          <div class="text-[24px] leading-tight font-extrabold tracking-tight tabular-nums text-[var(--fg)] mt-0.5">{{ stats.video }}</div></div>
      </div>
      <div class="card p-4 flex items-center gap-3.5">
        <span class="m-kpi-ic m-kpi-ic--green"><Icon name="check" :size="18" /></span>
        <div><div class="text-[12px] font-medium text-[var(--fg-3)]">已上架</div>
          <div class="text-[24px] leading-tight font-extrabold tracking-tight tabular-nums text-[var(--fg)] mt-0.5">{{ stats.sellable }}<span class="text-[13px] font-semibold text-[var(--fg-3)] ml-1.5">/ {{ stats.total }}</span></div></div>
      </div>
    </div>

    <!-- Toolbar -->
    <div class="card toolbar">
      <SelectMenu v-model="kindFilter" compact :options="KIND_OPTS" />
      <SelectMenu v-model="saleFilter" compact :options="SALE_OPTS" />
      <div class="flex-1 min-w-[200px]">
        <input v-model="search" class="field !py-1.5 text-xs" placeholder="搜索 模型 ID / 别名…" />
      </div>
    </div>

    <!-- Table -->
    <div class="card overflow-hidden">
      <div v-if="loading && !models.length" class="empty"><span class="empty-text">加载中…</span></div>
      <div v-else-if="!filtered.length" class="empty">
        <span class="empty-ico"><Icon name="models" class="w-6 h-6" /></span>
        <span v-if="models.length" class="empty-text">没有匹配的模型</span>
        <router-link v-else to="/admin/channels" class="empty-text underline underline-offset-2">还没有模型，先到「渠道管理」添加渠道，保存后会自动同步上游模型</router-link>
      </div>

      <table v-else class="w-full text-sm table-fixed min-w-[1080px]">
        <colgroup>
          <col class="w-52" />     <!-- model name + provider -->
          <col class="w-20" />     <!-- type -->
          <col />                  <!-- pricing -->
          <col />                  <!-- config -->
          <col class="w-24" />     <!-- success count -->
          <col class="w-28" />     <!-- listing switch -->
          <col class="w-32" />     <!-- actions -->
        </colgroup>
        <thead>
          <tr class="text-[10px] uppercase tracking-[0.2em] text-white/40 border-b border-white/[0.06]">
            <th class="text-left px-5 py-3 font-medium">模型</th>
            <th class="text-left px-3 py-3 font-medium">类型</th>
            <th class="text-left px-3 py-3 font-medium">定价</th>
            <th class="text-left px-3 py-3 font-medium">配置</th>
            <th class="text-right px-3 py-3 font-medium">成功次数</th>
            <th class="text-left px-3 py-3 font-medium">上架</th>
            <th class="text-right px-5 py-3 font-medium">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="m in filtered" :key="m.id"
              class="border-b border-white/[0.04] hover:bg-white/[0.03] transition-colors">
            <!-- Model name (mono) + provider / weight subline -->
            <td class="px-5 py-3.5 align-middle min-w-0">
              <div class="font-mono text-[12.5px] text-white/90 truncate" :title="m.id">{{ m.alias || m.name || m.id }}</div>
              <div class="mt-1 text-[10.5px] text-white/45 truncate" :title="(m.channels || []).join('、')">
                {{ (m.channels || []).length ? m.channels.join('、') : (m.provider === 'channel' ? '渠道导入' : (m.provider || '—')) }} · 权重 {{ m.weight || 0 }}
                <span v-if="!m.has_enabled_channel" class="no-channel">无启用渠道</span>
              </div>
            </td>

            <!-- Type tag -->
            <td class="px-3 py-3.5 align-middle">
              <span class="kind-tag" :class="m.type === 'video' ? 'kind-video' : (m.type === 'text' ? 'kind-text' : 'kind-image')">
                {{ TYPE_LABEL[m.type] || m.type }}
              </span>
            </td>

            <!-- Pricing — compact chips: 档位 + 普通价 + 代理价（视频档位价=每秒价） -->
            <td class="px-3 py-3.5 align-middle">
              <div class="flex flex-wrap gap-1.5">
                <span v-for="r in pricedTiers(m)" :key="r" class="p-chip">
                  <b>{{ r }}</b><em>{{ points(m.prices?.[r]) }}</em><em class="ag">{{ points(m.prices_agent?.[r] ?? m.prices?.[r]) }}</em>
                </span>
                <span v-if="!pricedTiers(m).length" class="text-white/30 text-xs">—</span>
              </div>
            </td>

            <!-- 配置 — uniform mono tags: 参考素材在时长之前,再是分辨率/比例 -->
            <td class="px-3 py-3.5 align-middle">
              <div class="flex flex-wrap items-center gap-1">
                <span v-if="m.reference_mode === 'frame' && m.max_reference_images > 0" class="cfg-tag">首尾帧{{ Math.min(m.max_reference_images, 2) }}</span>
                <span v-if="m.reference_mode === 'frame' && m.max_reference_images > 2" class="cfg-tag">参考图{{ refImages(m) }}</span>
                <span v-else-if="m.reference_mode && m.reference_mode !== 'none' && m.reference_mode !== 'frame' && m.max_reference_images > 0" class="cfg-tag">参考图{{ refImages(m) }}</span>
                <span v-else-if="m.type === 'image' && m.image_to_image" class="cfg-tag">参考图</span>
                <template v-if="caps(m)">
                  <span v-if="caps(m).videos" class="cfg-tag">视频{{ caps(m).videos }}</span>
                  <span v-if="caps(m).audios" class="cfg-tag">音频{{ caps(m).audios }}</span>
                </template>
                <span v-if="m.type === 'video' && (m.durations || []).length >= 2" class="cfg-tag">{{ m.durations[0] }}–{{ m.durations[m.durations.length - 1] }}</span>
                <span v-else-if="m.type === 'video' && (m.durations || []).length === 1" class="cfg-tag">{{ m.durations[0] }}</span>
                <span v-else-if="m.type === 'video' && (m.duration_max || 0) > 0" class="cfg-tag">{{ m.duration_min }}–{{ m.duration_max }}s</span>
                <span v-if="m.type === 'image'" v-for="r in (m.resolutions || [])" :key="'ir'+r" class="cfg-tag">{{ r }}</span>
                <span v-for="r in (m.ratios || [])" :key="'rt'+r" class="cfg-tag">{{ r }}</span>
                <span v-if="capEmpty(m)" class="text-white/30 text-xs">—</span>
              </div>
            </td>

            <!-- Successful generations to date -->
            <td class="px-3 py-3.5 align-middle text-right tabular-nums whitespace-nowrap"
                :class="m.generation_count > 0 ? 'text-white/85 font-medium' : 'text-white/25'">
              {{ (m.generation_count || 0).toLocaleString('en-US') }}
            </td>

            <!-- 手动上下架：至少一个普通价档位 ≥1 才可打开；无启用渠道不阻塞上架，只阻塞调度 -->
            <td class="px-3 py-3.5 align-middle">
              <div class="flex items-center gap-2">
                <button type="button" class="listing-switch" :class="{ on: m.listed, blocked: !!m.listing_block }"
                        :disabled="!!m.listing_block || toggling === m.id"
                        :title="m.listing_block ? '至少一个档位的普通价 ≥1 才能上架' : (m.listed ? '点击下架，前台与 /v1 立即隐藏' : '点击上架')"
                        @click="toggleListed(m)">
                  <span></span>
                </button>
                <span v-if="m.listing_block" class="block-tip">未定价</span>
              </div>
            </td>

            <!-- Actions — small soft buttons, danger variant for delete -->
            <td class="px-3 py-3.5 align-middle text-right whitespace-nowrap">
              <div class="inline-flex items-center gap-1">
                <button @click="testing = m" class="act" title="测试生成">
                  <Icon name="test" class="w-3.5 h-3.5" />
                </button>
                <button @click="openEdit(m)" class="act" title="编辑">
                  <Icon name="config" class="w-3.5 h-3.5" />
                </button>
                <button v-if="!(m.channels || []).length" @click="remove(m)" class="act danger" title="删除（无渠道绑定）">
                  <Icon name="trash" class="w-3.5 h-3.5" />
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <ModelFormModal v-if="showForm" :model="editing" @close="showForm = false" @saved="onSaved" />
    <TestModal v-if="testing" :model="testing" @close="testing = null" />
  </section>
</template>

<style scoped>
.m-kpi-ic { width: 42px; height: 42px; border-radius: 12px; display: grid; place-items: center; background: linear-gradient(135deg, rgb(139 92 246 / 0.14), rgb(124 58 237 / 0.08)); color: #7c3aed; box-shadow: inset 0 0 0 1px rgb(124 58 237 / 0.14); flex-shrink: 0; }
.m-kpi-ic--green { background: rgb(16 185 129 / 0.1); color: #059669; box-shadow: inset 0 0 0 1px rgb(16 185 129 / 0.2); }

/* --- type tag：图像品牌紫 / 视频天空蓝 / 文本中性墨 --- */
.kind-tag {
  display: inline-flex; align-items: center; gap: 6px;
  padding: 4px 10px; border-radius: 999px;
  font-size: 12px; font-weight: 600; white-space: nowrap;
}
.kind-tag::before { content: ''; width: 6px; height: 6px; border-radius: 50%; background: currentColor; opacity: 0.85; }
.kind-image { background: rgb(124 58 237 / 0.1); color: #6d28d9; box-shadow: inset 0 0 0 1px rgb(124 58 237 / 0.14); }
.kind-video { background: rgb(14 165 233 / 0.1); color: #0284c7; box-shadow: inset 0 0 0 1px rgb(14 165 233 / 0.16); }

/* --- pricing chip: 档位 + 普通价(绿) + 代理价(琥珀) --- */
.p-chip {
  display: inline-flex; align-items: baseline; gap: 6px;
  height: 24px; padding: 0 9px; border-radius: 7px; align-items: center;
  background: var(--surface-2);
  box-shadow: inset 0 0 0 1px var(--hairline);
  font-size: 12px; white-space: nowrap;
}
.p-chip b { color: var(--fg); font-weight: 600; }
.p-chip em { font-style: normal; font-weight: 700; color: rgb(5 150 105); font-variant-numeric: tabular-nums; }
.p-chip em.ag { color: rgb(180 83 9); font-weight: 600; margin-left: 1px; padding-left: 6px; box-shadow: inset 1px 0 0 rgb(24 24 27 / 0.08); }
.p-chip em.ag::before { content: '代理 '; font-size: 10px; font-weight: 500; opacity: 0.75; }

/* --- config tags: uniform neutral mono chips (时长 / 分辨率 / 参考 / 比例) --- */
.cfg-tag {
  display: inline-flex; align-items: center;
  height: 23px; padding: 0 7px; border-radius: 6px;
  background: #fafafb;
  box-shadow: inset 0 0 0 1px rgb(24 24 27 / 0.07);
  font-size: 11px; font-weight: 500; color: var(--fg-2);
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  white-space: nowrap;
}

/* --- 无渠道标记（无绑定渠道的模型才可删除） --- */
.no-channel {
  display: inline-block; margin-left: 6px; padding: 1px 7px; border-radius: 999px;
  font-size: 10px; font-weight: 700; color: #b45309;
  background: rgb(245 158 11 / 0.12); box-shadow: inset 0 0 0 1px rgb(245 158 11 / 0.3);
}

/* --- manual listing switch --- */
.listing-switch {
  width: 2.55rem; height: 1.45rem; border-radius: 999px; padding: 0.16rem;
  background: rgb(24 24 27 / 0.16); box-shadow: inset 0 0 0 1px rgb(24 24 27 / 0.12);
  transition: background 0.18s, box-shadow 0.18s, opacity 0.18s;
}
.listing-switch span {
  display: block; width: 1.08rem; height: 1.08rem; border-radius: 999px;
  background: #fff; box-shadow: 0 1px 3px rgb(0 0 0 / 0.25);
  transition: transform 0.18s;
}
.listing-switch.on { background: linear-gradient(135deg, #8b5cf6, #7c3aed); box-shadow: inset 0 0 0 1px rgb(124 58 237 / 0.3); }
.listing-switch.on span { transform: translateX(1.08rem); }
.listing-switch.blocked { opacity: 0.45; cursor: not-allowed; }
.listing-switch:not(.blocked):hover { box-shadow: inset 0 0 0 1px rgb(24 24 27 / 0.24); }
.block-tip { font-size: 10px; font-weight: 700; color: #b45309; white-space: nowrap; }
.kind-text { background: #f3f3f5; color: #57555f; box-shadow: inset 0 0 0 1px #e9e8ee; }

/* --- compact square icon button for the actions column --- */
.act {
  display: inline-flex; align-items: center; justify-content: center;
  width: 2rem; height: 2rem; border-radius: 9px;
  color: var(--fg-3); background: var(--surface-solid);
  box-shadow: inset 0 0 0 1px var(--hairline);
  transition: background 0.15s, color 0.15s, box-shadow 0.15s;
}
.act:hover { background: var(--surface-2); color: var(--fg); box-shadow: inset 0 0 0 1px rgb(24 24 27 / 0.14); }
.act.danger:hover { background: rgb(244 63 94 / 0.08); color: #dc2626; box-shadow: inset 0 0 0 1px rgb(244 63 94 / 0.28); }

</style>
