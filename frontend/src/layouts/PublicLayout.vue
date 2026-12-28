<script setup>
import { computed, ref, watch, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { auth, isAuthed, isAdmin, openLogin, openRegister, logout } from '../auth'
import { site } from '../site'
import Icon from '../components/Icon.vue'
import Logo from '../components/Logo.vue'
import { pointsLabel } from '../credits'
import { announcement, openAnnouncement } from '../announcement'

const route = useRoute()

// Top-bar links. 画图/图片 only show once signed in; everything else a
// signed-in user needs lives in the avatar menu so the bar stays short.
const nav = computed(() => {
  const items = [{ to: '/', label: '首页', icon: 'home' }]
  if (isAuthed()) {
    items.push({ to: '/user', label: '画图', icon: 'spark' })
    items.push({ to: '/canvas', label: '画布', icon: 'layers' })
    items.push({ to: '/logs', label: '图片', icon: 'image' })
  }
  items.push({ to: '/docs', label: '文档', icon: 'book' })
  items.push({ to: '/about', label: '关于', icon: 'info' })
  return items
})

// Avatar menu — only the surfaces the top nav doesn't already expose
// (画图/图片 live in the bar, so they're intentionally left out here).
const userMenu = [
  { to: '/mylogs', label: '生成日志', icon: 'log' },
  { to: '/invite', label: '邀请返利', icon: 'team' },
  { to: '/orders', label: '订单', icon: 'receipt' },
  { to: '/settings', label: '设置', icon: 'config' },
]

const menuOpen = ref(false)     // avatar dropdown
const mobileOpen = ref(false)   // hamburger panel
watch(() => route.fullPath, () => { menuOpen.value = false; mobileOpen.value = false })

// 悬浮胶囊顶栏：静止时浮在页面上方（999px 圆角），滚动后展开为通栏。
const scrolled = ref(false)
function onScroll() { scrolled.value = window.scrollY > 4 }
onMounted(() => { onScroll(); window.addEventListener('scroll', onScroll, { passive: true }) })
onUnmounted(() => window.removeEventListener('scroll', onScroll))

// credits — the logged-in user's real server-side balance (auth.user.credits)
const credits = computed(() => Number(auth.user?.credits || 0))
const creditsLabel = computed(() => pointsLabel(credits.value))
const avatarChar = computed(() => Array.from(displayName.value)[0]?.toUpperCase() || '?')
const displayName = computed(() => {
  const n = (auth.user?.name || '').trim()
  if (n) return n
  const e = (auth.user?.email || '').trim()
  return e ? e.split('@')[0] : '我的'
})

// The home page paints its own full-bleed hero; other pages keep the padded
// shell.
const isHome = computed(() => route.path === '/')

// CanvasView's root is a <Teleport to="body"> — keep it outside the
// out-in transition so leaving the canvas cannot stall the next page.

async function onLogout() {
  menuOpen.value = false
  await logout()
}
</script>

<template>
  <div class="theme-x min-h-screen bg-[var(--app-bg)] text-[color:var(--fg-2)] selection:bg-violet-500/20"
       :class="{ 'home-bg': isHome }">
    <!-- ===== Top bar：通栏毛玻璃 + 底部细线 + 文字下划线指示 ===== -->
    <header class="top-nav fixed top-0 inset-x-0 z-40" :class="{ scrolled }">
      <div class="nav-inner mx-auto flex items-center">
        <!-- brand -->
        <router-link to="/" class="brand-lock flex items-center shrink-0">
          <img v-if="site.logo" :src="site.logo" :alt="site.title" class="w-8 h-8 object-contain" />
          <Logo v-else :size="30" />
          <span class="brand-word">{{ site.title }}</span>
          <Icon name="spark" :size="11" class="brand-spark" aria-hidden="true" />
        </router-link>

        <!-- links (desktop)：纯文字 + 底部紫色指示条 -->
        <nav class="nav-links hidden md:flex items-center" aria-label="主导航">
          <router-link v-for="n in nav" :key="n.to" :to="n.to"
                       :exact-active-class="n.to === '/' ? 'on' : ''"
                       :active-class="n.to === '/' ? '' : 'on'"
                       class="top-link">{{ n.label }}</router-link>
        </nav>

        <!-- 右侧操作区 -->
        <div class="nav-actions ml-auto flex items-center">
          <button v-if="isAuthed() && announcement.content.trim()" type="button"
                  @click="openAnnouncement" class="icon-btn nav-ann" title="公告" aria-label="公告">
            <span class="ann-dot" aria-hidden="true"></span>
            <svg class="w-[17px] h-[17px]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 11l18-7-4 14-6-3-3 4-1-6z"/></svg>
          </button>

          <!-- 游客 -->
          <template v-if="!isAuthed()">
            <button type="button" class="login-ghost" @click="openLogin('/user')">登录</button>
            <button type="button" class="cta-btn" @click="openRegister('', '/user')">
              <span>免费创作</span>
              <Icon name="arrow" :size="14" class="cta-arrow" />
            </button>
          </template>

          <!-- 已登录：余额文字链 + 无边框头像菜单 -->
          <div v-else class="relative flex items-center gap-3">
            <router-link to="/settings" class="credits-link" title="余额与充值">
              <Icon name="wallet" :size="14" />
              <span>{{ creditsLabel }}</span>
            </router-link>
            <button type="button" class="name-btn" :class="{ open: menuOpen }" @click.stop="menuOpen = !menuOpen" title="我的">
              <span class="avatar">{{ avatarChar }}</span>
              <span class="name-txt">{{ displayName }}</span>
              <Icon name="chevron" :size="13" class="name-caret" :class="{ 'rotate-180': menuOpen }" />
            </button>
            <transition name="pop">
              <div v-if="menuOpen" class="menu" @click.stop>
                <div class="menu-head">
                  <span class="avatar avatar--lg">{{ avatarChar }}</span>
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
          </div>

          <!-- hamburger -->
          <button type="button" class="icon-btn hamburger" :class="{ open: mobileOpen }" @click.stop="mobileOpen = !mobileOpen" aria-label="菜单">
            <Icon :name="mobileOpen ? 'close' : 'menu'" :size="19" />
          </button>
        </div>
      </div>

      <!-- mobile sheet：贴顶栏全宽展开 -->
      <transition name="drop">
        <div v-if="mobileOpen" class="mobile-panel md:hidden">
          <div class="mobile-panel__in">
            <router-link v-for="n in nav" :key="n.to" :to="n.to"
                         :exact-active-class="n.to === '/' ? 'm-on' : ''"
                         :active-class="n.to === '/' ? '' : 'm-on'"
                         class="m-link">
              <Icon :name="n.icon" :size="15" /> <span>{{ n.label }}</span>
            </router-link>
            <template v-if="isAuthed()">
              <div class="menu-sep"></div>
              <router-link v-for="m in userMenu" :key="m.to" :to="m.to" active-class="m-on" class="m-link">
                <Icon :name="m.icon" :size="15" /> <span>{{ m.label }}</span>
              </router-link>
              <router-link v-if="isAdmin()" to="/admin/overview" class="m-link">
                <Icon name="shield" :size="15" /> <span>管理后台</span>
              </router-link>
            </template>
            <template v-else>
              <div class="menu-sep"></div>
              <button type="button" class="m-link w-full text-left" @click="mobileOpen = false; openLogin('/user')">
                <Icon name="key" :size="15" /> <span>登录已有账号</span>
              </button>
            </template>
          </div>
        </div>
      </transition>
    </header>

    <!-- click-away for the dropdowns -->
    <div v-if="menuOpen || mobileOpen" class="fixed inset-0 z-30"
         @click="menuOpen = false; mobileOpen = false"></div>

    <!-- ===== Main column ===== -->
    <div class="relative">

      <main :class="['relative z-10 mx-auto max-w-[1400px] pb-24',
                     isHome ? 'pt-0 px-0' : 'px-4 md:px-8 pt-[96px]']">
        <router-view v-slot="{ Component, route: viewRoute }">
          <component :is="Component" v-if="viewRoute.path === '/canvas'" />
          <transition v-else name="fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </main>
    </div>
  </div>
</template>

<style scoped>
/* 通栏毛玻璃顶栏：底部 1px 细线划分结构，左右边距与首页 1200px 栅格严格对齐 */
.top-nav {
  pointer-events: auto;
  background: rgba(255, 255, 255, 0.86);
  -webkit-backdrop-filter: blur(20px) saturate(1.6);
  backdrop-filter: blur(20px) saturate(1.6);
  border-bottom: 1px solid rgba(24, 24, 27, 0.09);
  transition: background 0.2s ease, border-color 0.2s ease, box-shadow 0.2s ease;
}
.top-nav.scrolled {
  background: rgba(255, 255, 255, 0.96);
  border-bottom-color: rgba(24, 24, 27, 0.1);
  box-shadow: 0 12px 32px -20px rgba(24, 24, 27, 0.18);
}
.nav-inner {
  height: 68px;
  width: min(1200px, calc(100% - 48px));
}
html.dark .top-nav { background: rgba(22, 17, 35, 0.9); border-bottom-color: rgba(255, 255, 255, 0.08); }
html.dark .top-nav.scrolled { background: rgba(22, 17, 35, 0.97); }

/* 品牌 */
.brand-lock { gap: 9px; text-decoration: none; }
.brand-word {
  font-size: 19px;
  font-weight: 800;
  letter-spacing: -0.025em;
  color: var(--fg);
}
.brand-spark { color: #7c3aed; margin-left: -3px; align-self: flex-start; margin-top: 3px; }

/* 纯文字导航 + 底部指示条（无任何底色块） */
.nav-links {
  height: 100%;
  margin-left: 40px;
  gap: 6px;
}
.top-link {
  position: relative;
  display: inline-flex;
  align-items: center;
  height: 100%;
  padding: 0 12px;
  font-size: 14px;
  font-weight: 550;
  color: #57525f;
  text-decoration: none;
  white-space: nowrap;
  transition: color 0.16s ease;
}
.top-link:hover { color: #18181b; }
.top-link::after {
  content: '';
  position: absolute;
  left: 12px;
  right: 12px;
  bottom: -1px;
  height: 3px;
  border-radius: 2px 2px 0 0;
  background: linear-gradient(90deg, #8b5cf6, #6d28d9);
  opacity: 0;
  transform: scaleX(0.4);
  transition: opacity 0.18s ease, transform 0.22s ease;
}
.top-link.on { color: #6d28d9; font-weight: 700; }
.top-link.on::after { opacity: 1; transform: scaleX(1); }
html.dark .top-link { color: #b8b0cc; }
html.dark .top-link:hover { color: #fff; }
html.dark .top-link.on { color: #c4b5fd; }

/* 右侧操作区 */
.nav-actions { gap: 14px; }
.icon-btn {
  position: relative;
  width: 34px;
  height: 34px;
  border-radius: 8px;
  border: 0;
  display: grid;
  place-items: center;
  color: #52525b;
  background: transparent;
  cursor: pointer;
  transition: color 0.15s ease, background 0.15s ease;
}
.icon-btn:hover, .icon-btn.open { color: #6d28d9; background: #f4f2f9; }
.nav-ann { color: #6d28d9; }
.ann-dot {
  position: absolute;
  top: 6px;
  right: 6px;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #7c3aed;
  box-shadow: 0 0 0 2px #fff;
}

/* 游客：极简文字登录 + 圆角矩形主按钮 */
.login-ghost {
  padding: 6px 2px;
  border: 0;
  background: transparent;
  color: #3f3f46;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: color 0.15s ease;
}
.login-ghost:hover { color: #6d28d9; }
.cta-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 38px;
  padding: 0 17px;
  border: none;
  border-radius: 10px;
  background: linear-gradient(135deg, #8b5cf6 0%, #7c3aed 52%, #6d28d9 100%);
  color: #fff;
  font-family: inherit;
  font-size: 13.5px;
  font-weight: 700;
  letter-spacing: 0.01em;
  cursor: pointer;
  box-shadow: 0 6px 18px -8px rgba(124, 58, 237, 0.6), inset 0 1px 0 rgba(255, 255, 255, 0.2);
  transition: transform 0.15s ease, box-shadow 0.2s ease, filter 0.2s ease;
}
.cta-btn:hover {
  transform: translateY(-1px);
  filter: brightness(1.05);
  box-shadow: 0 10px 24px -8px rgba(124, 58, 237, 0.7), inset 0 1px 0 rgba(255, 255, 255, 0.28);
}
.cta-btn:active { transform: translateY(0) scale(0.98); }
.cta-arrow { transition: transform 0.18s ease; }
.cta-btn:hover .cta-arrow { transform: translateX(2px); }

/* 已登录：无框文字余额 + 无边框头像触发器 */
.credits-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 13px;
  font-weight: 700;
  color: #6d28d9;
  font-variant-numeric: tabular-nums;
  text-decoration: none;
  white-space: nowrap;
}
.credits-link:hover { text-decoration: underline; text-underline-offset: 4px; }
.name-btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  max-width: 12rem;
  height: 40px;
  padding: 0 6px 0 3px;
  border-radius: 10px;
  border: 0;
  cursor: pointer;
  font-size: 13.5px;
  font-weight: 650;
  color: var(--fg);
  background: transparent;
  transition: background 0.15s ease;
}
.name-btn:hover, .name-btn.open { background: rgba(24, 24, 27, 0.05); }
.name-txt { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.name-caret { color: #a1a1aa; transition: transform 0.2s ease; flex-shrink: 0; }
.avatar {
  flex-shrink: 0;
  width: 31px;
  height: 31px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  background: linear-gradient(135deg, #8b5cf6, #6d28d9);
  color: #fff;
  font-size: 13px;
  font-weight: 800;
}
.avatar--lg { width: 2.6rem; height: 2.6rem; font-size: 16px; }

/* 头像下拉菜单 */
.menu {
  position: absolute;
  right: 0;
  top: calc(100% + 8px);
  width: 16.5rem;
  padding: 0.5rem;
  border-radius: 14px;
  background: var(--surface-solid, #fff);
  border: 1px solid rgba(24, 24, 27, 0.08);
  box-shadow: 0 4px 12px rgba(24, 24, 27, 0.06), 0 24px 52px -14px rgba(24, 24, 27, 0.22);
  z-index: 50;
}
.menu-head { display: flex; align-items: center; gap: 0.7rem; padding: 0.5rem 0.55rem 0.7rem; }
.menu-name { font-size: 14px; font-weight: 800; color: var(--fg); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.menu-mail { margin-top: 2px; font-size: 11.5px; color: var(--fg-3); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.menu-balance {
  display: flex;
  align-items: baseline;
  gap: 0.5rem;
  margin: 0 0 0.4rem;
  padding: 0.7rem 0.85rem;
  border-radius: 10px;
  background: #f5f3ff;
  text-decoration: none;
  transition: background 0.15s ease;
}
.menu-balance:hover { background: #ede9fe; }
.mb-label { font-size: 12px; font-weight: 600; color: #6d28d9; }
.mb-val { font-size: 19px; font-weight: 800; color: #4c1d95; font-variant-numeric: tabular-nums; letter-spacing: -0.02em; }
.mb-go { margin-left: auto; font-size: 12px; font-weight: 700; color: #7c3aed; }
.menu-item {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.55rem 0.7rem;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--fg-2);
  background: transparent;
  border: none;
  cursor: pointer;
  text-decoration: none;
  transition: background 0.14s ease, color 0.14s ease;
}
.menu-item:hover { background: #f5f3ff; color: #6d28d9; }
.menu-item--out { color: #dc2626; }
.menu-item--out:hover { background: #fef2f2; color: #dc2626; }
.menu-sep { height: 1px; background: var(--hairline, rgba(24, 24, 27, 0.07)); margin: 0.35rem 0.25rem; }

/* 移动端：贴顶栏全宽面板 */
.mobile-panel {
  border-top: 1px solid rgba(24, 24, 27, 0.06);
  background: rgba(255, 255, 255, 0.98);
  box-shadow: 0 24px 40px -20px rgba(24, 24, 27, 0.2);
}
.mobile-panel__in { padding: 10px 16px 14px; }
.m-link {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0.65rem 0.8rem;
  border-radius: 9px;
  font-size: 14px;
  font-weight: 600;
  color: var(--fg-2);
  background: transparent;
  cursor: pointer;
  text-decoration: none;
  border: 0;
  transition: color 0.14s ease, background 0.14s ease;
}
.m-link:hover { color: #6d28d9; background: #faf9fe; }
.m-link.m-on { color: #6d28d9; font-weight: 700; background: #f5f3ff; }

.pop-enter-active, .pop-leave-active { transition: opacity 0.15s ease, transform 0.15s ease; }
.pop-enter-from, .pop-leave-to { opacity: 0; transform: translateY(-4px); }
.drop-enter-active, .drop-leave-active { transition: opacity 0.16s ease; }
.drop-enter-from, .drop-leave-to { opacity: 0; }

@media (min-width: 768px) { .hamburger { display: none; } }
@media (max-width: 640px) {
  .nav-inner { height: 60px; width: calc(100% - 32px); }
  .name-txt { display: none; }
  .credits-link { display: none; }
  .nav-actions { gap: 10px; }
  .login-ghost { font-size: 13px; }
  .cta-btn { height: 34px; padding: 0 12px; font-size: 12.5px; border-radius: 9px; }
  .name-btn { padding: 0 2px; }
}
</style>
