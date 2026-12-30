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
const avatarOpen = ref(false)

// v3 后台双栏导航：左侧 76px 窄图标栏 + 164px 二级菜单栏，现有路由全部保持不变
const navGroups = [
  {
    key: 'overview',
    label: '总览',
    icon: 'spark',
    items: [
      { label: '概览', to: '/admin/overview', icon: 'overview' },
    ],
  },
  {
    key: 'models',
    label: '模型',
    icon: 'image',
    items: [
      { label: '模型管理', to: '/admin/models', icon: 'models' },
      { label: '渠道管理', to: '/admin/channels', icon: 'plug' },
    ],
  },
  {
    key: 'users',
    label: '用户',
    icon: 'accounts',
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
    label: '内容',
    icon: 'files',
    items: [
      { label: '作品管理', to: '/admin/images', icon: 'files' },
      { label: '首页内容', to: '/admin/showcase', icon: 'image' },
      { label: '违禁词列表', to: '/admin/banned-words', icon: 'ban' },
      { label: '违禁词触发列表', to: '/admin/banned-word-hits', icon: 'ban' },
    ],
  },
  {
    key: 'system',
    label: '系统',
    icon: 'config',
    items: [
      { label: '日志管理', to: '/admin/logs', icon: 'log' },
      { label: '系统配置', to: '/admin/config', icon: 'config' },
    ],
  },
]

const activeGroup = computed(() =>
  navGroups.find((g) => g.items.some((it) => route.path.startsWith(it.to))) || navGroups[0],
)

const currentLabel = computed(() => route.meta?.label || '概览')
const adminName = computed(() => (auth.user?.name || auth.user?.email || '管理员').trim())
const adminAvatar = computed(() => Array.from(adminName.value)[0]?.toUpperCase() || 'A')

watch(() => route.path, () => {
  mobileNav.value = false
  avatarOpen.value = false
})

function onKeydown(e) {
  if (e.key === 'Escape') {
    mobileNav.value = false
    avatarOpen.value = false
  }
}
onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))

async function doLogout() {
  avatarOpen.value = false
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

    <!-- ===== Desktop Rail (76px) ===== -->
    <aside class="v3-rail hidden lg:flex" aria-label="后台主分组">
      <router-link to="/" class="rail-mark" title="返回首页">
        <img v-if="site.logo" :src="site.logo" :alt="site.title" class="w-full h-full object-cover rounded-[11px]" />
        <Logo v-else :size="36" />
      </router-link>

      <nav class="rail-nav">
        <router-link
          v-for="g in navGroups"
          :key="g.key"
          :to="g.items[0].to"
          class="rail-item"
          :class="{ on: activeGroup.key === g.key }"
          :title="g.label"
        >
          <Icon :name="g.icon" :size="19" />
          <span>{{ g.label }}</span>
        </router-link>
      </nav>

      <div class="rail-foot">
        <router-link to="/user" class="rail-item rail-item--sm" title="打开画图台">
          <Icon name="image" :size="17" />
          <span>画图</span>
        </router-link>
        <router-link to="/" class="rail-item rail-item--sm" title="返回前台首页">
          <Icon name="home" :size="17" />
          <span>前台</span>
        </router-link>
        <button
          type="button"
          class="rail-avatar"
          :class="{ open: avatarOpen }"
          title="管理员菜单"
          @click.stop="avatarOpen = !avatarOpen"
        >
          {{ adminAvatar }}
        </button>
      </div>
    </aside>

    <!-- ===== Desktop Secondary Sidebar (164px) ===== -->
    <aside class="v3-sub hidden lg:flex" aria-label="后台二级菜单">
      <div class="sub-head">
        <h4>{{ activeGroup.label }}</h4>
        <span class="admin-badge">后台</span>
      </div>

      <nav class="sub-nav">
        <router-link
          v-for="it in activeGroup.items"
          :key="it.to"
          :to="it.to"
          class="sub-item"
          active-class="on"
        >
          {{ it.label }}
        </router-link>
      </nav>

      <div class="sub-foot">
        <button type="button" class="qq-box" title="点击复制官方交流群号" @click="copyQqGroup">
          <div class="flex items-center justify-between gap-1">
            <span class="qq-tag">QQ 群</span>
            <span class="text-[10px] text-[var(--fg-3)]">{{ qqCopied ? '已复制 ✓' : '点击复制' }}</span>
          </div>
          <div class="text-[12px] font-mono font-bold text-[var(--fg)] tracking-wider mt-1 tabular-nums">{{ QQ_GROUP }}</div>
        </button>
      </div>
    </aside>

    <!-- 管理员头像弹出卡片 -->
    <transition name="pop">
      <div v-if="avatarOpen" class="rail-popover hidden lg:block" @click.stop>
        <div class="flex items-center gap-2.5 p-2">
          <span class="rail-avatar rail-avatar--lg">{{ adminAvatar }}</span>
          <div class="min-w-0">
            <div class="text-[13.5px] font-extrabold text-[#14131a] truncate">{{ adminName }}</div>
            <div class="text-[11px] text-[#918f9a]">超级管理员</div>
          </div>
        </div>
        <div class="menu-sep"></div>
        <router-link to="/user" class="menu-item">
          <Icon name="image" :size="15" /> 打开画图台
        </router-link>
        <router-link to="/" class="menu-item">
          <Icon name="home" :size="15" /> 返回前台首页
        </router-link>
        <router-link to="/settings" class="menu-item">
          <Icon name="config" :size="15" /> 个人设置
        </router-link>
        <div class="menu-sep"></div>
        <button type="button" class="menu-item menu-item--out w-full text-left" @click="doLogout">
          <Icon name="logout" :size="15" /> 退出登录
        </button>
      </div>
    </transition>

    <!-- 点击空白关闭菜单 -->
    <div v-if="avatarOpen" class="fixed inset-0 z-30" @click="avatarOpen = false"></div>

    <!-- ===== Mobile Topbar & Drawer ===== -->
    <header class="m-top lg:hidden">
      <button
        type="button"
        class="m-burger"
        aria-label="打开后台导航"
        :aria-expanded="mobileNav"
        @click="mobileNav = true"
      >
        <Icon name="menu" :size="19" />
      </button>
      <b class="text-[15.5px] font-extrabold text-[#14131a] truncate">{{ currentLabel }}</b>
      <span class="flex-1"></span>
      <router-link to="/user" class="m-pill">画图台</router-link>
      <router-link to="/" class="m-pill m-pill--ghost">前台</router-link>
    </header>

    <transition name="fade">
      <div v-if="mobileNav" class="fixed inset-0 z-40 bg-black/40 lg:hidden" @click="mobileNav = false"></div>
    </transition>
    <transition name="slide">
      <aside v-if="mobileNav" class="m-drawer lg:hidden" @click.stop>
        <div class="flex items-center gap-2.5 px-2 mb-3">
          <img v-if="site.logo" :src="site.logo" :alt="site.title" class="w-8 h-8 rounded-[10px] object-cover" />
          <Logo v-else :size="32" />
          <b class="brand-word text-[17px]">{{ site.title }}</b>
          <span class="admin-badge">后台</span>
          <button type="button" class="ml-auto w-8 h-8 grid place-items-center text-[var(--fg-3)]" aria-label="关闭" @click="mobileNav = false">
            <Icon name="close" :size="16" />
          </button>
        </div>

        <nav class="flex-1 overflow-y-auto space-y-3 pr-1">
          <div v-for="g in navGroups" :key="g.key">
            <div class="px-2.5 mb-1 text-[11px] font-bold tracking-wider text-[#918f9a]">{{ g.label }}</div>
            <div class="space-y-0.5">
              <router-link
                v-for="it in g.items"
                :key="it.to"
                :to="it.to"
                class="m-link"
                active-class="m-on"
              >
                <Icon :name="it.icon" :size="16" />
                <span>{{ it.label }}</span>
              </router-link>
            </div>
          </div>
        </nav>

        <div class="mt-3 pt-3 border-t border-[var(--hairline)] space-y-2">
          <button type="button" class="qq-box w-full text-left" @click="copyQqGroup">
            <div class="flex items-center justify-between">
              <span class="qq-tag">官方 QQ 群</span>
              <span class="text-[10px] text-[var(--fg-3)]">{{ qqCopied ? '已复制 ✓' : '点击复制' }}</span>
            </div>
            <div class="text-[12px] font-mono font-bold text-[var(--fg)] tracking-wider mt-1">{{ QQ_GROUP }}</div>
          </button>
          <div class="flex items-center gap-2.5 px-1.5">
            <span class="rail-avatar">{{ adminAvatar }}</span>
            <div class="min-w-0 flex-1">
              <div class="text-[13px] font-bold text-[#14131a] truncate">{{ adminName }}</div>
              <div class="text-[11px] text-[#918f9a]">超级管理员</div>
            </div>
            <button type="button" class="text-xs font-semibold text-rose-600 px-2 py-1 rounded-lg hover:bg-rose-50" @click="doLogout">退出</button>
          </div>
        </div>
      </aside>
    </transition>

    <!-- ===== Main ===== -->
    <main class="theme-text flex-1 min-w-0 overflow-y-auto overscroll-y-none [scrollbar-gutter:stable]">
      <div class="px-4 sm:px-6 lg:px-8 py-5 lg:py-6 max-w-[1520px] mx-auto w-full">
        <router-view v-slot="{ Component }">
          <transition name="fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </div>
    </main>
  </div>
</template>

<style scoped>
/* ===== v3 76px 窄图标栏 ===== */
.v3-rail {
  display: none;
  width: 76px;
  flex: none;
  flex-direction: column;
  align-items: center;
  padding: 14px 0 12px;
  background: #ffffff;
  border-right: 1px solid #e9e8ee;
  z-index: 35;
}
@media (min-width: 1024px) {
  .v3-rail { display: flex; }
}
.rail-mark {
  width: 36px;
  height: 36px;
  border-radius: 11px;
  display: grid;
  place-items: center;
  margin-bottom: 12px;
  flex: none;
  transition: transform 0.15s ease;
}
.rail-mark:hover { transform: scale(1.04); }

.rail-nav {
  flex: 1;
  min-height: 0;
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 3px;
  overflow-y: auto;
  scrollbar-width: none;
}
.rail-nav::-webkit-scrollbar { display: none; }

.rail-item {
  width: 60px;
  height: 54px;
  border-radius: 12px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  font-size: 11px;
  font-weight: 600;
  color: #57555f;
  text-decoration: none;
  flex: none;
  transition: background 0.15s ease, color 0.15s ease;
}
.rail-item:hover { background: #f3f3f6; color: #14131a; }
.rail-item.on { background: rgba(124, 58, 237, 0.09); color: #6d28d9; font-weight: 700; }
.rail-item--sm { height: 44px; font-size: 10.5px; }

.rail-foot {
  margin-top: auto;
  padding-top: 8px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  flex: none;
}
.rail-avatar {
  margin-top: 4px;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  border: 0;
  background: linear-gradient(135deg, #8b5cf6, #6d28d9);
  color: #fff;
  display: grid;
  place-items: center;
  font-size: 12px;
  font-weight: 800;
  cursor: pointer;
  flex: none;
  transition: transform 0.14s ease, box-shadow 0.14s ease;
}
.rail-avatar:hover, .rail-avatar.open { transform: scale(1.05); box-shadow: 0 0 0 3px rgba(124, 58, 237, 0.22); }
.rail-avatar--lg { width: 36px; height: 36px; font-size: 14px; cursor: default; margin-top: 0; }

/* ===== v3 164px 二级菜单栏 ===== */
.v3-sub {
  display: none;
  width: 164px;
  flex: none;
  flex-direction: column;
  background: #fcfcfd;
  border-right: 1px solid #e9e8ee;
  padding: 18px 10px 12px;
}
@media (min-width: 1024px) {
  .v3-sub { display: flex; }
}
.sub-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 10px 10px;
}
.sub-head h4 {
  font-size: 12px;
  font-weight: 700;
  color: #918f9a;
  letter-spacing: 0.06em;
}
.admin-badge {
  display: inline-flex;
  align-items: center;
  height: 18px;
  padding: 0 6px;
  border-radius: 6px;
  font-size: 10px;
  font-weight: 700;
  background: rgba(124, 58, 237, 0.09);
  color: #6d28d9;
}
.sub-nav {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.sub-item {
  height: 36px;
  display: flex;
  align-items: center;
  padding: 0 11px;
  border-radius: 10px;
  font-size: 13px;
  font-weight: 600;
  color: #57555f;
  text-decoration: none;
  transition: background 0.14s ease, color 0.14s ease;
}
.sub-item:hover { background: #f3f3f6; color: #14131a; }
.sub-item.on { background: rgba(124, 58, 237, 0.09); color: #6d28d9; font-weight: 700; }

.sub-foot { margin-top: auto; padding-top: 10px; }
.qq-box {
  width: 100%;
  padding: 9px 10px;
  border-radius: 11px;
  border: 1px solid #e9e8ee;
  background: #ffffff;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s ease, background 0.15s ease;
}
.qq-box:hover { border-color: rgba(124, 58, 237, 0.35); background: #faf8ff; }
.qq-tag {
  display: inline-flex; align-items: center; height: 18px; padding: 0 6px; border-radius: 5px;
  background: rgba(124, 58, 237, 0.09); color: #6d28d9; font-size: 10px; font-weight: 700;
}

/* 管理员头像菜单 */
.rail-popover {
  position: fixed;
  left: 84px;
  bottom: 14px;
  width: 224px;
  padding: 8px;
  border-radius: 16px;
  background: #fff;
  border: 1px solid #e9e8ee;
  box-shadow: 0 24px 50px -18px rgba(20, 10, 50, 0.35);
  z-index: 50;
}
.menu-item {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 36px;
  padding: 0 11px;
  border-radius: 10px;
  font-size: 13px;
  font-weight: 600;
  color: #57555f;
  background: transparent;
  border: 0;
  text-decoration: none;
  cursor: pointer;
  transition: background 0.14s ease, color 0.14s ease;
}
.menu-item:hover { background: rgba(124, 58, 237, 0.09); color: #6d28d9; }
.menu-item--out { color: #c2362b; }
.menu-item--out:hover { background: rgba(239, 68, 68, 0.09); color: #c2362b; }
.menu-sep { height: 1px; background: #e9e8ee; margin: 6px 4px; }

/* ===== 移动端 ===== */
.m-top {
  height: 54px;
  flex: none;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 14px;
  background: #fff;
  border-bottom: 1px solid #e9e8ee;
}
@media (min-width: 1024px) {
  .m-top { display: none; }
}
.m-burger {
  width: 34px; height: 34px; border-radius: 9px; border: 0; background: transparent;
  color: #14131a; display: grid; place-items: center;
}
.m-pill {
  display: inline-flex; align-items: center; height: 30px; padding: 0 11px; border-radius: 9px;
  background: rgba(124, 58, 237, 0.09); color: #6d28d9; font-size: 12px; font-weight: 700; text-decoration: none;
}
.m-pill--ghost { background: #f3f3f5; color: #57555f; }

.m-drawer {
  position: fixed;
  left: 0;
  top: 0;
  bottom: 0;
  width: 272px;
  z-index: 45;
  background: #fff;
  padding: 16px 12px;
  display: flex;
  flex-direction: column;
  box-shadow: 24px 0 60px -20px rgba(20, 10, 50, 0.35);
}
.m-link {
  display: flex;
  align-items: center;
  gap: 11px;
  height: 39px;
  padding: 0 12px;
  border-radius: 10px;
  font-size: 13.5px;
  font-weight: 600;
  color: #57555f;
  text-decoration: none;
  transition: background 0.14s ease, color 0.14s ease;
}
.m-link:hover { background: #f3f3f5; color: #14131a; }
.m-link.m-on { background: rgba(124, 58, 237, 0.09); color: #6d28d9; font-weight: 700; }

.pop-enter-active, .pop-leave-active { transition: opacity 0.15s ease, transform 0.15s ease; }
.pop-enter-from, .pop-leave-to { opacity: 0; transform: translateY(4px); }
.fade-enter-active, .fade-leave-active { transition: opacity 0.14s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
.slide-enter-active, .slide-leave-active { transition: transform 0.2s ease; }
.slide-enter-from, .slide-leave-to { transform: translateX(-100%); }
</style>
