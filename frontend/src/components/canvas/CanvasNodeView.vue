<script setup>
// 单个画布节点。位置/尺寸由 stage 的世界层 transform 统一缩放,
// 这里只负责节点自身内容:image / note / gen(生成中占位)。
// 性能:contain 隔离布局;图片 lazy + async 解码 + 缩略图。
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { generatedUrl, loadImageBlob, thumbUrl } from '../../api'
import Icon from '../Icon.vue'

const props = defineProps({
  node: { type: Object, required: true },
  selected: { type: Boolean, default: false },
  linkSourceSide: { type: String, default: '' },
})
const emit = defineEmits(['imgload', 'note-commit', 'node-action', 'port-click'])
const portSides = ['top', 'right', 'bottom', 'left']
const portLabels = { top: '上', right: '右', bottom: '下', left: '左' }

const imgLoaded = ref(false)
const imgBroken = ref(false)
const imgStatus = ref('')
const imgBlob = ref('')
const imgOriginal = computed(() => generatedUrl(props.node.src))
const noteEl = ref(null)
const editing = ref(false)

let imgController = null
async function loadSrc() {
  if (!['image', 'video'].includes(props.node.type) || !props.node.src) return
  imgController?.abort()
  imgController = new AbortController()
  imgLoaded.value = false
  imgBroken.value = false
  if (imgBlob.value) { URL.revokeObjectURL(imgBlob.value); imgBlob.value = '' }
  try {
    const { url } = await loadImageBlob(props.node.src, imgController.signal)
    imgBlob.value = url
  } catch (e) {
    imgBroken.value = true
    const msg = e?.message || ''
    const m = msg.match(/\((\d+)\)/)
    imgStatus.value = m ? m[1] : '失败'
    imgLoaded.value = true
  }
}

onMounted(() => loadSrc())
onUnmounted(() => {
  imgController?.abort()
  if (imgBlob.value) { URL.revokeObjectURL(imgBlob.value); imgBlob.value = '' }
})
watch(() => props.node.src, loadSrc)

onMounted(() => {
  // 非受控 contenteditable:只在挂载时写初值,避免输入时光标被 v-model 回写打跳。
  if (props.node.type === 'note' && noteEl.value) noteEl.value.innerText = props.node.text || ''
})

// 撤销/重做会整体替换 nodes 数组但复用组件(key 不变),DOM 文字会变成
// 旧值 —— 非编辑状态下把 node.text 同步回 DOM。
watch(
  () => props.node.text,
  (t) => {
    if (props.node.type !== 'note' || editing.value || !noteEl.value) return
    const want = t || ''
    if (noteEl.value.innerText !== want) noteEl.value.innerText = want
  },
)

function onImgLoad(e) {
  imgLoaded.value = true
  imgBroken.value = false
  const img = e.target
  // 按真实长宽比校正节点尺寸(以长边 512 归一,保持画布视觉密度一致)。
  if (img.naturalWidth && img.naturalHeight) {
    const long = Math.max(img.naturalWidth, img.naturalHeight)
    const k = 512 / long
    emit('imgload', {
      w: Math.round(img.naturalWidth * k),
      h: Math.round(img.naturalHeight * k),
    })
  }
}
function onVidMeta(e) {
  imgLoaded.value = true
  imgBroken.value = false
  const v = e.target
  if (v.videoWidth && v.videoHeight) {
    const long = Math.max(v.videoWidth, v.videoHeight)
    const k = 512 / long
    emit('imgload', {
      w: Math.round(v.videoWidth * k),
      h: Math.round(v.videoHeight * k),
    })
  }
}

function startEdit() {
  if (props.node.type !== 'note') return
  editing.value = true
  requestAnimationFrame(() => {
    const el = noteEl.value
    if (el) {
      el.innerText = props.node.text || ''
      el.focus()
      // 光标落末尾
      const sel = window.getSelection()
      const range = document.createRange()
      range.selectNodeContents(el)
      range.collapse(false)
      sel.removeAllRanges()
      sel.addRange(range)
    }
  })
}

function commitNote() {
  const el = noteEl.value
  editing.value = false
  if (!el) return
  // 不依赖 editing 标志做早退:焦点/事件时序可能把标志先置 false,
  // 但用户输入的文字仍然必须被提交(否则静默丢字)。
  const text = (el.innerText || '').replace(/\u00a0/g, ' ').slice(0, 4000)
  if (text !== (props.node.text || '')) emit('note-commit', text)
}

// 双击:笔记 → 进入编辑(自己处理);图片 → 交给父级开预览。
function onSelfDblClick(e) {
  if (props.node.type === 'note') {
    e.stopPropagation()
    startEdit()
  } else if (props.node.type === 'image') {
    e.stopPropagation()
    emit('node-action', { type: 'preview' })
  }
}

defineExpose({ startEdit, commitNote })
</script>

<template>
  <div
    class="cv-node"
    :class="[
      `cv-node--${node.type}`,
      { 'is-selected': selected, 'is-editing': editing, 'is-failed': node.type === 'gen' && node.status === 'failed' },
    ]"
    :style="{ left: node.x + 'px', top: node.y + 'px', width: node.w + 'px', height: node.h + 'px', zIndex: node.z || 0 }"
    :data-node-id="node.id"
    @dblclick="onSelfDblClick"
  >
    <!-- 连线出口:点选起点和终点建立连线 -->
    <button v-for="side in portSides" :key="side"
            type="button" class="cv-port" :class="[`cv-port--${side}`, { 'is-active': linkSourceSide === side }]"
            :aria-label="`${portLabels[side]}侧连接点`" :aria-pressed="linkSourceSide === side"
            :title="`${portLabels[side]}侧连接点`"
            @pointerdown.stop @dblclick.stop @click.stop="emit('port-click', side)" />
    <!-- 右下角缩放手柄 + 悬浮工具条:仅选中时显示,舞台接管 resize 手势 -->
    <span v-if="selected && node.type !== 'gen'" class="cv-size" data-resize />
    <div v-if="node.type !== 'gen'" class="cv-tools" @dblclick.stop @pointerdown.stop>
      <button v-if="node.type === 'image'" title="添加为参考图" @click.stop="emit('node-action', { type: 'ref' })"><Icon name="plus" :size="13" /></button>
      <button class="cv-tools__del" title="删除" @click.stop="emit('node-action', { type: 'delete' })"><Icon name="close" :size="13" /></button>
    </div>
    <div class="cv-node__clip">
    <!-- 图片节点 -->
    <template v-if="node.type === 'image'">
      <img
        v-if="!imgBroken && imgBlob"
        class="cv-node__img"
        :src="imgBlob"
        decoding="async"
        draggable="false"
        alt=""
        @load="onImgLoad"
      >
      <div v-else class="cv-node__missing">图片不可用<small v-if="imgStatus">HTTP {{ imgStatus }}</small></div>
      <div v-if="node.prompt" class="cv-node__cap" :title="node.prompt">{{ node.prompt }}</div>
    </template>

    <!-- 视频节点 -->
    <template v-else-if="node.type === 'video'">
      <video
        v-if="!imgBroken && imgBlob"
        class="cv-node__img"
        :src="imgBlob"
        controls
        muted
        loop
        playsinline
        @loadedmetadata="onVidMeta"
        @error="imgBroken = true"
      />
      <div v-else class="cv-node__missing">{{ imgBroken ? '视频不可用' : '加载中…' }}<small v-if="imgStatus">HTTP {{ imgStatus }}</small></div>
      <div v-if="node.prompt" class="cv-node__cap" :title="node.prompt">{{ node.prompt }}</div>
    </template>

    <!-- 笔记节点 -->
    <div
      v-else-if="node.type === 'note'"
      ref="noteEl"
      class="cv-node__note"
      :contenteditable="editing"
      spellcheck="false"
      @blur="commitNote"
      @keydown.enter.exact.prevent="commitNote"
    />

    <!-- 生成占位节点 -->
    <div v-else class="cv-node__gen">
      <template v-if="node.status === 'running'">
        <span class="cv-node__spin" />
        <span class="cv-node__genlabel">生成中…</span>
        <span class="cv-node__gensub">{{ node.model || 'AI' }}</span>
      </template>
      <template v-else>
        <span class="cv-node__x">✕</span>
        <span>生成失败</span>
        <span class="cv-node__err" :title="node.error || ''">{{ node.error || '请检查提示词后重试' }}</span>
      </template>
    </div>
    </div>
  </div>
</template>

<style scoped>
.cv-node {
  position: absolute;
  border-radius: 18px;
  border: 1px solid rgb(24 24 27 / 0.08);
  contain: layout style;
  user-select: none;
  touch-action: none;
  cursor: grab;
  background: #fff;
  box-shadow: 0 2px 6px rgb(24 24 27 / 0.04), 0 16px 36px -16px rgb(24 24 27 / 0.2);
  transition: box-shadow 0.16s ease, border-color 0.16s ease;
}
.cv-node:hover {
  box-shadow: 0 4px 12px rgb(24 24 27 / 0.05), 0 22px 44px -16px rgb(76 29 149 / 0.22);
}
.cv-node__clip {
  position: absolute;
  inset: 0;
  border-radius: 17px;
  overflow: hidden;
}
.cv-node.is-selected {
  border-color: #7c3aed;
  box-shadow: 0 0 0 3.5px rgb(124 58 237 / 0.24), 0 20px 44px -14px rgb(124 58 237 / 0.34);
}
.cv-node:active {
  cursor: grabbing;
}

.cv-node__img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  background: #f4f4f6;
}
.cv-node__missing small { display: block; margin-top: 4px; font-weight: 500; opacity: 0.7; }
.cv-node__missing {
  width: 100%;
  height: 100%;
  align-content: center;
  text-align: center;
  display: grid;
  place-items: center;
  color: #71717a;
  font-size: 13px;
  font-weight: 600;
  background: #f6f6f8;
}

.cv-node__cap {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  padding: 44px 16px 14px;
  font-size: 24px;
  font-weight: 550;
  line-height: 1.4;
  color: #fff;
  text-shadow: 0 1px 4px rgb(0 0 0 / 0.65);
  background: linear-gradient(to top, rgb(0 0 0 / 0.68), transparent);
  pointer-events: none;
  white-space: nowrap;
  text-overflow: ellipsis;
  overflow: hidden;
}

/* 笔记 = 淡紫便签 + 顶部品牌紫细条 */
.cv-node--note {
  background: linear-gradient(180deg, #fdfbff 0%, #f5f0ff 100%);
  border-color: rgb(124 58 237 / 0.22);
  cursor: text;
}
.cv-node--note::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 4px;
  background: linear-gradient(90deg, #8b5cf6, #7c3aed, #6d28d9);
  z-index: 2;
  pointer-events: none;
}
html.dark .cv-node--note {
  background: linear-gradient(180deg, #241b38 0%, #1c152e 100%);
  border-color: rgb(167 139 250 / 0.32);
}
.cv-node--note:not(.is-editing) {
  cursor: grab;
}
.cv-node__note {
  width: 100%;
  height: 100%;
  padding: 20px 20px 16px;
  font-size: 30px;
  line-height: 1.38;
  color: #241b3a;
  outline: none;
  white-space: pre-wrap;
  word-break: break-word;
  overflow: hidden;
  user-select: none;
}
.is-editing .cv-node__note {
  user-select: text;
  cursor: text;
}

.cv-node--gen {
  border: 1.5px dashed rgb(124 58 237 / 0.4);
  background: #fbfaff;
  color: #6d28d9;
  font-size: 13px;
  font-weight: 600;
}
.cv-node--gen.is-failed {
  border-color: #fca5a5;
  color: #dc2626;
}
/* 生成占位内容:居中排布 + 微光扫过 */
.cv-node__gen {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  background:
    radial-gradient(130% 130% at 15% 0%, rgb(139 92 246 / 0.14), transparent 55%),
    radial-gradient(130% 130% at 85% 100%, rgb(124 58 237 / 0.1), transparent 55%),
    #fcfbff;
}
.cv-node__gen::after {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(105deg, transparent 38%, rgb(255 255 255 / 0.7) 50%, transparent 62%);
  background-size: 260% 100%;
  background-position: 260% 0;
  animation: cv-gen-shine 2.4s linear infinite;
  pointer-events: none;
}
.is-failed .cv-node__gen {
  background:
    radial-gradient(130% 130% at 15% 0%, rgb(229 72 77 / 0.08), transparent 55%),
    #fffafa;
}
.is-failed .cv-node__gen::after {
  display: none;
}
.cv-node__genlabel {
  letter-spacing: 2px;
  color: #6d28d9;
}
.cv-node__gensub {
  font-size: 11px;
  font-weight: 500;
  color: #8b7aa8;
}
.cv-node__spin {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  border: 3px solid rgb(124 58 237 / 0.16);
  border-top-color: #7c3aed;
  border-right-color: #a78bfa;
  animation: cv-spin 0.9s linear infinite;
  filter: drop-shadow(0 0 10px rgb(124 58 237 / 0.3));
}
@keyframes cv-spin {
  to { transform: rotate(360deg); }
}
@keyframes cv-gen-shine {
  to { background-position: -260% 0; }
}
.cv-node__err {
  font-size: 11px;
  line-height: 1.5;
  max-width: min(90%, 320px);
  max-height: 5em;
  overflow: auto;
  overflow-wrap: anywhere;
  text-align: left;
  user-select: text;
}

.cv-port {
  position: absolute;
  width: 32px;
  height: 32px;
  display: grid;
  place-items: center;
  background: transparent;
  cursor: pointer;
  z-index: 3;
  touch-action: manipulation;
  opacity: 0;
  transition: opacity 0.15s ease;
}
.cv-node:hover .cv-port,
.cv-node.is-selected .cv-port,
.cv-port.is-active,
.cv-port:focus-visible { opacity: 1; }
.cv-port::after {
  content: '';
  width: 15px;
  height: 15px;
  border-radius: 50%;
  background: #fff;
  border: 2.5px solid #7c3aed;
  box-shadow: 0 2px 8px rgb(124 58 237 / 0.28);
  transition: transform 0.15s ease, box-shadow 0.15s ease, background 0.15s ease;
}
.cv-port:hover::after, .cv-port:focus-visible::after, .cv-port.is-active::after {
  transform: scale(1.28);
  box-shadow: 0 0 0 5px rgb(124 58 237 / 0.18), 0 2px 10px rgb(124 58 237 / 0.35);
}
.cv-port.is-active::after { background: #7c3aed; }
.cv-port:focus-visible { outline: 2px solid #7c3aed; outline-offset: -2px; border-radius: 50%; }
.cv-port--top { top: -17px; left: 50%; transform: translateX(-50%); }
.cv-port--right { right: -17px; top: 50%; transform: translateY(-50%); }
.cv-port--bottom { bottom: -17px; left: 50%; transform: translateX(-50%); }
.cv-port--left { left: -17px; top: 50%; transform: translateY(-50%); }

/* 右下角缩放方块(节点 contain:paint,只能放内侧) */
.cv-size {
  position: absolute;
  right: 5px;
  bottom: 5px;
  width: 16px;
  height: 16px;
  border-radius: 5px;
  background: #fff;
  border: 1.5px solid #7c3aed;
  box-shadow: 0 2px 6px rgb(124 58 237 / 0.25);
  cursor: nwse-resize;
  z-index: 3;
}

/* 悬浮工具条:鼠标放上节点就显示(选中时常显),贴节点内上缘 */
.cv-tools {
  position: absolute;
  top: 8px;
  right: 8px;
  display: flex;
  gap: 5px;
  z-index: 4;
  opacity: 0;
  pointer-events: none;
  transition: opacity 0.12s ease;
}
.cv-node:hover .cv-tools,
.cv-node.is-selected .cv-tools,
.cv-tools:focus-within {
  opacity: 1;
  pointer-events: auto;
}
.cv-tools button {
  width: 26px;
  height: 26px;
  border-radius: 8px;
  border: 1px solid rgb(24 24 27 / 0.08);
  background: rgb(255 255 255 / 0.95);
  -webkit-backdrop-filter: blur(10px);
  backdrop-filter: blur(10px);
  color: #3f3f46;
  cursor: pointer;
  box-shadow: 0 2px 8px rgb(24 24 27 / 0.08);
  display: grid;
  place-items: center;
  padding: 0;
  transition: background 0.12s ease, color 0.12s ease, border-color 0.12s ease;
}
.cv-tools button:hover {
  background: #f5f3ff;
  color: #6d28d9;
  border-color: rgb(124 58 237 / 0.3);
}
.cv-tools__del {
  color: #dc2626 !important;
}
.cv-tools__del:hover {
  background: #fef2f2 !important;
  border-color: rgb(220 38 38 / 0.28) !important;
}
</style>
