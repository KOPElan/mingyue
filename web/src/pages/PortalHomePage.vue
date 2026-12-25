<template>
  <div class="max-w-6xl mx-auto px-3.5 sm:px-8 pt-4 sm:pt-6 pb-16 sm:pb-28 space-y-5 sm:space-y-8">
    <!-- 顶部状态与快捷操作栏 -->
    <header class="relative z-30 flex items-center justify-between gap-2.5 sm:gap-4">
      <div class="flex items-center gap-2.5 sm:gap-3 min-w-0">
        <AppIcon
          v-if="portal.settings.logo_icon"
          :icon="portal.settings.logo_icon"
          accent="sky"
          size="sm"
          class="shrink-0"
        />
        <div
          v-else
          class="keep-light-text w-9 h-9 rounded-[22.5%] bg-gradient-to-br from-sky-400 to-indigo-600 flex items-center justify-center shadow-md shadow-sky-500/20 shrink-0"
        >
          <Moon class="w-4 h-4 text-white" />
        </div>
        <div class="min-w-0">
          <h1 class="text-sm font-semibold text-white tracking-wide truncate">
            {{ portal.settings.title }}
          </h1>
          <p class="text-xs text-zinc-200/80 truncate">
            {{ portal.settings.greeting || t('home.hello', { name: session.user?.display_name ?? 'Admin' }) }}
            <span v-if="snap?.hostname" class="text-zinc-300/75 hidden sm:inline">
              · {{ snap.hostname }} ({{ t('home.uptime', { uptime: formatUptime(snap.uptime_sec) }) }})
            </span>
          </p>
        </div>
      </div>

      <div class="flex items-center gap-2 shrink-0">
        <!-- 胶囊 1：快速搜索 -->
        <button
          v-liquid-glass
          type="button"
          :aria-label="t('home.quickSearch')"
          class="liquid-glass liquid-btn h-9 w-9 sm:w-auto sm:px-3.5 text-xs text-zinc-200 hover:text-white gap-2"
          @click="portal.paletteOpen = true"
        >
          <Search class="w-4 h-4 sm:w-3.5 sm:h-3.5 ui-accent-text" />
          <span class="hidden sm:inline">{{ t('home.quickSearch') }}</span>
          <kbd class="hidden sm:inline px-1.5 py-0.5 rounded-full bg-white/8 text-[10px] text-zinc-300/90">Ctrl K</kbd>
        </button>

        <!-- 胶囊 2：系统控制聚合栏（通知 · 定制 · 明暗 · 设置 · 退出） -->
        <div
          v-liquid-glass
          class="liquid-glass liquid-pill h-9 px-1 flex items-center gap-0.5 shrink-0"
        >
          <NotificationBell />

          <button
            type="button"
            :title="portal.customizeMode ? t('home.doneCustomize') : t('home.customize')"
            :aria-label="portal.customizeMode ? t('home.doneCustomize') : t('home.customize')"
            class="shrink-0"
            :class="
              portal.customizeMode
                ? 'btn-primary !h-7 !px-2.5 !text-xs'
                : 'btn-secondary btn-icon-sm !w-7 !h-7'
            "
            @click="portal.customizeMode = !portal.customizeMode"
          >
            <Check v-if="portal.customizeMode" class="w-3.5 h-3.5" />
            <SlidersHorizontal v-else class="w-3.5 h-3.5 ui-accent-text" />
            <span v-if="portal.customizeMode" class="hidden sm:inline">{{ t('home.doneCustomize') }}</span>
          </button>

          <button
            type="button"
            :title="portal.resolvedTheme === 'dark' ? t('home.switchLight') : t('home.switchDark')"
            :aria-label="portal.resolvedTheme === 'dark' ? t('home.switchLight') : t('home.switchDark')"
            class="btn-secondary btn-icon-sm !w-7 !h-7 hover:!text-amber-300"
            @click="handleToggleTheme"
          >
            <Sun v-if="portal.resolvedTheme === 'dark'" class="w-3.5 h-3.5" />
            <Moon v-else class="w-3.5 h-3.5" />
          </button>

          <button
            type="button"
            :title="t('home.systemSettings')"
            :aria-label="t('home.systemSettings')"
            class="btn-secondary btn-icon-sm !w-7 !h-7 hover:!text-sky-300"
            @click="router.push('/system/features')"
          >
            <Settings class="w-3.5 h-3.5" />
          </button>

          <button
            type="button"
            :title="t('home.logout')"
            class="btn-secondary btn-icon-sm !w-7 !h-7 hover:!text-rose-300"
            @click="handleLogout"
          >
            <LogOut class="w-3.5 h-3.5" />
          </button>
        </div>
      </div>
    </header>

    <!-- 定制模式统一顶部提示条 -->
    <section
      v-if="portal.customizeMode"
      v-liquid-glass
      class="liquid-glass rounded-2xl px-4 py-3 flex flex-wrap items-center justify-between gap-3 ring-1 ring-sky-400/35"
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
        <button type="button" class="btn-secondary btn-sm" @click="appManagerOpen = true">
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
        class="hero-clock-text home-hero-clock text-5xl sm:text-7xl font-normal tracking-tight bg-gradient-to-b from-white via-zinc-100 to-zinc-300 bg-clip-text text-transparent"
      >
        {{ timeString }}
      </div>
      <p class="home-hero-meta text-xs sm:text-sm mt-1.5 sm:mt-2 tracking-wide flex items-center justify-center flex-wrap gap-x-2 gap-y-0.5">
        <span>{{ dateString }}</span>
        <span
          v-if="portal.settings.weather_enabled && inlineWeather?.available"
          class="inline-flex items-center gap-1"
        >
          <span class="opacity-65">·</span>
          <span v-if="inlineWeather.city">{{ inlineWeather.city }}</span>
          <component :is="inlineWeatherMeta.icon" class="w-3.5 h-3.5" :class="inlineWeatherMeta.colorClass" />
          <span>{{ Math.round(inlineWeather.temp_c) }}°C</span>
          <span class="opacity-90">{{ t(inlineWeatherMeta.labelKey) }}</span>
        </span>
      </p>
    </section>

    <!-- 可定制 6 格信息卡片网格（支持 1 格紧凑卡 / 2 格标准卡 / 多行 / 全部删除 / 拖拽排序） -->
    <section v-if="widgets.length > 0 || portal.customizeMode" class="space-y-3">
      <div
        v-if="widgets.length === 0 && portal.customizeMode"
        v-liquid-glass
        class="liquid-glass rounded-2xl p-6 border border-dashed border-white/20 flex flex-col items-center justify-center text-center gap-3"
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
          v-liquid-glass
          :draggable="portal.customizeMode && !portal.isMobile"
          class="liquid-glass home-widget-card rounded-[22px] relative overflow-hidden transition-all duration-150"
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
            class="keep-light-text absolute top-2 right-2 z-20 p-1 rounded-full bg-black/65 hover:bg-rose-600 text-zinc-200 hover:text-white transition-colors"
            @mousedown.stop
            @click.stop="removeWidget(w.id)"
          >
            <X class="w-3.5 h-3.5" />
          </button>

          <PortalWidgetCard :type="w.type" />
        </div>
      </div>
    </section>

    <!-- 自建应用与工作台快捷面板 -->
    <section class="space-y-3.5 sm:space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-2.5 sm:gap-3">
        <!-- 单条液态玻璃分类胶囊轨（仅当存在 2 个及以上分类时展示） -->
        <div
          v-if="portal.categories.length > 1"
          v-liquid-glass
          class="liquid-glass liquid-pill p-1 inline-flex items-center gap-0.5 overflow-x-auto no-scrollbar max-w-full"
        >
          <button
            type="button"
            class="h-7 px-3.5 rounded-full text-xs font-medium shrink-0 transition-colors cursor-pointer"
            :class="
              activeCategory === 'ALL'
                ? 'ui-pill-active'
                : 'text-zinc-200/85 hover:text-white hover:bg-white/10'
            "
            @click="activeCategory = 'ALL'"
          >
            {{ t('home.allApps') }}
          </button>
          <button
            v-for="cat in portal.categories"
            :key="cat"
            type="button"
            class="h-7 px-3 rounded-full text-xs font-medium shrink-0 transition-colors cursor-pointer"
            :class="
              activeCategory === cat
                ? 'ui-pill-active'
                : 'text-zinc-200/85 hover:text-white hover:bg-white/10'
            "
            @click="activeCategory = cat"
          >
            {{ localizeCategory(cat) }}
          </button>
        </div>

        <!-- 紧凑双按钮胶囊：添加 + 全部应用 -->
        <div
          v-liquid-glass
          class="liquid-glass liquid-pill h-9 px-1 inline-flex items-center gap-0.5 shrink-0 ml-auto"
        >
          <button
            type="button"
            class="btn-secondary btn-icon-sm !w-7 !h-7"
            :title="t('allApps.addApp')"
            :aria-label="t('allApps.addApp')"
            @click="appManagerOpen = true"
          >
            <Plus class="w-4 h-4 ui-accent-text" />
          </button>
          <div class="w-px h-4 bg-white/15 shrink-0" />
          <button
            type="button"
            class="btn-secondary !h-7 !px-2.5 !text-xs gap-1.5"
            @click="portal.openAllApps(router)"
          >
            <LayoutGrid class="w-3.5 h-3.5 ui-accent-text" />
            <span>{{ t('home.allAppsBtn') }}</span>
          </button>
        </div>
      </div>

      <div class="grid grid-cols-3 sm:grid-cols-4 md:grid-cols-5 lg:grid-cols-6 gap-x-3 gap-y-4 sm:gap-x-5 sm:gap-y-5 pt-1">
        <div
          v-for="app in visibleApps"
          :key="app.id"
          :draggable="portal.customizeMode && !portal.isMobile"
          class="home-app-tile group relative py-2 px-2 rounded-2xl flex flex-col items-center text-center gap-1.5 select-none transition-colors duration-150"
          :class="[
            portal.customizeMode
              ? 'is-customizing cursor-grab active:cursor-grabbing border border-dashed border-white/22 bg-white/[0.06]'
              : 'cursor-pointer',
            draggingId === app.id ? 'opacity-45 scale-95 ring-2 ring-sky-400/60' : '',
            dragOverId === app.id && draggingId !== app.id ? 'ring-2 ring-sky-400/70 scale-[1.02] bg-white/[0.08]' : '',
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
            class="absolute top-2 left-2 text-zinc-400/80 pointer-events-none"
            aria-hidden="true"
          >
            <GripVertical class="w-3.5 h-3.5" />
          </div>

          <div class="relative inline-flex">
            <AppIcon
              :icon="app.icon"
              :accent="app.accent"
              size="home"
              class="dock-icon-gloss home-app-icon-motion"
            />
            <span
              v-if="!portal.customizeMode && app.url === '/apps/anydrop' && telemetry.anydropUnread > 0"
              class="keep-light-text absolute -top-1.5 -right-1.5 min-w-[18px] h-[18px] px-1 rounded-full bg-rose-500 text-white text-[10px] font-semibold flex items-center justify-center shadow-md ring-2 ring-[#0e1118]/70"
            >
              {{ telemetry.anydropUnread > 99 ? '99+' : telemetry.anydropUnread }}
            </span>
            <span
              v-else-if="!portal.customizeMode && portal.getAppStackState(app)"
              :title="
                portal.getAppStackState(app) === 'running'
                  ? '运行中'
                  : portal.getAppStackState(app) === 'stopped'
                    ? '未启动'
                    : '容器不存在'
              "
              class="absolute -bottom-0.5 -right-0.5 w-2.5 h-2.5 rounded-full ring-2 ring-[#0e1118]/80"
              :class="
                portal.getAppStackState(app) === 'running'
                  ? 'bg-emerald-400'
                  : portal.getAppStackState(app) === 'stopped'
                    ? 'bg-amber-400'
                    : 'bg-rose-400'
              "
            />
          </div>
          <div class="w-full">
            <div class="home-app-label text-[13px] font-medium text-white truncate">{{ localizeAppTitle(app) }}</div>
          </div>

          <!-- 编辑/移除悬浮按钮（定制模式） -->
          <div
            v-if="portal.customizeMode"
            class="absolute top-1.5 right-1.5 flex items-center gap-1"
            draggable="false"
            @mousedown.stop
            @click.stop
          >
            <button
              type="button"
              :title="t('common.edit')"
              draggable="false"
              class="keep-light-text p-1.5 rounded-full bg-black/65 hover:bg-blue-600 text-zinc-100 hover:text-white text-xs transition-colors"
              @click="openEditModal(app)"
            >
              <Pencil class="w-3 h-3" />
            </button>
            <button
              type="button"
              :title="t('home.removeFromHome')"
              draggable="false"
              class="keep-light-text p-1.5 rounded-full bg-black/65 hover:bg-rose-600 text-zinc-100 hover:text-white text-xs transition-colors"
              @click="removeAppFromHome(app)"
            >
              <X class="w-3 h-3" />
            </button>
          </div>
        </div>

        <!-- 添加应用占位卡片（仅定制模式下展示，打开桌面/Dock 应用开关列表） -->
        <button
          v-if="portal.customizeMode"
          type="button"
          class="rounded-2xl p-3 flex flex-col items-center justify-center text-center gap-2 border border-dashed border-white/20 bg-white/[0.04] hover:bg-white/[0.08] text-zinc-300 hover:text-sky-300 min-h-[104px] transition-colors cursor-pointer"
          @click="appManagerOpen = true"
        >
          <div
            class="w-12 h-12 rounded-[22.5%] bg-white/8 flex items-center justify-center border border-white/12"
          >
            <Plus class="w-5 h-5" />
          </div>
          <span class="text-xs font-medium">{{ t('home.addCardTile') }}</span>
        </button>
      </div>
    </section>

    <!-- 添加信息卡片选择弹窗（实时预览效果） -->
    <Teleport to="body">
      <div
        v-if="widgetModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="widgetModalOpen = false"
      >
        <div class="fluent-popover w-full max-w-5xl max-h-[88dvh] overflow-y-auto rounded-2xl p-5 sm:p-6 space-y-5">
          <div class="flex items-start justify-between gap-3">
            <div>
              <h3 class="text-base font-semibold text-white">{{ t('home.widgetModalTitle') }}</h3>
              <p class="text-xs text-zinc-400 mt-0.5">{{ t('home.widgetModalSub') }}</p>
            </div>
            <button type="button" class="btn-ghost btn-icon-sm" @click="widgetModalOpen = false">✕</button>
          </div>

          <!-- 2 格标准卡片预览 -->
          <div class="space-y-2.5">
            <div class="flex items-center gap-2 text-xs font-medium text-zinc-300">
              <span>{{ t('home.widgetSection2Col') }}</span>
              <span class="px-2 py-0.5 rounded-full text-[10px] bg-sky-500/15 text-sky-300">
                {{ t('home.widgetSpan2') }}
              </span>
            </div>
            <div class="grid grid-cols-1 md:grid-cols-6 gap-3">
              <button
                v-for="item in widgetCatalog2Col"
                :key="item.type"
                type="button"
                class="group relative md:col-span-2 text-left fluent-card rounded-2xl p-4 sm:p-5 overflow-hidden border border-white/10 hover:border-sky-400/50 hover:ring-2 hover:ring-sky-400/25 transition-all cursor-pointer"
                @click="addWidget(item.type, item.span)"
              >
                <div class="pointer-events-none">
                  <PortalWidgetCard :type="item.type" />
                </div>
                <div
                  class="keep-light-text absolute inset-x-0 bottom-0 py-1.5 px-3 bg-gradient-to-t from-black/80 via-black/50 to-transparent flex items-center justify-end gap-1 text-[11px] font-medium text-sky-300 opacity-0 group-hover:opacity-100 transition-opacity"
                >
                  <Plus class="w-3.5 h-3.5" />
                  <span>{{ t('home.widgetClickAdd') }}</span>
                </div>
              </button>
            </div>
          </div>

          <!-- 1 格紧凑卡片预览 -->
          <div class="space-y-2.5">
            <div class="flex items-center gap-2 text-xs font-medium text-zinc-300">
              <span>{{ t('home.widgetSection1Col') }}</span>
              <span class="px-2 py-0.5 rounded-full text-[10px] bg-emerald-500/15 text-emerald-300">
                {{ t('home.widgetSpan1') }}
              </span>
            </div>
            <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-6 gap-3">
              <button
                v-for="item in widgetCatalog1Col"
                :key="item.type"
                type="button"
                class="group relative col-span-1 text-left fluent-card rounded-2xl p-3.5 overflow-hidden border border-white/10 hover:border-emerald-400/50 hover:ring-2 hover:ring-emerald-400/25 transition-all cursor-pointer min-h-[120px]"
                @click="addWidget(item.type, item.span)"
              >
                <div class="pointer-events-none h-full">
                  <PortalWidgetCard :type="item.type" />
                </div>
                <div
                  class="keep-light-text absolute inset-x-0 bottom-0 py-1 px-2 bg-gradient-to-t from-black/85 via-black/55 to-transparent flex items-center justify-center gap-1 text-[10px] font-medium text-emerald-300 opacity-0 group-hover:opacity-100 transition-opacity"
                >
                  <Plus class="w-3 h-3" />
                  <span>{{ t('home.widgetClickAdd') }}</span>
                </div>
              </button>
            </div>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 添加应用列表弹窗（每项提供桌面 / Dock 两个开关） -->
    <Teleport to="body">
      <div
        v-if="appManagerOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="appManagerOpen = false"
      >
        <div class="fluent-popover w-full max-w-2xl max-h-[85dvh] flex flex-col rounded-2xl overflow-hidden">
          <div class="p-5 pb-3.5 border-b border-white/10 space-y-3 shrink-0">
            <div class="flex items-start justify-between gap-3">
              <div>
                <h3 class="text-base font-semibold text-white">{{ t('home.appManagerTitle') }}</h3>
                <p class="text-xs text-zinc-400 mt-0.5">{{ t('home.appManagerSub') }}</p>
              </div>
              <button type="button" class="btn-ghost btn-icon-sm" @click="appManagerOpen = false">✕</button>
            </div>

            <div class="flex items-center gap-2.5">
              <div class="flex-1 min-w-0">
                <SearchInput
                  v-model="appManagerQuery"
                  size="sm"
                  :placeholder="t('allApps.searchPlaceholder')"
                />
              </div>
              <button type="button" class="btn-soft btn-sm shrink-0" @click="openCreateFromManager">
                <Plus class="w-3.5 h-3.5" />
                <span>{{ t('home.createCustomApp') }}</span>
              </button>
            </div>
          </div>

          <div class="overflow-y-auto p-3 sm:p-4 space-y-1.5 flex-1">
            <div
              v-for="app in filteredManagerApps"
              :key="app.id"
              class="flex items-center justify-between gap-3 rounded-xl px-3 py-2.5 bg-white/[0.03] hover:bg-white/[0.06] border border-white/6 transition-colors"
            >
              <div class="flex items-center gap-3 min-w-0 flex-1">
                <AppIcon :icon="app.icon" :accent="app.accent" size="sm" class="shrink-0" />
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-1.5">
                    <span class="text-sm font-medium text-white truncate">{{ localizeAppTitle(app) }}</span>
                    <span
                      v-if="app.is_system"
                      class="px-1.5 py-0.5 rounded-full text-[10px] bg-sky-500/15 text-sky-300 shrink-0"
                    >
                      {{ t('allApps.coreBadge') }}
                    </span>
                  </div>
                  <p class="text-[11px] text-zinc-400 truncate">{{ localizeAppSubtitle(app) }}</p>
                </div>
              </div>

              <div class="flex items-center gap-4 shrink-0">
                <!-- 桌面开关 -->
                <label class="inline-flex items-center gap-2 cursor-pointer select-none">
                  <span class="text-xs text-zinc-300">{{ t('home.appManagerDesktop') }}</span>
                  <div class="relative inline-flex items-center">
                    <input
                      type="checkbox"
                      :checked="app.is_home"
                      :disabled="togglingAppId === app.id"
                      class="sr-only peer"
                      @change="toggleAppHome(app)"
                    />
                    <div
                      class="ui-toggle-track w-9 h-5 rounded-full transition-all after:content-[''] after:absolute after:top-0.5 after:left-0.5 after:w-4 after:h-4 after:rounded-full after:bg-white after:shadow-sm after:transition-transform peer-checked:after:translate-x-4"
                    />
                  </div>
                </label>

                <!-- Dock 开关 -->
                <label class="inline-flex items-center gap-2 cursor-pointer select-none">
                  <span class="text-xs text-zinc-300">{{ t('home.appManagerDock') }}</span>
                  <div class="relative inline-flex items-center">
                    <input
                      type="checkbox"
                      :checked="app.is_dock"
                      :disabled="togglingAppId === app.id"
                      class="sr-only peer"
                      @change="toggleAppDock(app)"
                    />
                    <div
                      class="ui-toggle-track w-9 h-5 rounded-full transition-all after:content-[''] after:absolute after:top-0.5 after:left-0.5 after:w-4 after:h-4 after:rounded-full after:bg-white after:shadow-sm after:transition-transform peer-checked:after:translate-x-4"
                    />
                  </div>
                </label>
              </div>
            </div>

            <div
              v-if="filteredManagerApps.length === 0"
              class="py-10 text-center text-xs text-zinc-500"
            >
              {{ t('allApps.empty') }}
            </div>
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
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  Check,
  GripVertical,
  LayoutGrid,
  LogOut,
  Moon,
  Pencil,
  Plus,
  Search,
  Settings,
  SlidersHorizontal,
  Sun,
  X,
} from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import type { PortalApp, PortalAppInput, PortalWidget } from '@/api/client'
import AppFormModal from '@/components/AppFormModal.vue'
import AppIcon from '@/components/AppIcon.vue'
import NotificationBell from '@/components/NotificationBell.vue'
import PortalWidgetCard from '@/components/PortalWidgetCard.vue'
import SearchInput from '@/components/SearchInput.vue'
import { localizeAppSubtitle, localizeAppTitle, localizeCategory, useI18n, type MessageKey } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import { formatUptime } from '@/utils/format'
import { resolveWeatherMeta } from '@/utils/weather'

const { t, locale } = useI18n()
const router = useRouter()
const session = useSessionStore()
const portal = usePortalStore()
const telemetry = useTelemetryStore()
const toast = useToastStore()

const activeCategory = ref('ALL')

watch(
  () => portal.categories.length,
  (len) => {
    if (len <= 1 && activeCategory.value !== 'ALL') {
      activeCategory.value = 'ALL'
    }
  },
)
const modalOpen = ref(false)
const editingApp = ref<PortalApp | null>(null)
const widgetModalOpen = ref(false)
const appManagerOpen = ref(false)
const appManagerQuery = ref('')
const togglingAppId = ref<number | null>(null)
const now = ref(new Date())

const widgets = computed(() => portal.settings.widgets ?? [])

const widgetCatalog: { type: string; span: 1 | 2; titleKey: MessageKey; descKey: MessageKey }[] = [
  { type: 'cpu_load', span: 2, titleKey: 'widget.cpu_load.title', descKey: 'widget.cpu_load.desc' },
  { type: 'mem_storage', span: 2, titleKey: 'widget.mem_storage.title', descKey: 'widget.mem_storage.desc' },
  { type: 'network_io', span: 2, titleKey: 'widget.network_io.title', descKey: 'widget.network_io.desc' },
  { type: 'cpu_chart', span: 2, titleKey: 'widget.cpu_chart.title', descKey: 'widget.cpu_chart.desc' },
  { type: 'mem_chart', span: 2, titleKey: 'widget.mem_chart.title', descKey: 'widget.mem_chart.desc' },
  { type: 'net_chart', span: 2, titleKey: 'widget.net_chart.title', descKey: 'widget.net_chart.desc' },
  { type: 'cpu_mini', span: 1, titleKey: 'widget.cpu_mini.title', descKey: 'widget.cpu_mini.desc' },
  { type: 'mem_mini', span: 1, titleKey: 'widget.mem_mini.title', descKey: 'widget.mem_mini.desc' },
  { type: 'disk_mini', span: 1, titleKey: 'widget.disk_mini.title', descKey: 'widget.disk_mini.desc' },
  { type: 'net_mini', span: 1, titleKey: 'widget.net_mini.title', descKey: 'widget.net_mini.desc' },
  { type: 'uptime_mini', span: 1, titleKey: 'widget.uptime_mini.title', descKey: 'widget.uptime_mini.desc' },
  { type: 'load_mini', span: 1, titleKey: 'widget.load_mini.title', descKey: 'widget.load_mini.desc' },
  { type: 'docker_mini', span: 1, titleKey: 'widget.docker_mini.title', descKey: 'widget.docker_mini.desc' },
  { type: 'agents_mini', span: 1, titleKey: 'widget.agents_mini.title', descKey: 'widget.agents_mini.desc' },
  { type: 'cpu_chart_mini', span: 1, titleKey: 'widget.cpu_chart_mini.title', descKey: 'widget.cpu_chart_mini.desc' },
  { type: 'mem_chart_mini', span: 1, titleKey: 'widget.mem_chart_mini.title', descKey: 'widget.mem_chart_mini.desc' },
  { type: 'net_chart_mini', span: 1, titleKey: 'widget.net_chart_mini.title', descKey: 'widget.net_chart_mini.desc' },
  { type: 'top_procs', span: 2, titleKey: 'widget.top_procs.title', descKey: 'widget.top_procs.desc' },
  { type: 'temp_mini', span: 1, titleKey: 'widget.temp_mini.title', descKey: 'widget.temp_mini.desc' },
  { type: 'disk_io_mini', span: 1, titleKey: 'widget.disk_io_mini.title', descKey: 'widget.disk_io_mini.desc' },
  { type: 'services_mini', span: 1, titleKey: 'widget.services_mini.title', descKey: 'widget.services_mini.desc' },
  { type: 'weather_card', span: 2, titleKey: 'widget.weather_card.title', descKey: 'widget.weather_card.desc' },
  { type: 'weather_mini', span: 1, titleKey: 'widget.weather_mini.title', descKey: 'widget.weather_mini.desc' },
]
const widgetCatalog2Col = computed(() => widgetCatalog.filter((w) => w.span === 2))
const widgetCatalog1Col = computed(() => widgetCatalog.filter((w) => w.span === 1))

const filteredManagerApps = computed(() => {
  const q = appManagerQuery.value.trim().toLowerCase()
  if (!q) return portal.apps
  return portal.apps.filter((a) => {
    const title = localizeAppTitle(a).toLowerCase()
    const sub = localizeAppSubtitle(a).toLowerCase()
    return title.includes(q) || sub.includes(q) || a.url.toLowerCase().includes(q)
  })
})

async function toggleAppHome(app: PortalApp) {
  togglingAppId.value = app.id
  try {
    await portal.batchAppsAction(app.is_home ? 'remove_home' : 'add_home', [app.id])
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.save'))
  } finally {
    togglingAppId.value = null
  }
}

async function toggleAppDock(app: PortalApp) {
  togglingAppId.value = app.id
  try {
    await portal.batchAppsAction(app.is_dock ? 'remove_dock' : 'add_dock', [app.id])
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.save'))
  } finally {
    togglingAppId.value = null
  }
}

function openCreateFromManager() {
  appManagerOpen.value = false
  openCreateModal()
}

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
const inlineWeather = computed(() => portal.weather)
const inlineWeatherMeta = computed(() =>
  resolveWeatherMeta(inlineWeather.value?.weather_code ?? 0, inlineWeather.value?.is_day ?? true),
)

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

async function removeAppFromHome(app: PortalApp) {
  try {
    await portal.batchAppsAction('remove_home', [app.id])
    toast.success(t('home.removedFromHome', { title: localizeAppTitle(app) }))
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
