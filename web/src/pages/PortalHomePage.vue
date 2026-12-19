<template>
  <div class="max-w-6xl mx-auto px-3.5 sm:px-8 pt-4 sm:pt-6 pb-16 sm:pb-28 space-y-5 sm:space-y-8">
    <!-- 顶部状态与快捷操作栏 -->
    <header class="relative z-30 flex items-center justify-between gap-2.5 sm:gap-4">
      <div class="flex items-center gap-2.5 sm:gap-3 min-w-0">
        <div
          class="keep-light-text w-9 h-9 rounded-xl bg-gradient-to-br from-sky-400 to-indigo-600 flex items-center justify-center shadow-md shadow-sky-500/20 shrink-0"
        >
          <Moon class="w-4 h-4 text-white" />
        </div>
        <div class="min-w-0">
          <h1 class="text-sm font-semibold text-white tracking-wide truncate">
            {{ portal.settings.title }}
          </h1>
          <p class="text-xs text-zinc-400 truncate">
            {{ portal.settings.greeting || t('home.hello', { name: session.user?.display_name ?? 'Admin' }) }}
            <span v-if="snap?.hostname" class="text-zinc-500 hidden sm:inline">
              · {{ snap.hostname }} ({{ t('home.uptime', { uptime: formatUptime(snap.uptime_sec) }) }})
            </span>
          </p>
        </div>
      </div>

      <div class="flex items-center gap-1.5 sm:gap-2.5 shrink-0">
        <button
          type="button"
          :aria-label="t('home.quickSearch')"
          class="fluent-card rounded-xl p-2 sm:px-3.5 sm:py-1.5 text-xs text-zinc-300 hover:text-white flex items-center gap-2"
          @click="portal.paletteOpen = true"
        >
          <Search class="w-4 h-4 sm:w-3.5 sm:h-3.5 ui-accent-text" />
          <span class="hidden sm:inline">{{ t('home.quickSearch') }}</span>
          <kbd class="hidden sm:inline px-1.5 py-0.5 rounded bg-white/8 text-[10px] text-zinc-400">Ctrl K</kbd>
        </button>

        <LocaleSwitcher persist @change="handleQuickLocale" />

        <NotificationBell />

        <button
          type="button"
          :title="portal.customizeMode ? t('home.doneCustomize') : t('home.customize')"
          :aria-label="portal.customizeMode ? t('home.doneCustomize') : t('home.customize')"
          class="rounded-xl p-2 sm:px-3 sm:py-1.5 text-xs flex items-center gap-1.5 transition-colors"
          :class="
            portal.customizeMode
              ? 'btn-primary'
              : 'fluent-card text-zinc-300 hover:text-white'
          "
          @click="portal.customizeMode = !portal.customizeMode"
        >
          <Check v-if="portal.customizeMode" class="w-4 h-4 sm:w-3.5 sm:h-3.5" />
          <SlidersHorizontal v-else class="w-4 h-4 sm:w-3.5 sm:h-3.5 ui-accent-text" />
          <span class="hidden sm:inline">{{ portal.customizeMode ? t('home.doneCustomize') : t('home.customize') }}</span>
        </button>

        <button
          type="button"
          :title="portal.resolvedTheme === 'dark' ? t('home.switchLight') : t('home.switchDark')"
          :aria-label="portal.resolvedTheme === 'dark' ? t('home.switchLight') : t('home.switchDark')"
          class="fluent-card rounded-xl p-2 text-zinc-300 hover:text-amber-300 transition-colors"
          @click="handleToggleTheme"
        >
          <Sun v-if="portal.resolvedTheme === 'dark'" class="w-4 h-4" />
          <Moon v-else class="w-4 h-4" />
        </button>

        <button
          type="button"
          :title="t('home.systemSettings')"
          :aria-label="t('home.systemSettings')"
          class="fluent-card rounded-xl p-2 text-zinc-300 hover:text-sky-300 transition-colors"
          @click="router.push('/system/features')"
        >
          <Settings class="w-4 h-4" />
        </button>

        <button
          type="button"
          :title="t('home.logout')"
          class="fluent-card rounded-xl p-2 text-zinc-400 hover:text-rose-300"
          @click="handleLogout"
        >
          <LogOut class="w-4 h-4" />
        </button>
      </div>
    </header>

    <!-- 定制模式统一顶部提示条 -->
    <section
      v-if="portal.customizeMode"
      class="fluent-acrylic rounded-2xl px-4 py-3 flex flex-wrap items-center justify-between gap-3 border border-sky-400/30"
    >
      <div class="flex items-center gap-2 text-xs text-zinc-200">
        <SlidersHorizontal class="w-4 h-4 ui-accent-text shrink-0" />
        <span>{{ t('home.customizeBanner') }}</span>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <button type="button" class="btn-soft btn-sm" @click="widgetModalOpen = true">
          <Plus class="w-3.5 h-3.5" />
          <span>{{ t('home.addWidget') }}</span>
        </button>
        <button type="button" class="btn-secondary btn-sm" @click="openCreateModal">
          <Plus class="w-3.5 h-3.5" />
          <span>{{ t('allApps.addApp') }}</span>
        </button>
        <button type="button" class="btn-primary btn-sm" @click="portal.customizeMode = false">
          <Check class="w-3.5 h-3.5" />
          <span>{{ t('home.doneCustomize') }}</span>
        </button>
      </div>
    </section>

    <!-- 中心大时钟与日期 -->
    <section class="text-center py-1 sm:py-2 select-none">
      <div
        class="hero-clock-text text-5xl sm:text-7xl font-light tracking-tight bg-gradient-to-b from-white via-zinc-100 to-zinc-400 bg-clip-text text-transparent"
      >
        {{ timeString }}
      </div>
      <p class="text-xs sm:text-sm text-zinc-400 mt-1.5 sm:mt-2 tracking-wide">{{ dateString }}</p>
    </section>

    <!-- 可定制 6 格信息卡片网格（支持 1 格紧凑卡 / 2 格标准卡 / 多行 / 全部删除 / 拖拽排序） -->
    <section v-if="widgets.length > 0 || portal.customizeMode" class="space-y-3">
      <div
        v-if="widgets.length === 0 && portal.customizeMode"
        class="fluent-card rounded-2xl p-6 border-dashed border-white/15 flex flex-col items-center justify-center text-center gap-3"
      >
        <p class="text-xs text-zinc-400">{{ t('home.widgetEmptyCustomize') }}</p>
        <button type="button" class="btn-soft btn-sm" @click="widgetModalOpen = true">
          <Plus class="w-3.5 h-3.5" />
          <span>{{ t('home.addWidget') }}</span>
        </button>
      </div>

      <div v-else class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3 sm:gap-4">
        <div
          v-for="w in widgets"
          :key="w.id"
          :draggable="portal.customizeMode && !portal.isMobile"
          class="fluent-card rounded-2xl relative overflow-hidden transition-all duration-150"
          :class="[
            w.span === 2 ? 'col-span-2 p-5' : 'col-span-1 p-4',
            portal.customizeMode ? 'cursor-grab active:cursor-grabbing ring-1 ring-white/12' : '',
            draggingWidgetId === w.id ? 'opacity-45 scale-95 ring-2 ring-sky-400/60' : '',
            dragOverWidgetId === w.id && draggingWidgetId !== w.id ? 'ring-2 ring-sky-400/70 scale-[1.01]' : '',
          ]"
          @dragstart="onWidgetDragStart($event, w)"
          @dragover.prevent="onWidgetDragOver($event, w)"
          @drop.prevent="onWidgetDrop"
          @dragend="onWidgetDragEnd"
        >
          <!-- 定制模式删除按钮 -->
          <button
            v-if="portal.customizeMode"
            type="button"
            :title="t('common.delete')"
            class="keep-light-text absolute top-2 right-2 z-20 p-1 rounded-lg bg-black/65 hover:bg-rose-600 text-zinc-200 hover:text-white transition-colors"
            @mousedown.stop
            @click.stop="removeWidget(w.id)"
          >
            <X class="w-3.5 h-3.5" />
          </button>

          <!-- 2格：CPU 与系统负载 -->
          <template v-if="w.type === 'cpu_load'">
            <div class="space-y-3.5">
              <div class="absolute -right-8 -top-8 w-28 h-28 rounded-full bg-sky-500/10 blur-2xl pointer-events-none" />
              <div class="flex items-center justify-between">
                <span class="text-xs font-medium text-zinc-400">{{ t('home.cpuLoad') }}</span>
                <Cpu class="w-4 h-4 text-sky-400" />
              </div>
              <div class="flex items-baseline justify-between">
                <div class="text-3xl font-semibold text-white">
                  {{ (snap?.cpu_percent ?? 0).toFixed(1) }}<span class="text-base text-sky-300 ml-0.5">%</span>
                </div>
                <span class="text-xs text-zinc-400">{{ t('home.cores', { count: snap?.cpu_cores ?? '-' }) }}</span>
              </div>
              <div class="h-1.5 w-full rounded-full bg-white/8 overflow-hidden">
                <div
                  class="h-full rounded-full bg-gradient-to-r from-sky-400 to-cyan-300 transition-all duration-500"
                  :style="{ width: `${Math.min(100, snap?.cpu_percent ?? 0)}%` }"
                />
              </div>
              <div class="flex items-center justify-between text-[11px] text-zinc-400">
                <span>{{ t('home.arch', { os: snap?.os ?? 'linux', arch: snap?.arch ?? 'amd64' }) }}</span>
                <span v-if="snap && (snap.load1 > 0 || snap.os === 'linux')">
                  Load: {{ snap.load1 }} / {{ snap.load5 }} / {{ snap.load15 }}
                </span>
              </div>
            </div>
          </template>

          <!-- 2格：内存与主存储池 -->
          <template v-else-if="w.type === 'mem_storage'">
            <div class="space-y-3">
              <div class="absolute -right-8 -top-8 w-28 h-28 rounded-full bg-violet-500/10 blur-2xl pointer-events-none" />
              <div class="flex items-center justify-between">
                <span class="text-xs font-medium text-zinc-400">{{ t('home.memStorage') }}</span>
                <HardDrive class="w-4 h-4 text-violet-400" />
              </div>
              <div class="space-y-1.5">
                <div class="flex items-center justify-between text-xs">
                  <span class="text-zinc-300">{{ t('home.memory', { percent: (snap?.mem_percent ?? 0).toFixed(0) }) }}</span>
                  <span class="text-zinc-400">{{ formatBytes(snap?.mem_used) }} / {{ formatBytes(snap?.mem_total) }}</span>
                </div>
                <div class="h-1.5 w-full rounded-full bg-white/8 overflow-hidden">
                  <div
                    class="h-full rounded-full bg-gradient-to-r from-violet-400 to-fuchsia-400 transition-all duration-500"
                    :style="{ width: `${Math.min(100, snap?.mem_percent ?? 0)}%` }"
                  />
                </div>
              </div>
              <div class="space-y-1.5 pt-1">
                <div class="flex items-center justify-between text-xs">
                  <span class="text-zinc-300">
                    {{ t('home.disk', { mount: snap?.disk_mount ?? '/', percent: (snap?.disk_percent ?? 0).toFixed(0) }) }}
                  </span>
                  <span class="text-zinc-400">{{ formatBytes(snap?.disk_used) }} / {{ formatBytes(snap?.disk_total) }}</span>
                </div>
                <div class="h-1.5 w-full rounded-full bg-white/8 overflow-hidden">
                  <div
                    class="h-full rounded-full bg-gradient-to-r from-emerald-400 to-teal-300 transition-all duration-500"
                    :style="{ width: `${Math.min(100, snap?.disk_percent ?? 0)}%` }"
                  />
                </div>
              </div>
            </div>
          </template>

          <!-- 2格：实时上下行网络吞吐 -->
          <template v-else-if="w.type === 'network_io'">
            <div class="flex flex-col justify-between h-full space-y-2.5">
              <div class="absolute -right-8 -top-8 w-28 h-28 rounded-full bg-emerald-500/10 blur-2xl pointer-events-none" />
              <div class="flex items-center justify-between">
                <span class="text-xs font-medium text-zinc-400">{{ t('home.network') }}</span>
                <Activity class="w-4 h-4 text-emerald-400" />
              </div>
              <div class="grid grid-cols-2 gap-3 py-1">
                <div class="rounded-xl bg-black/25 border border-white/6 px-3 py-2.5">
                  <div class="flex items-center gap-1 text-[11px] text-emerald-400">
                    <ArrowDown class="w-3.5 h-3.5" />
                    <span>{{ t('home.rxSpeed') }}</span>
                  </div>
                  <div class="mt-1 text-xl font-semibold text-white">
                    {{ rxSpeed.value }}
                    <span class="text-xs font-normal text-zinc-400">{{ rxSpeed.unit }}</span>
                  </div>
                </div>
                <div class="rounded-xl bg-black/25 border border-white/6 px-3 py-2.5">
                  <div class="flex items-center gap-1 text-[11px] text-sky-400">
                    <ArrowUp class="w-3.5 h-3.5" />
                    <span>{{ t('home.txSpeed') }}</span>
                  </div>
                  <div class="mt-1 text-xl font-semibold text-white">
                    {{ txSpeed.value }}
                    <span class="text-xs font-normal text-zinc-400">{{ txSpeed.unit }}</span>
                  </div>
                </div>
              </div>
              <div class="flex items-center justify-between text-[11px] text-zinc-400">
                <span>{{ t('home.rxTotal', { bytes: formatBytes(snap?.net_rx_total) }) }}</span>
                <span>{{ t('home.txTotal', { bytes: formatBytes(snap?.net_tx_total) }) }}</span>
              </div>
            </div>
          </template>

          <!-- 1格：CPU 紧凑卡 -->
          <template v-else-if="w.type === 'cpu_mini'">
            <div class="flex flex-col justify-between h-full space-y-2.5">
              <div class="flex items-center justify-between">
                <span class="text-[11px] font-medium text-zinc-400 truncate">{{ t('widget.cpu_mini.title') }}</span>
                <Cpu class="w-3.5 h-3.5 text-sky-400 shrink-0" />
              </div>
              <div class="text-2xl font-semibold text-white">
                {{ (snap?.cpu_percent ?? 0).toFixed(1) }}<span class="text-xs text-sky-300 ml-0.5">%</span>
              </div>
              <div class="space-y-1">
                <div class="h-1 w-full rounded-full bg-white/8 overflow-hidden">
                  <div class="h-full rounded-full bg-sky-400" :style="{ width: `${Math.min(100, snap?.cpu_percent ?? 0)}%` }" />
                </div>
                <div class="text-[10px] text-zinc-400 truncate">{{ t('home.cores', { count: snap?.cpu_cores ?? '-' }) }}</div>
              </div>
            </div>
          </template>

          <!-- 1格：内存紧凑卡 -->
          <template v-else-if="w.type === 'mem_mini'">
            <div class="flex flex-col justify-between h-full space-y-2.5">
              <div class="flex items-center justify-between">
                <span class="text-[11px] font-medium text-zinc-400 truncate">{{ t('widget.mem_mini.title') }}</span>
                <MemoryStick class="w-3.5 h-3.5 text-violet-400 shrink-0" />
              </div>
              <div class="text-2xl font-semibold text-white">
                {{ (snap?.mem_percent ?? 0).toFixed(0) }}<span class="text-xs text-violet-300 ml-0.5">%</span>
              </div>
              <div class="space-y-1">
                <div class="h-1 w-full rounded-full bg-white/8 overflow-hidden">
                  <div class="h-full rounded-full bg-violet-400" :style="{ width: `${Math.min(100, snap?.mem_percent ?? 0)}%` }" />
                </div>
                <div class="text-[10px] text-zinc-400 truncate">{{ formatBytes(snap?.mem_used) }}</div>
              </div>
            </div>
          </template>

          <!-- 1格：磁盘紧凑卡 -->
          <template v-else-if="w.type === 'disk_mini'">
            <div class="flex flex-col justify-between h-full space-y-2.5">
              <div class="flex items-center justify-between">
                <span class="text-[11px] font-medium text-zinc-400 truncate">{{ t('widget.disk_mini.title') }}</span>
                <HardDrive class="w-3.5 h-3.5 text-emerald-400 shrink-0" />
              </div>
              <div class="text-2xl font-semibold text-white">
                {{ (snap?.disk_percent ?? 0).toFixed(0) }}<span class="text-xs text-emerald-300 ml-0.5">%</span>
              </div>
              <div class="space-y-1">
                <div class="h-1 w-full rounded-full bg-white/8 overflow-hidden">
                  <div class="h-full rounded-full bg-emerald-400" :style="{ width: `${Math.min(100, snap?.disk_percent ?? 0)}%` }" />
                </div>
                <div class="text-[10px] text-zinc-400 truncate">{{ formatBytes(snap?.disk_used) }} / {{ formatBytes(snap?.disk_total) }}</div>
              </div>
            </div>
          </template>

          <!-- 1格：实时网速紧凑卡 -->
          <template v-else-if="w.type === 'net_mini'">
            <div class="flex flex-col justify-between h-full space-y-2">
              <div class="flex items-center justify-between">
                <span class="text-[11px] font-medium text-zinc-400 truncate">{{ t('widget.net_mini.title') }}</span>
                <Activity class="w-3.5 h-3.5 text-emerald-400 shrink-0" />
              </div>
              <div class="space-y-1 font-mono text-xs">
                <div class="flex items-center justify-between text-emerald-300">
                  <span>↓</span>
                  <span class="font-semibold text-white">{{ rxSpeed.value }} <span class="text-[10px] text-zinc-400">{{ rxSpeed.unit }}</span></span>
                </div>
                <div class="flex items-center justify-between text-sky-300">
                  <span>↑</span>
                  <span class="font-semibold text-white">{{ txSpeed.value }} <span class="text-[10px] text-zinc-400">{{ txSpeed.unit }}</span></span>
                </div>
              </div>
            </div>
          </template>

          <!-- 1格：运行时间紧凑卡 -->
          <template v-else-if="w.type === 'uptime_mini'">
            <div class="flex flex-col justify-between h-full space-y-2.5">
              <div class="flex items-center justify-between">
                <span class="text-[11px] font-medium text-zinc-400 truncate">{{ t('widget.uptime_mini.title') }}</span>
                <Clock class="w-3.5 h-3.5 text-amber-400 shrink-0" />
              </div>
              <div class="text-lg font-semibold text-white truncate">
                {{ formatUptime(snap?.uptime_sec) }}
              </div>
              <div class="text-[10px] text-zinc-400 truncate">{{ snap?.hostname || 'Linux Host' }}</div>
            </div>
          </template>

          <!-- 1格：系统负载紧凑卡 -->
          <template v-else-if="w.type === 'load_mini'">
            <div class="flex flex-col justify-between h-full space-y-2.5">
              <div class="flex items-center justify-between">
                <span class="text-[11px] font-medium text-zinc-400 truncate">{{ t('widget.load_mini.title') }}</span>
                <Gauge class="w-3.5 h-3.5 text-cyan-400 shrink-0" />
              </div>
              <div class="text-2xl font-semibold text-white font-mono">
                {{ (snap?.load1 ?? 0).toFixed(2) }}
              </div>
              <div class="text-[10px] text-zinc-400 font-mono truncate">
                {{ (snap?.load5 ?? 0).toFixed(2) }} · {{ (snap?.load15 ?? 0).toFixed(2) }}
              </div>
            </div>
          </template>
        </div>
      </div>
    </section>

    <!-- 自建应用与工作台快捷面板 -->
    <section class="space-y-3.5 sm:space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-2.5 sm:gap-3">
        <div class="flex items-center gap-2 overflow-x-auto no-scrollbar py-1 px-0.5 max-w-full">
          <button
            type="button"
            class="ui-pill"
            :class="activeCategory === 'ALL' ? 'ui-pill-active' : ''"
            @click="activeCategory = 'ALL'"
          >
            {{ t('home.allApps', { count: portal.homeApps.length }) }}
          </button>
          <button
            v-for="cat in portal.categories"
            :key="cat"
            type="button"
            class="ui-pill"
            :class="activeCategory === cat ? 'ui-pill-active' : ''"
            @click="activeCategory = cat"
          >
            {{ localizeCategory(cat) }}
          </button>
        </div>

        <div class="flex items-center gap-2">
          <button
            type="button"
            class="btn-secondary"
            @click="portal.openAllApps(router)"
          >
            <LayoutGrid class="w-3.5 h-3.5 ui-accent-text" />
            <span>{{ t('home.allAppsBtn') }}</span>
          </button>
        </div>
      </div>

      <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-2.5 sm:gap-3.5">
        <div
          v-for="app in visibleApps"
          :key="app.id"
          :draggable="portal.customizeMode && !portal.isMobile"
          class="group relative fluent-card fluent-card-hover rounded-2xl p-3.5 sm:p-4 flex flex-col items-center text-center gap-2.5 sm:gap-3 select-none transition-all duration-150"
          :class="[
            portal.customizeMode ? 'cursor-grab active:cursor-grabbing ring-1 ring-white/10' : 'cursor-pointer',
            draggingId === app.id ? 'opacity-45 scale-95 ring-2 ring-sky-400/60' : '',
            dragOverId === app.id && draggingId !== app.id ? 'ring-2 ring-sky-400/70 scale-[1.02]' : '',
          ]"
          @click="handleCardClick(app)"
          @dragstart="onCardDragStart($event, app)"
          @dragover.prevent="onCardDragOver($event, app)"
          @drop.prevent="onCardDrop"
          @dragend="onCardDragEnd"
        >
          <!-- 定制模式拖拽把手提示 -->
          <div
            v-if="portal.customizeMode"
            class="absolute top-2.5 left-2.5 text-zinc-400/80 pointer-events-none"
            aria-hidden="true"
          >
            <GripVertical class="w-3.5 h-3.5" />
          </div>

          <AppIcon :icon="app.icon" :accent="app.accent" size="md" />
          <div class="w-full space-y-0.5">
            <div class="text-sm font-medium text-white truncate">{{ localizeAppTitle(app) }}</div>
            <div class="text-[11px] text-zinc-400 truncate">
              {{ localizeAppSubtitle(app) }}
            </div>
          </div>

          <!-- 编辑/移除悬浮按钮（定制模式） -->
          <div
            v-if="portal.customizeMode"
            class="absolute top-2 right-2 flex items-center gap-1"
            draggable="false"
            @mousedown.stop
            @click.stop
          >
            <button
              type="button"
              :title="t('common.edit')"
              draggable="false"
              class="keep-light-text p-1.5 rounded-lg bg-black/65 hover:bg-blue-600 text-zinc-100 hover:text-white text-xs transition-colors"
              @click="openEditModal(app)"
            >
              <Pencil class="w-3 h-3" />
            </button>
            <button
              type="button"
              :title="app.is_system ? t('home.removeFromHome') : t('common.delete')"
              draggable="false"
              class="keep-light-text p-1.5 rounded-lg bg-black/65 hover:bg-rose-600 text-zinc-100 hover:text-white text-xs transition-colors"
              @click="removeAppFromHomeOrDelete(app)"
            >
              <X v-if="app.is_system" class="w-3 h-3" />
              <Trash2 v-else class="w-3 h-3" />
            </button>
          </div>
        </div>

        <!-- 添加新应用占位卡片（仅定制模式下展示） -->
        <button
          v-if="portal.customizeMode"
          type="button"
          class="fluent-card fluent-card-hover rounded-2xl p-4 flex flex-col items-center justify-center text-center gap-2.5 border-dashed border-white/15 text-zinc-400 hover:text-sky-300 min-h-[132px]"
          @click="openCreateModal"
        >
          <div
            class="w-11 h-11 rounded-2xl bg-white/6 flex items-center justify-center border border-white/10"
          >
            <Plus class="w-5 h-5" />
          </div>
          <span class="text-xs font-medium">{{ t('home.addCardTile') }}</span>
        </button>
      </div>
    </section>

    <!-- 添加信息卡片选择弹窗 -->
    <Teleport to="body">
      <div
        v-if="widgetModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="widgetModalOpen = false"
      >
        <div class="fluent-popover w-full max-w-2xl max-h-[86dvh] overflow-y-auto rounded-2xl p-5 sm:p-6 space-y-4">
          <div class="flex items-start justify-between gap-3">
            <div>
              <h3 class="text-base font-semibold text-white">{{ t('home.widgetModalTitle') }}</h3>
              <p class="text-xs text-zinc-400 mt-0.5">{{ t('home.widgetModalSub') }}</p>
            </div>
            <button type="button" class="btn-ghost btn-icon-sm" @click="widgetModalOpen = false">✕</button>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <button
              v-for="item in widgetCatalog"
              :key="item.type"
              type="button"
              class="text-left rounded-xl bg-black/25 hover:bg-white/8 border border-white/8 hover:border-sky-400/35 p-3.5 transition-all space-y-1.5"
              @click="addWidget(item.type, item.span)"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="text-sm font-semibold text-white">{{ t(item.titleKey) }}</span>
                <span
                  class="px-2 py-0.5 rounded-full text-[10px] font-medium"
                  :class="item.span === 2 ? 'bg-sky-500/15 text-sky-300' : 'bg-emerald-500/15 text-emerald-300'"
                >
                  {{ item.span === 2 ? t('home.widgetSpan2') : t('home.widgetSpan1') }}
                </span>
              </div>
              <p class="text-xs text-zinc-400 leading-relaxed">{{ t(item.descKey) }}</p>
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <AppFormModal
      :open="modalOpen"
      :editing-app="editingApp"
      @close="modalOpen = false"
      @save="saveApp"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  Activity,
  ArrowDown,
  ArrowUp,
  Check,
  Clock,
  Cpu,
  Gauge,
  GripVertical,
  HardDrive,
  LayoutGrid,
  LogOut,
  MemoryStick,
  Moon,
  Pencil,
  Plus,
  Search,
  Settings,
  SlidersHorizontal,
  Sun,
  Trash2,
  X,
} from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import type { PortalApp, PortalAppInput, PortalWidget } from '@/api/client'
import AppFormModal from '@/components/AppFormModal.vue'
import AppIcon from '@/components/AppIcon.vue'
import LocaleSwitcher from '@/components/LocaleSwitcher.vue'
import NotificationBell from '@/components/NotificationBell.vue'
import { localizeAppSubtitle, localizeAppTitle, localizeCategory, useI18n, type Locale, type MessageKey } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import { formatBytes, formatSpeed, formatUptime } from '@/utils/format'

const { t, locale } = useI18n()
const router = useRouter()
const session = useSessionStore()
const portal = usePortalStore()
const telemetry = useTelemetryStore()
const toast = useToastStore()

const activeCategory = ref('ALL')
const modalOpen = ref(false)
const editingApp = ref<PortalApp | null>(null)
const widgetModalOpen = ref(false)
const now = ref(new Date())

const widgets = computed(() => portal.settings.widgets ?? [])

const widgetCatalog: { type: string; span: 1 | 2; titleKey: MessageKey; descKey: MessageKey }[] = [
  { type: 'cpu_load', span: 2, titleKey: 'widget.cpu_load.title', descKey: 'widget.cpu_load.desc' },
  { type: 'mem_storage', span: 2, titleKey: 'widget.mem_storage.title', descKey: 'widget.mem_storage.desc' },
  { type: 'network_io', span: 2, titleKey: 'widget.network_io.title', descKey: 'widget.network_io.desc' },
  { type: 'cpu_mini', span: 1, titleKey: 'widget.cpu_mini.title', descKey: 'widget.cpu_mini.desc' },
  { type: 'mem_mini', span: 1, titleKey: 'widget.mem_mini.title', descKey: 'widget.mem_mini.desc' },
  { type: 'disk_mini', span: 1, titleKey: 'widget.disk_mini.title', descKey: 'widget.disk_mini.desc' },
  { type: 'net_mini', span: 1, titleKey: 'widget.net_mini.title', descKey: 'widget.net_mini.desc' },
  { type: 'uptime_mini', span: 1, titleKey: 'widget.uptime_mini.title', descKey: 'widget.uptime_mini.desc' },
  { type: 'load_mini', span: 1, titleKey: 'widget.load_mini.title', descKey: 'widget.load_mini.desc' },
]

// 信息卡片拖拽排序状态
const draggingWidgetId = ref<string | null>(null)
const dragOverWidgetId = ref<string | null>(null)
const widgetDragDirty = ref(false)

async function addWidget(type: string, span: 1 | 2) {
  const next: PortalWidget[] = [
    ...widgets.value,
    { id: `w-${type}-${Date.now()}`, type, span },
  ]
  try {
    await portal.updateWidgets(next)
    toast.success(t('home.widgetAdded'))
    widgetModalOpen.value = false
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.save'))
  }
}

async function removeWidget(id: string) {
  const next = widgets.value.filter((w) => w.id !== id)
  try {
    await portal.updateWidgets(next)
    toast.success(t('home.widgetSaved'))
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.delete'))
  }
}

function onWidgetDragStart(e: DragEvent, w: PortalWidget) {
  if (!portal.customizeMode) return
  draggingWidgetId.value = w.id
  dragOverWidgetId.value = w.id
  widgetDragDirty.value = false
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('text/plain', w.id)
  }
}

function onWidgetDragOver(e: DragEvent, target: PortalWidget) {
  if (!portal.customizeMode || !draggingWidgetId.value) return
  if (e.dataTransfer) e.dataTransfer.dropEffect = 'move'
  dragOverWidgetId.value = target.id
  if (draggingWidgetId.value === target.id) return
  const list = widgets.value.slice()
  const fromIdx = list.findIndex((w) => w.id === draggingWidgetId.value)
  const toIdx = list.findIndex((w) => w.id === target.id)
  if (fromIdx < 0 || toIdx < 0 || fromIdx === toIdx) return
  const [moved] = list.splice(fromIdx, 1)
  if (!moved) return
  list.splice(toIdx, 0, moved)
  portal.settings = { ...portal.settings, widgets: list }
  widgetDragDirty.value = true
}

async function persistWidgetOrder() {
  if (!widgetDragDirty.value) return
  widgetDragDirty.value = false
  try {
    await portal.updateWidgets(widgets.value)
    toast.success(t('home.widgetSaved'))
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.save'))
  }
}

function onWidgetDrop() {
  void persistWidgetOrder()
}

function onWidgetDragEnd() {
  if (widgetDragDirty.value) {
    void persistWidgetOrder()
  }
  draggingWidgetId.value = null
  dragOverWidgetId.value = null
}

// 拖拽排序状态
const draggingId = ref<number | null>(null)
const dragOverId = ref<number | null>(null)
const dragDirty = ref(false)
const justDragged = ref(false)
let preDragDesktopIds: number[] = []

let clockTimer: ReturnType<typeof setInterval> | null = null

const snap = computed(() => telemetry.snapshot)
const rxSpeed = computed(() => formatSpeed(snap.value?.net_rx_bytes_per_sec))
const txSpeed = computed(() => formatSpeed(snap.value?.net_tx_bytes_per_sec))

const timeString = computed(() => {
  return now.value.toLocaleTimeString(locale.value, {
    hour12: !portal.settings.clock_24h,
    hour: '2-digit',
    minute: '2-digit',
  })
})

const dateString = computed(() => {
  return now.value.toLocaleDateString(locale.value, {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    weekday: 'long',
  })
})

const visibleApps = computed(() => {
  if (activeCategory.value === 'ALL') return portal.homeApps
  return portal.homeApps.filter((a) => a.category === activeCategory.value)
})

function handleCardClick(app: PortalApp) {
  if (justDragged.value) return
  if (portal.customizeMode) {
    openEditModal(app)
    return
  }
  portal.launchApp(app, router)
}

function onCardDragStart(e: DragEvent, app: PortalApp) {
  if (!portal.customizeMode) return
  draggingId.value = app.id
  dragOverId.value = app.id
  dragDirty.value = false
  preDragDesktopIds = portal.apps.map((a) => a.id)
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('text/plain', String(app.id))
  }
}

function onCardDragOver(e: DragEvent, target: PortalApp) {
  if (!portal.customizeMode || draggingId.value === null) return
  if (e.dataTransfer) {
    e.dataTransfer.dropEffect = 'move'
  }
  dragOverId.value = target.id
  if (draggingId.value === target.id) return

  const visibleIds = visibleApps.value.map((a) => a.id)
  const fromIdx = visibleIds.indexOf(draggingId.value)
  const toIdx = visibleIds.indexOf(target.id)
  if (fromIdx < 0 || toIdx < 0 || fromIdx === toIdx) return

  const nextVisibleIds = visibleIds.slice()
  const [moved] = nextVisibleIds.splice(fromIdx, 1)
  if (moved === undefined) return
  nextVisibleIds.splice(toIdx, 0, moved)

  // 将可见子集的新顺序映射回完整列表的原槽位，避免影响其他分类卡片相对顺序
  const visibleSet = new Set(visibleIds)
  let ptr = 0
  const nextFullIds = portal.apps.map((a) => (visibleSet.has(a.id) ? (nextVisibleIds[ptr++] ?? a.id) : a.id))

  portal.applyLocalOrder('desktop', nextFullIds)
  dragDirty.value = true
}

async function persistDesktopOrder() {
  if (!dragDirty.value) return
  dragDirty.value = false
  const orderedIds = portal.apps.map((a) => a.id)
  try {
    await portal.reorderApps('desktop', orderedIds)
    toast.success(t('home.orderSaved'))
  } catch (err) {
    if (preDragDesktopIds.length > 0) {
      portal.applyLocalOrder('desktop', preDragDesktopIds)
    }
    toast.error(err instanceof Error ? err.message : t('home.orderFailed'))
  }
}

function onCardDrop() {
  void persistDesktopOrder()
}

function onCardDragEnd() {
  if (dragDirty.value) {
    void persistDesktopOrder()
  }
  draggingId.value = null
  dragOverId.value = null
  preDragDesktopIds = []
  justDragged.value = true
  window.setTimeout(() => {
    justDragged.value = false
  }, 150)
}

function openCreateModal() {
  editingApp.value = null
  modalOpen.value = true
}

function openEditModal(app: PortalApp) {
  editingApp.value = app
  modalOpen.value = true
}

async function saveApp(payload: PortalAppInput) {
  try {
    if (editingApp.value) {
      await portal.updateApp(editingApp.value.id, payload)
      toast.success(t('home.shortcutUpdated'))
    } else {
      await portal.createApp(payload)
      toast.success(t('home.shortcutAdded'))
    }
    modalOpen.value = false
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.save'))
  }
}

async function removeAppFromHomeOrDelete(app: PortalApp) {
  if (app.is_system) {
    try {
      await portal.batchAppsAction('remove_home', [app.id])
      toast.success(t('home.removedFromHome', { title: localizeAppTitle(app) }))
    } catch (err) {
      toast.error(err instanceof Error ? err.message : t('common.delete'))
    }
    return
  }
  if (!window.confirm(t('home.confirmRemove', { title: localizeAppTitle(app) }))) return
  try {
    await portal.deleteApp(app.id)
    toast.success(t('home.shortcutRemoved'))
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.delete'))
  }
}

async function handleToggleTheme() {
  try {
    await portal.toggleQuickTheme()
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('home.themeFailed'))
  }
}

async function handleQuickLocale(next: Locale) {
  try {
    await portal.setQuickLocale(next)
  } catch (err) {
    toast.error(err instanceof Error ? err.message : 'Failed to switch language')
  }
}

async function handleLogout() {
  await session.logout()
  router.replace('/login')
}

onMounted(() => {
  clockTimer = setInterval(() => {
    now.value = new Date()
  }, 1000)
})

onUnmounted(() => {
  if (clockTimer) clearInterval(clockTimer)
})
</script>
