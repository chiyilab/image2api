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

const navGroups = [
  {
    label: '运营总览',
    items: [
      { label: '概览', to: '/admin/overview', icon: 'overview' },
      { label: '模型管理', to: '/admin/models', icon: 'models' },
      { label: '渠道管理', to: '/admin/channels', icon: 'plug' },
    ],
  },
  {
    label: '用户与交易',
    items: [
      { label: '用户管理', to: '/admin/users', icon: 'accounts' },
      { label: '并发分组', to: '/admin/concurrency', icon: 'shield' },
      { label: '订单管理', to: '/admin/orders', icon: 'receipt' },
      { label: '兑换码管理', to: '/admin/cdks', icon: 'spark' },
      { label: '邀请日志', to: '/admin/invites', icon: 'team' },
    ],
  },
  {
    label: '内容与风控',
    items: [
      { label: '作品管理', to: '/admin/images', icon: 'files' },
      { label: '首页内容', to: '/admin/showcase', icon: 'image' },
      { label: '违禁词管理', icon: 'ban', children: [
        { label: '违禁词列表', to: '/admin/banned-words' },
        { label: '违禁词触发列表', to: '/admin/banned-word-hits' },
      ] },
    ],
  },
  {
    label: '系统',
    items: [
      { label: '日志管理', to: '/admin/logs', icon: 'log' },
      { label: '系统配置', to: '/admin/config', icon: 'config' },
    ],
  },
]

const allItems = computed(() => navGroups.flatMap((g) => g.items))
const currentLabel = computed(() => route.meta?.label || '概览')
const adminName = computed(() => (auth.user?.name || auth.user?.email || '管理员').trim())
const adminAvatar = computed(() => Array.from(adminName.value)[0]?.toUpperCase() || 'A')

// 二级菜单展开状态：当前路由命中子项时默认展开，也可手动切换。
const openGroups = ref(new Set())
function groupActive(t) { return (t.children || []).some((c) => route.path.startsWith(c.to)) }
function toggleGroup(label) {
  const s = new Set(openGroups.value)
  s.has(label) ? s.delete(label) : s.add(label)
  openGroups.value = s
}
watch(() => route.path, () => {
  mobileNav.value = false
  for (const t of allItems.value) {
    if (t.children && groupActive(t) && !openGroups.value.has(t.label)) {
      const s = new Set(openGroups.value); s.add(t.label); openGroups.value = s
    }
  }
}, { immediate: true })

function onKeydown(e) { if (e.key === 'Escape') mobileNav.value = false }
onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))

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
  <div class="theme-x h-screen flex bg-[var(--app-bg)] text-[color:var(--fg-2)] overflow-hidden">
    <!-- mobile backdrop -->
    <transition name="fade">
      <div v-if="mobileNav" class="fixed inset-0 z-30 bg-black/35 backdrop-blur-[2px] lg:hidden" @click="mobileNav = false"></div>
    </transition>

    <!-- ===== Sidebar ===== -->
    <aside :class="['admin-aside fixed lg:static inset-y-0 left-0 z-40 w-[248px] shrink-0 flex flex-col transition-transform duration-200 ease-out',
                    mobileNav ? 'translate-x-0' : '-translate-x-full lg:translate-x-0']">
      <div class="aside-glow" aria-hidden="true"></div>
      <div class="relative h-16 shrink-0 flex items-center gap-2.5 px-5 border-b border-white/[0.07]">
        <router-link to="/" class="flex items-center gap-2.5 min-w-0 group" title="返回首页">
          <img v-if="site.logo" :src="site.logo" :alt="site.title" class="w-8 h-8 rounded-[10px] object-contain" />
          <Logo v-else :size="32" />
          <div class="leading-tight min-w-0 flex items-center gap-2">
            <span class="brand-word text-[17px] text-white truncate max-w-full">{{ site.title }}</span>
            <span class="admin-tag shrink-0">控制台</span>
          </div>
        </router-link>
        <button type="button" class="ml-auto lg:hidden w-8 h-8 grid place-items-center rounded-lg text-white/60 hover:bg-white/10 hover:text-white"
                aria-label="关闭导航" @click="mobileNav = false">
          <Icon name="close" :size="16" />
        </button>
      </div>

      <nav class="admin-nav relative flex-1 min-h-0 px-3 py-4 space-y-4 overflow-y-auto">
        <div v-for="g in navGroups" :key="g.label">
          <div class="px-3 mb-2 text-[10.5px] font-semibold tracking-[0.1em] text-white/40 select-none">{{ g.label }}</div>
          <div class="space-y-1">
            <template v-for="t in g.items" :key="t.label">
              <router-link v-if="!t.children" :to="t.to" class="admin-link group" active-class="active">
                <Icon :name="t.icon" :size="16" class="admin-ico shrink-0" />
                <span class="text-[13.5px]">{{ t.label }}</span>
              </router-link>
              <div v-else>
                <button type="button" @click="toggleGroup(t.label)"
                        class="admin-link group w-full text-left" :class="groupActive(t) && 'group-on'">
                  <Icon :name="t.icon" :size="16" class="admin-ico shrink-0" />
                  <span class="text-[13.5px]">{{ t.label }}</span>
                  <Icon name="chevron" :size="13" class="ml-auto text-white/30 transition-transform duration-150" :class="openGroups.has(t.label) && 'rotate-180'" />
                </button>
                <div v-if="openGroups.has(t.label)" class="sub-wrap mt-1 mb-1 space-y-0.5">
                  <router-link v-for="c in t.children" :key="c.to" :to="c.to" class="admin-sublink" active-class="active">
                    <span class="sub-dot"></span>
                    <span class="text-[13px]">{{ c.label }}</span>
                  </router-link>
                </div>
              </div>
            </template>
          </div>
        </div>
      </nav>

      <div class="relative p-3 border-t border-white/[0.07] space-y-2">
        <button type="button" @click="copyQqGroup" title="点击复制 QQ 群号"
                class="qq-card w-full flex items-center gap-2.5 rounded-xl px-3 py-2 text-left">
          <span class="qq-badge inline-flex items-center justify-center h-6 w-8 rounded-lg text-white text-[10.5px] font-extrabold shrink-0">QQ</span>
          <span class="flex flex-col leading-tight min-w-0">
            <span class="text-[10px] font-medium text-white/40">{{ qqCopied ? '已复制到剪贴板' : '官方交流群 · 点击复制' }}</span>
            <span class="text-[12.5px] font-semibold text-white/80 tracking-wider tabular-nums font-mono">{{ QQ_GROUP }}</span>
          </span>
        </button>
        <div class="rail-user flex items-center gap-2.5 rounded-xl px-2.5 py-2">
          <span class="rail-avatar">{{ adminAvatar }}</span>
          <div class="leading-tight min-w-0 flex-1">
            <div class="text-[12.5px] font-semibold text-white/90 truncate">{{ adminName }}</div>
            <div class="text-[10.5px] text-white/35">超级管理员</div>
          </div>
          <button type="button" class="rail-logout" title="退出登录" aria-label="退出登录" @click="doLogout">
            <Icon name="logout" :size="14" />
          </button>
        </div>
      </div>
    </aside>

    <!-- ===== Main ===== -->
    <div class="flex-1 min-w-0 flex flex-col relative">
      <header class="admin-topbar sticky top-0 z-20 h-16 shrink-0 flex items-center gap-3 px-4 sm:px-6 lg:px-8">
        <button type="button" class="lg:hidden w-9 h-9 grid place-items-center rounded-xl bg-white border border-[var(--hairline)] text-[var(--fg-2)] hover:text-[var(--fg)]"
                aria-label="打开导航菜单" :aria-expanded="mobileNav" @click="mobileNav = true">
          <Icon name="menu" :size="18" />
        </button>
        <nav aria-label="面包屑" class="flex items-center gap-2.5 min-w-0">
          <span class="hidden sm:inline text-[13px] text-[var(--fg-3)]">管理后台</span>
          <span class="hidden sm:inline text-[var(--fg-faint)] text-xs">/</span>
          <span class="text-[14.5px] font-bold text-[var(--fg)] truncate tracking-tight">{{ currentLabel }}</span>
        </nav>

        <div class="flex-1"></div>

        <router-link to="/user" class="topbar-pill topbar-pill--accent hidden sm:inline-flex">
          <Icon name="spark" :size="14" /> 打开画图台
        </router-link>
        <router-link to="/" class="topbar-pill hidden md:inline-flex" title="返回网站首页">返回首页</router-link>
      </header>

      <main class="theme-text flex-1 overflow-y-auto overscroll-y-none [scrollbar-gutter:stable]">
        <div class="px-4 sm:px-6 lg:px-8 py-6 lg:py-7 max-w-[1520px] mx-auto w-full">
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
.admin-aside .brand-word { color: #fff !important; -webkit-text-stroke-color: #fff; }
.admin-aside {
  background:
    radial-gradient(120% 40% at 50% 0%, rgba(124, 58, 237, 0.22), transparent 70%),
    linear-gradient(180deg, #181221 0%, #120e1a 48%, #161120 100%);
  border-right: 1px solid rgba(12, 9, 20, 0.6);
  box-shadow: 1px 0 0 rgba(255, 255, 255, 0.03), 12px 0 40px -28px rgba(18, 14, 26, 0.45);
  color: rgba(255, 255, 255, 0.78);
  isolation: isolate;
}
.aside-glow {
  position: absolute;
  top: 64px; left: 0; right: 0; height: 260px;
  background: radial-gradient(80% 60% at 20% 0%, rgba(139, 92, 246, 0.08), transparent 75%);
  pointer-events: none;
}
.admin-nav::-webkit-scrollbar { width: 5px; }
.admin-nav::-webkit-scrollbar-thumb { background: rgba(255, 255, 255, 0.12); }

.admin-tag {
  display: inline-flex;
  align-items: center;
  height: 20px;
  padding: 0 7px;
  border-radius: 6px;
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.08em;
  color: #ddd6fe;
  background: rgba(139, 92, 246, 0.18);
  border: 1px solid rgba(167, 139, 250, 0.28);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.08);
}

.admin-link {
  position: relative;
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.53rem 0.85rem;
  border-radius: 11px;
  color: rgba(255, 255, 255, 0.64);
  font-weight: 500;
  border: 1px solid transparent;
  transition: background 0.16s ease, color 0.16s ease, box-shadow 0.16s ease, border-color 0.16s ease;
}
.admin-ico { color: rgba(255, 255, 255, 0.42); transition: color 0.16s ease; }
.admin-link:hover { background: rgba(255, 255, 255, 0.055); color: #fff; }
.admin-link:hover .admin-ico { color: #e9d5ff; }
.admin-link.active {
  color: #fff;
  font-weight: 650;
  background: linear-gradient(135deg, #8b5cf6 0%, #7c3aed 55%, #6d28d9 100%);
  border-color: rgba(255, 255, 255, 0.16);
  box-shadow: 0 10px 24px -10px rgba(124, 58, 237, 0.85), 0 2px 6px -2px rgba(124, 58, 237, 0.5), inset 0 1px 0 rgba(255, 255, 255, 0.28);
}
.admin-link.active .admin-ico { color: #fff; }
.admin-link.group-on:not(.active) { color: #e9d5ff; background: rgba(139, 92, 246, 0.11); }
.admin-link.group-on:not(.active) .admin-ico { color: #c4b5fd; }

.sub-wrap {
  margin-left: 1.15rem;
  padding-left: 0.45rem;
  border-left: 1px solid rgba(255, 255, 255, 0.08);
}
.admin-sublink {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.46rem 0.7rem;
  border-radius: 9px;
  color: rgba(255, 255, 255, 0.5);
  font-weight: 500;
  transition: background 0.14s ease, color 0.14s ease;
}
.sub-dot { width: 4px; height: 4px; border-radius: 999px; background: rgba(255, 255, 255, 0.25); transition: background 0.14s ease; }
.admin-sublink:hover { background: rgba(255, 255, 255, 0.05); color: #fff; }
.admin-sublink.active { color: #f5f3ff; background: rgba(139, 92, 246, 0.2); font-weight: 600; }
.admin-sublink.active .sub-dot { background: #a78bfa; box-shadow: 0 0 8px rgba(167, 139, 250, 0.8); }

.rail-user { background: rgba(255, 255, 255, 0.035); border: 1px solid rgba(255, 255, 255, 0.06); }
.rail-avatar {
  width: 30px; height: 30px; border-radius: 9px;
  display: grid; place-items: center;
  color: #fff; font-size: 12px; font-weight: 700;
  background: linear-gradient(135deg, #8b5cf6, #6d28d9);
  box-shadow: 0 4px 12px -4px rgba(124, 58, 237, 0.7), inset 0 1px 0 rgba(255, 255, 255, 0.25);
  flex-shrink: 0;
}
.rail-logout {
  width: 30px; height: 30px; border-radius: 9px;
  display: grid; place-items: center;
  color: #fca5a5; background: rgba(239, 68, 68, 0.14);
  border: 1px solid rgba(248, 113, 113, 0.2);
  cursor: pointer;
  transition: background 0.14s ease, color 0.14s ease, border-color 0.14s ease;
}
.rail-logout:hover { background: #dc2626; color: #fff; border-color: #dc2626; box-shadow: 0 4px 14px -4px rgba(220, 38, 38, 0.7); }

.qq-card {
  background: transparent;
  border: 1px solid rgba(255, 255, 255, 0.055);
  transition: background 0.15s ease, border-color 0.15s ease;
}
.qq-card:hover { background: rgba(255, 255, 255, 0.04); border-color: rgba(255, 255, 255, 0.12); }
.qq-badge { background: rgba(139, 92, 246, 0.2); color: #ddd6fe; border: 1px solid rgba(167, 139, 250, 0.2); }

.admin-topbar {
  background: rgb(244 244 247 / 0.78);
  -webkit-backdrop-filter: blur(18px) saturate(1.6);
  backdrop-filter: blur(18px) saturate(1.6);
  border-bottom: 1px solid rgba(24, 24, 27, 0.075);
}
.topbar-pill {
  align-items: center;
  gap: 6px;
  height: 34px;
  padding: 0 14px;
  border-radius: 999px;
  background: #fff;
  border: 1px solid rgba(24, 24, 27, 0.09);
  color: var(--fg-2);
  font-size: 12.5px;
  font-weight: 600;
  text-decoration: none;
  box-shadow: 0 1px 2px rgba(24, 24, 27, 0.04);
  transition: color .15s ease, border-color .15s ease, box-shadow .15s ease, background .15s ease;
}
.topbar-pill:hover { color: var(--accent-fg); border-color: rgb(124 58 237 / 0.32); box-shadow: 0 4px 14px -6px rgb(124 58 237 / 0.25); }
.topbar-pill--accent {
  color: var(--accent-fg);
  background: linear-gradient(135deg, rgb(139 92 246 / 0.13), rgb(124 58 237 / 0.08));
  border-color: rgb(124 58 237 / 0.25);
}
.topbar-pill--accent:hover { background: linear-gradient(135deg, #8b5cf6, #6d28d9); color: #fff; border-color: transparent; }

.fade-enter-active, .fade-leave-active { transition: opacity 0.12s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
</style>
