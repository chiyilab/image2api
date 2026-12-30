<script setup>
import { computed, ref, watch, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { auth, isAuthed, isAdmin, openLogin, openRegister, logout } from '../auth'
import { site } from '../site'
import Icon from '../components/Icon.vue'
import Logo from '../components/Logo.vue'
import { points, pointsLabel } from '../credits'
import { announcement, openAnnouncement } from '../announcement'

const route = useRoute()

// v3 76px 窄图标侧栏：仅保留主入口（首页/画图/画布/图片/文档/关于），
// 日志/邀请/订单/设置/后台收在左下角头像悬浮菜单；移动端抽屉保留完整导航。
const railNav = computed(() => {
  const items = [{ to: '/', label: '首页', icon: 'home', exact: true }]
  if (isAuthed()) {
    items.push({ to: '/user', label: '画图', icon: 'image' })
    items.push({ to: '/canvas', label: '画布', icon: 'layers' })
    items.push({ to: '/logs', label: '图片', icon: 'files' })
  }
  items.push({ to: '/docs', label: '文档', icon: 'book' })
  items.push({ to: '/about', label: '关于', icon: 'info' })
  return items
})

const nav = computed(() => {
  const items = [{ to: '/', label: '首页', icon: 'home', exact: true }]
  if (isAuthed()) {
    items.push({ to: '/user', label: '画图', icon: 'image' })
    items.push({ to: '/canvas', label: '画布', icon: 'layers' })
    items.push({ to: '/logs', label: '图片', icon: 'files' })
    items.push({ to: '/mylogs', label: '日志', icon: 'log' })
    items.push({ to: '/invite', label: '邀请', icon: 'team' })
    items.push({ to: '/orders', label: '订单', icon: 'receipt' })
    items.push({ to: '/settings', label: '设置', icon: 'config' })
  }
  items.push({ to: '/docs', label: '文档', icon: 'book' })
  items.push({ to: '/about', label: '关于', icon: 'info' })
  return items
})

// 头像弹出菜单保留快捷入口与退出登录
const userMenu = [
  { to: '/mylogs', label: '生成日志', icon: 'log' },
  { to: '/invite', label: '邀请返利', icon: 'team' },
  { to: '/orders', label: '订单', icon: 'receipt' },
  { to: '/settings', label: '设置', icon: 'config' },
]

const menuOpen = ref(false)     // avatar popover
const mobileOpen = ref(false)   // mobile drawer
watch(() => route.fullPath, () => { menuOpen.value = false; mobileOpen.value = false })

function onKeydown(e) {
  if (e.key === 'Escape') { menuOpen.value = false; mobileOpen.value = false }
}
onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))

const credits = computed(() => Number(auth.user?.credits || 0))
const creditsNum = computed(() => points(credits.value).toLocaleString('en-US'))
const creditsLabel = computed(() => pointsLabel(credits.value))
const displayName = computed(() => {
  const n = (auth.user?.name || '').trim()
  if (n) return n
  const e = (auth.user?.email || '').trim()
  return e ? e.split('@')[0] : '我的'
})
const avatarChar = computed(() => Array.from(displayName.value)[0]?.toUpperCase() || '?')
const currentLabel = computed(() => route.meta?.label || site.title || '首页')
const isHome = computed(() => route.path === '/')
const isFullBleed = computed(() => route.path === '/' || route.path === '/user')

async function onLogout() {
  menuOpen.value = false
  mobileOpen.value = false
  await logout()
}
</script>

<template>
  <div class="theme-x min-h-screen flex flex-col md:flex-row bg-[var(--app-bg)] text-[color:var(--fg-2)] selection:bg-violet-500/20">

    <!-- ===== Desktop: v3 76px 窄图标侧边栏 ===== -->
    <aside class="v3-rail hidden md:flex" aria-label="主导航">
      <router-link to="/" class="rail-mark" :title="site.title">
        <img v-if="site.logo" :src="site.logo" :alt="site.title" class="w-full h-full object-cover rounded-[11px]" />
        <Logo v-else :size="36" />
      </router-link>

      <nav class="rail-nav">
        <router-link
          v-for="n in railNav"
          :key="n.to"
          :to="n.to"
          :exact-active-class="n.exact ? 'on' : ''"
          :active-class="n.exact ? '' : 'on'"
          class="rail-item"
          :title="n.label"
        >
          <Icon :name="n.icon" :size="18" />
          <span>{{ n.label }}</span>
        </router-link>
      </nav>

      <div class="rail-foot">
        <button
          v-if="isAuthed() && announcement.content.trim()"
          type="button"
          class="rail-bell"
          title="公告"
          aria-label="公告"
          @click="openAnnouncement"
        >
          <span class="bell-dot" aria-hidden="true"></span>
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"/><path d="M13.73 21a2 2 0 0 1-3.46 0"/></svg>
        </button>

        <template v-if="isAuthed()">
          <router-link to="/settings" class="rail-credits" :title="`当前余额：${creditsLabel}`">
            {{ creditsNum }}
          </router-link>
          <button
            type="button"
            class="rail-avatar"
            :class="{ open: menuOpen }"
            title="个人菜单"
            @click.stop="menuOpen = !menuOpen"
          >
            {{ avatarChar }}
          </button>
        </template>
        <template v-else>
          <button type="button" class="rail-login" @click="openLogin('/user')">登录</button>
          <button type="button" class="rail-reg" @click="openRegister('', '/user')">注册</button>
        </template>
      </div>
    </aside>

    <!-- 桌面头像弹出卡片（v3 位置：left 84px bottom 14px） -->
    <transition name="pop">
      <div v-if="menuOpen" class="rail-popover hidden md:block" @click.stop>
        <div class="menu-head">
          <span class="rail-avatar rail-avatar--lg">{{ avatarChar }}</span>
          <div class="min-w-0">
            <div class="menu-name">{{ displayName }}</div>
            <div v-if="auth.user?.email" class="menu-mail">{{ auth.user.email }}</div>
          </div>
        </div>
        <router-link to="/settings" class="menu-balance">
          <span class="mb-label">余额</span>
          <span class="mb-val">{{ creditsLabel }}</span>
          <span class="mb-go">充值 →</span>
        </router-link>
        <router-link v-for="m in userMenu" :key="m.to" :to="m.to" class="menu-item">
          <Icon :name="m.icon" :size="15" /> {{ m.label }}
        </router-link>
        <router-link v-if="isAdmin()" to="/admin/overview" class="menu-item">
          <Icon name="shield" :size="15" /> 管理后台
        </router-link>
        <div class="menu-sep"></div>
        <button type="button" class="menu-item menu-item--out w-full text-left" @click="onLogout">
          <Icon name="logout" :size="15" /> 退出登录
        </button>
      </div>
    </transition>

    <!-- ===== Mobile: v3 顶部栏 + 抽屉侧边栏 ===== -->
    <header class="m-top md:hidden">
      <button
        type="button"
        class="m-burger"
        aria-label="打开导航菜单"
        :aria-expanded="mobileOpen"
        @click.stop="mobileOpen = !mobileOpen"
      >
        <Icon :name="mobileOpen ? 'close' : 'menu'" :size="19" />
      </button>

      <router-link v-if="isHome" to="/" class="m-brand">
        <img v-if="site.logo" :src="site.logo" :alt="site.title" class="w-7 h-7 rounded-lg object-cover" />
        <Logo v-else :size="28" />
        <span class="brand-word text-[17px]">{{ site.title }}</span>
      </router-link>
      <b v-else class="m-title">{{ currentLabel }}</b>

      <span class="flex-1"></span>

      <button
        v-if="isAuthed() && announcement.content.trim()"
        type="button"
        class="m-bell"
        aria-label="公告"
        @click="openAnnouncement"
      >
        <span class="bell-dot" aria-hidden="true"></span>
        <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"/><path d="M13.73 21a2 2 0 0 1-3.46 0"/></svg>
      </button>

      <template v-if="isAuthed()">
        <router-link to="/settings" class="m-bal">
          <Icon name="spark" :size="12" />
          <span>{{ creditsNum }}</span>
        </router-link>
      </template>
      <template v-else>
        <button type="button" class="m-login" @click="openLogin('/user')">登录</button>
      </template>
    </header>

    <!-- Mobile 抽屉 -->
    <transition name="fade">
      <div v-if="mobileOpen" class="fixed inset-0 z-40 bg-black/40 md:hidden" @click="mobileOpen = false"></div>
    </transition>
    <transition name="slide">
      <aside v-if="mobileOpen" class="m-drawer md:hidden" @click.stop>
        <div class="flex items-center gap-2.5 px-2 mb-3">
          <img v-if="site.logo" :src="site.logo" :alt="site.title" class="w-8 h-8 rounded-[10px] object-cover" />
          <Logo v-else :size="32" />
          <b class="brand-word text-[17px]">{{ site.title }}</b>
          <button type="button" class="ml-auto w-8 h-8 grid place-items-center text-[var(--fg-3)]" @click="mobileOpen = false" aria-label="关闭">
            <Icon name="close" :size="16" />
          </button>
        </div>

        <nav class="flex-1 overflow-y-auto space-y-0.5">
          <router-link
            v-for="n in nav"
            :key="n.to"
            :to="n.to"
            :exact-active-class="n.exact ? 'm-on' : ''"
            :active-class="n.exact ? '' : 'm-on'"
            class="m-link"
          >
            <Icon :name="n.icon" :size="17" />
            <span>{{ n.label }}</span>
          </router-link>
          <router-link v-if="isAdmin()" to="/admin/overview" class="m-link">
            <Icon name="shield" :size="17" />
            <span>管理后台</span>
          </router-link>
        </nav>

        <div v-if="isAuthed()" class="mt-3 pt-3 border-t border-[var(--hairline)] space-y-2.5">
          <div class="m-bal-card">
            <div class="text-[11px] text-[var(--fg-3)] font-semibold">积分余额</div>
            <div class="flex items-center justify-between mt-1">
              <b class="text-xl font-extrabold text-[var(--fg)] tabular-nums">{{ creditsNum }}</b>
              <router-link to="/settings" class="m-topup">充值</router-link>
            </div>
          </div>
          <div class="flex items-center gap-2.5 px-1.5">
            <span class="rail-avatar">{{ avatarChar }}</span>
            <div class="min-w-0 flex-1">
              <div class="text-[13px] font-bold text-[var(--fg)] truncate">{{ displayName }}</div>
              <div v-if="auth.user?.email" class="text-[11px] text-[var(--fg-3)] truncate">{{ auth.user.email }}</div>
            </div>
            <button type="button" class="text-xs font-semibold text-rose-600 px-2 py-1 rounded-lg hover:bg-rose-50" @click="onLogout">退出</button>
          </div>
        </div>
        <div v-else class="mt-3 pt-3 border-t border-[var(--hairline)] flex gap-2">
          <button type="button" class="btn-soft flex-1 justify-center !h-9" @click="mobileOpen = false; openLogin('/user')">登录</button>
          <button type="button" class="btn-primary flex-1 justify-center !h-9" @click="mobileOpen = false; openRegister('', '/user')">注册</button>
        </div>
      </aside>
    </transition>

    <!-- 点击空白关闭头像菜单 -->
    <div v-if="menuOpen" class="fixed inset-0 z-30" @click="menuOpen = false"></div>

    <!-- ===== Main content ===== -->
    <main :class="['flex-1 min-w-0 relative z-10', isFullBleed ? 'p-0' : 'px-4 py-5 md:px-7 md:py-6']">
      <div :class="isFullBleed ? '' : 'max-w-[1440px] mx-auto w-full'">
        <router-view v-slot="{ Component, route: viewRoute }">
          <component :is="Component" v-if="viewRoute.path === '/canvas'" />
          <transition v-else name="fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </div>
    </main>
  </div>
</template>

<style scoped>
/* ===== v3 76px 窄图标侧栏 ===== */
.v3-rail {
  display: none;
  position: sticky;
  top: 0;
  height: 100vh;
  width: 76px;
  flex: none;
  flex-direction: column;
  align-items: center;
  padding: 14px 0 12px;
  background: var(--surface-solid, #ffffff);
  border-right: 1px solid #e9e8ee;
  z-index: 35;
}
@media (min-width: 768px) {
  .v3-rail { display: flex; }
}

.rail-mark {
  width: 36px;
  height: 36px;
  border-radius: 11px;
  display: grid;
  place-items: center;
  margin-bottom: 10px;
  flex: none;
  transition: transform 0.15s ease;
}
.rail-mark:hover { transform: scale(1.04); }

.rail-nav {
  flex: 1;
  min-height: 0;
  width: 100%;
  overflow-y: auto;
  scrollbar-width: none;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
  padding: 2px 0;
}
.rail-nav::-webkit-scrollbar { display: none; }

.rail-item {
  width: 60px;
  height: 46px;
  border-radius: 12px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 3px;
  font-size: 11px;
  font-weight: 600;
  color: #57555f;
  text-decoration: none;
  flex: none;
  transition: background 0.15s ease, color 0.15s ease;
}
.rail-item:hover { background: #f3f3f6; color: #14131a; }
.rail-item.on { background: rgba(124, 58, 237, 0.09); color: #6d28d9; font-weight: 700; }
.rail-item--admin { color: #6d28d9; }

.rail-foot {
  margin-top: auto;
  padding-top: 8px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 7px;
  flex: none;
}
.rail-bell {
  position: relative;
  width: 34px;
  height: 34px;
  border-radius: 10px;
  border: 0;
  background: transparent;
  color: #57555f;
  display: grid;
  place-items: center;
  cursor: pointer;
  transition: background 0.14s ease, color 0.14s ease;
}
.rail-bell:hover { background: rgba(124, 58, 237, 0.09); color: #6d28d9; }
.bell-dot {
  position: absolute;
  top: 6px;
  right: 7px;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #7c3aed;
  box-shadow: 0 0 0 2px #fff;
}

.rail-credits {
  font-size: 11.5px;
  font-weight: 800;
  color: #6d28d9;
  font-variant-numeric: tabular-nums;
  text-decoration: none;
  padding: 2px 6px;
  border-radius: 6px;
  transition: background 0.14s ease;
}
.rail-credits:hover { background: rgba(124, 58, 237, 0.09); }

.rail-avatar {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  border: 0;
  background: linear-gradient(135deg, #8b5cf6, #6d28d9);
  color: #fff;
  display: grid;
  place-items: center;
  font-size: 12.5px;
  font-weight: 800;
  cursor: pointer;
  flex: none;
  box-shadow: 0 6px 14px -6px rgba(124, 58, 237, 0.6);
  transition: transform 0.14s ease, box-shadow 0.14s ease;
}
.rail-avatar:hover, .rail-avatar.open { transform: scale(1.05); box-shadow: 0 0 0 3px rgba(124, 58, 237, 0.22); }
.rail-avatar--lg { width: 38px; height: 38px; font-size: 15px; cursor: default; box-shadow: none; }

.rail-login {
  width: 56px;
  height: 32px;
  border: 0;
  border-radius: 10px;
  background: linear-gradient(135deg, #8b5cf6 0%, #7c3aed 52%, #6d28d9 100%);
  color: #fff;
  font-size: 12px;
  font-weight: 700;
  cursor: pointer;
  box-shadow: 0 8px 16px -10px rgba(124, 58, 237, 0.85);
}
.rail-login:hover { filter: brightness(1.06); }
.rail-reg {
  width: 56px;
  height: 28px;
  border: 1px solid #e9e8ee;
  border-radius: 9px;
  background: #fff;
  color: #57555f;
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;
}
.rail-reg:hover { color: #6d28d9; border-color: rgba(124, 58, 237, 0.35); }

/* 头像弹出卡片 */
.rail-popover {
  position: fixed;
  left: 84px;
  bottom: 14px;
  width: 244px;
  padding: 8px;
  border-radius: 16px;
  background: #fff;
  border: 1px solid #e9e8ee;
  box-shadow: 0 24px 50px -18px rgba(20, 10, 50, 0.35);
  z-index: 50;
}
.menu-head { display: flex; align-items: center; gap: 10px; padding: 8px; }
.menu-name { font-size: 13.5px; font-weight: 800; color: #14131a; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.menu-mail { margin-top: 2px; font-size: 11px; color: #918f9a; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.menu-balance {
  display: flex;
  align-items: baseline;
  gap: 6px;
  margin: 4px 0 6px;
  padding: 10px 12px;
  border-radius: 12px;
  background: #f3f3f5;
  text-decoration: none;
  transition: background 0.14s ease;
}
.menu-balance:hover { background: #ede9fe; }
.mb-label { font-size: 11.5px; font-weight: 600; color: #57555f; }
.mb-val { font-size: 18px; font-weight: 800; color: #14131a; font-variant-numeric: tabular-nums; }
.mb-go { margin-left: auto; font-size: 12px; font-weight: 700; color: #6d28d9; }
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

/* ===== 移动端顶栏 & 抽屉 ===== */
.m-top {
  position: sticky;
  top: 0;
  z-index: 35;
  height: 54px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 14px;
  background: #fff;
  border-bottom: 1px solid #e9e8ee;
}
@media (min-width: 768px) {
  .m-top { display: none; }
}
.m-burger {
  width: 34px;
  height: 34px;
  border-radius: 9px;
  border: 0;
  background: transparent;
  color: #14131a;
  display: grid;
  place-items: center;
}
.m-brand { display: inline-flex; align-items: center; gap: 8px; text-decoration: none; }
.m-title { font-size: 15.5px; font-weight: 800; color: #14131a; }
.m-bell {
  position: relative;
  width: 32px;
  height: 32px;
  border: 0;
  background: transparent;
  color: #57555f;
  display: grid;
  place-items: center;
}
.m-bal {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 30px;
  padding: 0 11px;
  border-radius: 999px;
  background: rgba(124, 58, 237, 0.09);
  color: #6d28d9;
  font-size: 12px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  text-decoration: none;
}
.m-login {
  height: 32px;
  padding: 0 14px;
  border: 0;
  border-radius: 9px;
  background: linear-gradient(135deg, #8b5cf6, #6d28d9);
  color: #fff;
  font-size: 12.5px;
  font-weight: 700;
}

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
  height: 41px;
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
.m-bal-card {
  background: #f3f3f5;
  border-radius: 13px;
  padding: 11px 12px;
}
.m-topup {
  display: inline-flex;
  align-items: center;
  height: 28px;
  padding: 0 12px;
  border-radius: 8px;
  background: linear-gradient(135deg, #8b5cf6, #6d28d9);
  color: #fff;
  font-size: 12px;
  font-weight: 700;
  text-decoration: none;
}

.pop-enter-active, .pop-leave-active { transition: opacity 0.15s ease, transform 0.15s ease; }
.pop-enter-from, .pop-leave-to { opacity: 0; transform: translateY(4px); }
.fade-enter-active, .fade-leave-active { transition: opacity 0.16s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
.slide-enter-active, .slide-leave-active { transition: transform 0.2s ease; }
.slide-enter-from, .slide-leave-to { transform: translateX(-100%); }
</style>
