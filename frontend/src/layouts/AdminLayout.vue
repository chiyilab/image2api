<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Icon from '../components/Icon.vue'
import Logo from '../components/Logo.vue'
import { site } from '../site'
import { auth, logout } from '../auth'

const route = useRoute()
const router = useRouter()
const mobileNav = ref(false)
const quickQuery = ref('')
const quickOpen = ref(false)
const quickBoxRef = ref(null)

// v5 单层分组导航：去掉“76px 窄栏 + 164px 二级栏”双层嵌套，14 个后台路由一栏直达
const navGroups = [
  {
    key: 'overview',
    label: '总览',
    items: [
      { label: '运营概览', to: '/admin/overview', icon: 'overview' },
    ],
  },
  {
    key: 'models',
    label: '模型与渠道',
    items: [
      { label: '模型管理', to: '/admin/models', icon: 'models' },
      { label: '渠道管理', to: '/admin/channels', icon: 'plug' },
    ],
  },
  {
    key: 'users',
    label: '用户与财务',
    items: [
      { label: '用户管理', to: '/admin/users', icon: 'accounts' },
      { label: '并发分组', to: '/admin/concurrency', icon: 'shield' },
      { label: '订单管理', to: '/admin/orders', icon: 'receipt' },
      { label: '兑换码管理', to: '/admin/cdks', icon: 'spark' },
      { label: '邀请日志', to: '/admin/invites', icon: 'team' },
    ],
  },
  {
    key: 'content',
    label: '内容与安全',
    items: [
      { label: '作品管理', to: '/admin/images', icon: 'files' },
      { label: '首页内容', to: '/admin/showcase', icon: 'image' },
      { label: '日志管理', to: '/admin/logs', icon: 'log' },
      { label: '违禁词列表', to: '/admin/banned-words', icon: 'ban' },
      { label: '违禁词触发', to: '/admin/banned-word-hits', icon: 'ban' },
    ],
  },
  {
    key: 'system',
    label: '系统',
    items: [
      { label: '系统配置', to: '/admin/config', icon: 'config' },
    ],
  },
]

const allAdminItems = navGroups.flatMap((g) => g.items.map((it) => ({ ...it, group: g.label })))
const quickResults = computed(() => {
  const q = quickQuery.value.trim().toLowerCase()
  const base = [
    ...allAdminItems,
    { label: '画图工作台', to: '/user', icon: 'image', group: '前台' },
    { label: '前台首页', to: '/', icon: 'home', group: '前台' },
  ]
  if (!q) return base.slice(0, 8)
  return base.filter((x) => x.label.toLowerCase().includes(q) || x.group.toLowerCase().includes(q) || x.to.toLowerCase().includes(q))
})

const activeGroup = computed(() =>
  navGroups.find((g) => g.items.some((it) => route.path.startsWith(it.to))) || navGroups[0],
)

const currentLabel = computed(() => route.meta?.label || '运营概览')
const adminName = computed(() => (auth.user?.name || auth.user?.email || '管理员').trim())
const adminAvatar = computed(() => Array.from(adminName.value)[0]?.toUpperCase() || 'A')

watch(() => route.path, () => {
  mobileNav.value = false
  quickOpen.value = false
  quickQuery.value = ''
})

function onKeydown(e) {
  if (e.key === 'Escape') {
    mobileNav.value = false
    quickOpen.value = false
  }
}
function onDocClick(e) {
  if (quickOpen.value && quickBoxRef.value && !quickBoxRef.value.contains(e.target)) {
    quickOpen.value = false
  }
}
onMounted(() => {
  window.addEventListener('keydown', onKeydown)
  document.addEventListener('mousedown', onDocClick)
})
onUnmounted(() => {
  window.removeEventListener('keydown', onKeydown)
  document.removeEventListener('mousedown', onDocClick)
})

function jumpTo(item) {
  if (!item) return
  quickOpen.value = false
  quickQuery.value = ''
  router.push(item.to)
}

function onQuickEnter() {
  if (quickResults.value.length) jumpTo(quickResults.value[0])
}

async function doLogout() {
  await logout()
  router.replace('/')
}

const QQ_GROUP = '1106849765'
const qqCopied = ref(false)
async function copyQqGroup() {
  try {
    await navigator.clipboard.writeText(QQ_GROUP)
  } catch {
    const ta = document.createElement('textarea')
    ta.value = QQ_GROUP
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    ta.remove()
  }
  qqCopied.value = true
  setTimeout(() => { qqCopied.value = false }, 1600)
}
</script>

<template>
  <div class="theme-x h-screen flex flex-col lg:flex-row bg-[var(--app-bg)] text-[color:var(--fg-2)] overflow-hidden">

    <!-- ===== Desktop: 单层 216px 统一分组侧栏 ===== -->
    <aside class="v5-side" aria-label="后台导航">
      <router-link to="/" class="side-brand" title="返回前台首页">
        <img v-if="site.logo" :src="site.logo" :alt="site.title" class="w-8 h-8 rounded-[9px] object-cover shrink-0" />
        <Logo v-else :size="30" />
        <span class="brand-word text-[16px] truncate">{{ site.title }}</span>
        <span class="adm-badge">Admin</span>
      </router-link>

      <nav class="side-nav">
        <div v-for="g in navGroups" :key="g.key" class="side-grp">
          <div class="side-grp-label">{{ g.label }}</div>
          <router-link
            v-for="it in g.items"
            :key="it.to"
            :to="it.to"
            class="side-item"
            active-class="on"
          >
            <Icon :name="it.icon" :size="15" />
            <span class="truncate">{{ it.label }}</span>
          </router-link>
        </div>
      </nav>

      <div class="side-foot">
        <button type="button" class="qq-box" title="点击复制官方交流群号" @click="copyQqGroup">
          <span class="text-[11px] font-semibold text-[#8d8d94]">QQ 群</span>
          <span class="text-[11.5px] font-mono font-bold text-[#111113] tabular-nums">
            {{ qqCopied ? '已复制 ✓' : QQ_GROUP }}
          </span>
        </button>

        <div class="admin-card">
          <span class="admin-av">{{ adminAvatar }}</span>
          <div class="min-w-0 flex-1">
            <div class="text-[12.5px] font-bold text-[#111113] truncate">{{ adminName }}</div>
            <div class="flex items-center gap-1.5 text-[11px] text-[#8d8d94]">
              <router-link to="/user" class="hover:text-[#111113] transition-colors">画图</router-link>
              <span>·</span>
              <router-link to="/" class="hover:text-[#111113] transition-colors">前台</router-link>
            </div>
          </div>
          <button type="button" class="text-[11px] font-semibold text-[#8d8d94] hover:text-[#c2362b] px-1.5 py-1 rounded transition-colors" @click="doLogout">
            退出
          </button>
        </div>
      </div>
    </aside>

    <!-- ===== Mobile Topbar & Scrollable Quick Tabs ===== -->
    <header class="v5-mtop">
      <button
        type="button"
        class="m-burger"
        aria-label="打开后台导航"
        :aria-expanded="mobileNav"
        @click="mobileNav = true"
      >
        <Icon name="menu" :size="19" />
      </button>
      <b class="text-[15px] font-extrabold text-[#111113] truncate">{{ currentLabel }}</b>
      <span class="flex-1"></span>
      <router-link to="/user" class="m-pill">画图台</router-link>
      <router-link to="/" class="m-pill m-pill--ghost">前台</router-link>
    </header>

    <div class="v5-mtabs" aria-label="快捷切换">
      <router-link
        v-for="it in allAdminItems"
        :key="it.to"
        :to="it.to"
        class="mtab"
        active-class="on"
      >
        {{ it.label }}
      </router-link>
    </div>

    <transition name="fade">
      <div v-if="mobileNav" class="fixed inset-0 z-40 bg-black/40 lg:hidden" @click="mobileNav = false"></div>
    </transition>
    <transition name="slide">
      <aside v-if="mobileNav" class="m-drawer lg:hidden" @click.stop>
        <div class="flex items-center gap-2.5 px-2 mb-3">
          <img v-if="site.logo" :src="site.logo" :alt="site.title" class="w-8 h-8 rounded-[10px] object-cover" />
          <Logo v-else :size="30" />
          <b class="brand-word text-[16px]">{{ site.title }}</b>
          <span class="adm-badge">Admin</span>
          <button type="button" class="ml-auto w-8 h-8 grid place-items-center text-[var(--fg-3)]" aria-label="关闭" @click="mobileNav = false">
            <Icon name="close" :size="16" />
          </button>
        </div>

        <nav class="flex-1 overflow-y-auto space-y-3 pr-1">
          <div v-for="g in navGroups" :key="g.key">
            <div class="px-2.5 mb-1 text-[11px] font-bold tracking-wider text-[#8d8d94]">{{ g.label }}</div>
            <div class="space-y-0.5">
              <router-link
                v-for="it in g.items"
                :key="it.to"
                :to="it.to"
                class="m-link"
                active-class="m-on"
              >
                <Icon :name="it.icon" :size="15" />
                <span>{{ it.label }}</span>
              </router-link>
            </div>
          </div>
        </nav>

        <div class="mt-3 pt-3 border-t border-[#e7e7e9] space-y-2">
          <button type="button" class="qq-box w-full" @click="copyQqGroup">
            <span class="text-[11px] font-semibold text-[#8d8d94]">QQ 群</span>
            <span class="text-[11.5px] font-mono font-bold text-[#111113]">{{ qqCopied ? '已复制 ✓' : QQ_GROUP }}</span>
          </button>
          <div class="flex items-center gap-2.5 px-1.5">
            <span class="admin-av">{{ adminAvatar }}</span>
            <div class="min-w-0 flex-1">
              <div class="text-[13px] font-bold text-[#111113] truncate">{{ adminName }}</div>
              <div class="text-[11px] text-[#8d8d94]">超级管理员</div>
            </div>
            <button type="button" class="text-xs font-semibold text-rose-600 px-2 py-1 rounded-lg hover:bg-rose-50" @click="doLogout">退出</button>
          </div>
        </div>
      </aside>
    </transition>

    <!-- ===== Right Shell: 52px Topbar + Scrollable Canvas ===== -->
    <div class="flex-1 min-w-0 flex flex-col overflow-hidden">
      <header class="v5-topbar">
        <div class="flex items-center gap-2 text-[12.5px] text-[#8d8d94] min-w-0">
          <span>后台</span>
          <span>/</span>
          <span class="truncate">{{ activeGroup.label }}</span>
          <span>/</span>
          <b class="text-[#111113] font-bold truncate">{{ currentLabel }}</b>
        </div>

        <span class="flex-1"></span>

        <div ref="quickBoxRef" class="relative w-56">
          <div class="quick-input-wrap">
            <Icon name="search" :size="13" class="text-[#8d8d94] shrink-0" />
            <input
              v-model="quickQuery"
              type="text"
              placeholder="快捷跳转页面…"
              class="quick-input"
              @focus="quickOpen = true"
              @keydown.enter.prevent="onQuickEnter"
            />
          </div>

          <div v-if="quickOpen" class="quick-pop">
            <button
              v-for="r in quickResults"
              :key="r.to"
              type="button"
              class="quick-row"
              @click="jumpTo(r)"
            >
              <Icon :name="r.icon" :size="14" class="text-[#4f4f55] shrink-0" />
              <span class="flex-1 text-left truncate font-semibold text-[#111113]">{{ r.label }}</span>
              <span class="text-[10.5px] text-[#8d8d94]">{{ r.group }}</span>
            </button>
            <div v-if="!quickResults.length" class="px-3 py-2 text-xs text-[#8d8d94]">无匹配页面</div>
          </div>
        </div>

        <router-link to="/user" class="top-link">画图台</router-link>
        <router-link to="/" class="top-link">前台首页</router-link>
      </header>

      <main class="theme-text flex-1 min-w-0 overflow-y-auto overscroll-y-none [scrollbar-gutter:stable]">
        <div class="px-4 sm:px-6 lg:px-7 py-5 max-w-[1560px] mx-auto w-full">
          <router-view v-slot="{ Component }">
            <transition name="fade" mode="out-in">
              <component :is="Component" />
            </transition>
          </router-view>
        </div>
      </main>
    </div>
  </div>
</template>

<style scoped>
/* ===== v5 单层 216px 统一分组侧栏 ===== */
.v5-side {
  display: none;
  width: 216px;
  flex: none;
  flex-direction: column;
  padding: 14px 12px 12px;
  background: #ffffff;
  border-right: 1px solid #e7e7e9;
}
@media (min-width: 1024px) {
  .v5-side { display: flex; }
}

.side-brand {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 2px 6px 12px;
  border-bottom: 1px solid #e7e7e9;
  margin-bottom: 8px;
  text-decoration: none;
}
.adm-badge {
  margin-left: auto;
  flex: none;
  padding: 2px 6px;
  border-radius: 6px;
  background: #f1f1f2;
  color: #4f4f55;
  font-size: 10px;
  font-weight: 700;
}

.side-nav {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  scrollbar-width: none;
  padding-bottom: 6px;
}
.side-nav::-webkit-scrollbar { display: none; }

.side-grp + .side-grp { margin-top: 6px; }
.side-grp-label {
  padding: 6px 10px 3px;
  font-size: 10.5px;
  font-weight: 700;
  letter-spacing: 0.04em;
  color: #8d8d94;
}
.side-item {
  height: 33px;
  padding: 0 10px;
  border-radius: 9px;
  display: flex;
  align-items: center;
  gap: 9px;
  font-size: 12.5px;
  font-weight: 600;
  color: #4f4f55;
  text-decoration: none;
  transition: background 0.14s ease, color 0.14s ease;
}
.side-item:hover { background: #f1f1f2; color: #111113; }
.side-item.on { background: #111113; color: #ffffff; font-weight: 700; }

.side-foot {
  margin-top: auto;
  padding-top: 10px;
  border-top: 1px solid #e7e7e9;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.qq-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 7px 10px;
  border-radius: 9px;
  border: 1px solid #e7e7e9;
  background: #f6f6f6;
  cursor: pointer;
  transition: background 0.14s ease, border-color 0.14s ease;
}
.qq-box:hover { background: #f1f1f2; border-color: #d4d4d8; }

.admin-card {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 2px 4px;
}
.admin-av {
  width: 30px;
  height: 30px;
  border-radius: 50%;
  background: #111113;
  color: #fff;
  display: grid;
  place-items: center;
  font-size: 12px;
  font-weight: 800;
  flex: none;
}

/* ===== 桌面 52px 轻顶栏 ===== */
.v5-topbar {
  display: none;
  height: 52px;
  flex: none;
  align-items: center;
  gap: 10px;
  padding: 0 24px;
  background: rgba(255, 255, 255, 0.88);
  backdrop-filter: blur(8px);
  border-bottom: 1px solid #e7e7e9;
  z-index: 25;
}
@media (min-width: 1024px) {
  .v5-topbar { display: flex; }
}
.quick-input-wrap {
  height: 32px;
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 0 10px;
  border-radius: 9px;
  border: 1px solid #e7e7e9;
  background: #f6f6f6;
  transition: border-color 0.14s ease, background 0.14s ease;
}
.quick-input-wrap:focus-within {
  border-color: #111113;
  background: #ffffff;
}
.quick-input {
  width: 100%;
  border: 0;
  outline: none;
  background: transparent;
  font-size: 12px;
  color: #111113;
}
.quick-input::placeholder { color: #8d8d94; }
.quick-pop {
  position: absolute;
  top: calc(100% + 6px);
  right: 0;
  width: 248px;
  max-height: 320px;
  overflow-y: auto;
  padding: 6px;
  border-radius: 13px;
  background: #ffffff;
  border: 1px solid #e7e7e9;
  box-shadow: 0 18px 40px -16px rgba(0, 0, 0, 0.22);
  z-index: 40;
}
.quick-row {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 9px;
  border-radius: 8px;
  font-size: 12.5px;
  transition: background 0.12s ease;
}
.quick-row:hover { background: #f1f1f2; }

.top-link {
  height: 32px;
  padding: 0 11px;
  border-radius: 9px;
  border: 1px solid #e7e7e9;
  background: #ffffff;
  color: #4f4f55;
  font-size: 12px;
  font-weight: 600;
  display: inline-flex;
  align-items: center;
  text-decoration: none;
  transition: background 0.14s ease, color 0.14s ease, border-color 0.14s ease;
}
.top-link:hover { background: #f1f1f2; color: #111113; border-color: #d4d4d8; }

/* ===== 移动端顶栏 + 横向快捷胶囊 + 抽屉 ===== */
.v5-mtop {
  display: flex;
  height: 52px;
  flex: none;
  align-items: center;
  gap: 10px;
  padding: 0 14px;
  background: #fff;
  border-bottom: 1px solid #e7e7e9;
}
@media (min-width: 1024px) {
  .v5-mtop { display: none; }
}
.v5-mtabs {
  display: flex;
  flex: none;
  align-items: center;
  gap: 6px;
  padding: 8px 14px;
  overflow-x: auto;
  scrollbar-width: none;
  background: #f6f6f6;
  border-bottom: 1px solid #e7e7e9;
}
.v5-mtabs::-webkit-scrollbar { display: none; }
@media (min-width: 1024px) {
  .v5-mtabs { display: none; }
}
.mtab {
  flex: none;
  height: 28px;
  padding: 0 11px;
  border-radius: 999px;
  background: #ffffff;
  border: 1px solid #e7e7e9;
  color: #4f4f55;
  font-size: 11.5px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  text-decoration: none;
}
.mtab.on {
  background: #111113;
  border-color: #111113;
  color: #ffffff;
}

.m-burger {
  width: 34px;
  height: 34px;
  border-radius: 9px;
  border: 0;
  background: transparent;
  color: #111113;
  display: grid;
  place-items: center;
}
.m-pill {
  height: 30px;
  padding: 0 12px;
  border-radius: 9px;
  background: #111113;
  color: #fff;
  font-size: 12px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  text-decoration: none;
}
.m-pill--ghost { background: #f1f1f2; color: #4f4f55; }

.m-drawer {
  position: fixed;
  left: 0;
  top: 0;
  bottom: 0;
  width: 268px;
  z-index: 45;
  background: #fff;
  padding: 16px 12px;
  display: flex;
  flex-direction: column;
  box-shadow: 24px 0 60px -20px rgba(0, 0, 0, 0.28);
}
.m-link {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 38px;
  padding: 0 10px;
  border-radius: 9px;
  font-size: 13px;
  font-weight: 600;
  color: #4f4f55;
  text-decoration: none;
  transition: background 0.14s ease, color 0.14s ease;
}
.m-link:hover { background: #f1f1f2; color: #111113; }
.m-link.m-on { background: #111113; color: #fff; font-weight: 700; }

.fade-enter-active, .fade-leave-active { transition: opacity 0.16s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
.slide-enter-active, .slide-leave-active { transition: transform 0.2s ease; }
.slide-enter-from, .slide-leave-to { transform: translateX(-100%); }
</style>
