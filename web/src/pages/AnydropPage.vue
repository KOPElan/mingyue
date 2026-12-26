<template>
  <div
    class="relative flex flex-col min-h-0 flex-1 overflow-hidden"
    :class="
      inAppModal
        ? 'h-full'
        : 'h-[calc(100dvh-96px)] md:h-full'
    "
    @dragover.prevent="dragActive = true"
    @dragleave.self="dragActive = false"
    @drop.prevent="handleDrop"
  >
    <!-- 顶部标题栏居中搜索框（点击或输入自动切换为检索页面） -->
    <AppHeaderPortal position="center">
      <SearchInput
        ref="searchInputRef"
        v-model="drawerQuery"
        variant="glass"
        :placeholder="t('anydrop.searchPlaceholder')"
        :clear-label="t('common.clear')"
        class="w-full max-w-md min-w-0"
        @focus="enterSearchMode"
        @click="enterSearchMode"
        @keydown="onHeaderSearchKeydown"
      >
        <template #suffix>
          <button
            type="button"
            class="btn-ghost btn-icon-xs shrink-0 !w-7 !h-7 relative"
            :class="searchMode || hasActiveDrawerFilter ? 'ui-accent-text' : 'text-zinc-400 hover:text-white'"
            :title="t('anydrop.searchMedia')"
            :aria-label="t('anydrop.searchMedia')"
            @click.stop="toggleSearchMode"
          >
            <SlidersHorizontal class="w-3.5 h-3.5" />
            <span
              v-if="hasActiveDrawerFilter"
              class="absolute top-1 right-1 w-1.5 h-1.5 rounded-full bg-sky-400 shadow-[0_0_6px_rgba(56,189,248,0.7)]"
            />
          </button>
        </template>
      </SearchInput>
    </AppHeaderPortal>

    <!-- 移动端抽屉遮罩（点击空白关闭左侧主题栏） -->
    <div
      v-if="mobileSidebarOpen"
      class="md:hidden fixed inset-0 z-20 bg-black/35"
      aria-hidden="true"
      @click="mobileSidebarOpen = false"
    />

    <!-- 全区拖拽上传高亮层 -->
    <div
      v-if="dragActive"
      class="absolute inset-0 z-40 rounded-2xl bg-sky-500/15 flex items-center justify-center pointer-events-none"
    >
      <div class="app-panel rounded-2xl px-10 py-8 border-2 border-dashed border-sky-400 text-center space-y-2">
        <Upload class="w-9 h-9 text-sky-400 mx-auto" />
        <p class="text-base font-semibold text-white">
          {{ t('anydrop.dropTitle', { topic: localizeTopicName(activeTopic?.name) }) }}
        </p>
        <p class="text-xs text-zinc-400">{{ t('anydrop.dropSub') }}</p>
      </div>
    </div>

    <!-- 一体化多栏工作台：左侧主题轨道 + 中间对话主栏 + 右侧检索抽屉 -->
    <div class="app-panel rounded-2xl overflow-hidden flex flex-1 min-h-0 min-w-0 relative">
    <!-- 左侧主题列表轨道 -->
    <aside
      class="app-sidebar-rail shrink-0 flex flex-col overflow-hidden border-r border-[var(--canvas-border)] transition-[width] duration-200 ease-out"
      :class="[
        mobileSidebarOpen
          ? 'flex absolute inset-y-0 left-0 z-30 shadow-2xl w-56 lg:w-60'
          : [
              'hidden md:flex',
              isSidebarCompact ? 'md:w-[60px]' : 'w-56 lg:w-60',
            ],
      ]"
    >
      <!-- 侧边栏头 + 新建主题 + 折叠按钮 -->
      <div
        class="border-b border-[var(--canvas-border)] shrink-0"
        :class="
          isSidebarCompact
            ? 'py-2 px-1.5 flex flex-col items-center gap-1.5'
            : 'px-3.5 py-2.5 flex items-center justify-between gap-2'
        "
      >
        <span v-if="!isSidebarCompact" class="text-[11px] font-medium text-zinc-400 truncate">
          {{ t('anydrop.topics', { count: activeTopics.length }) }}
        </span>
        <div
          class="flex items-center gap-0.5 shrink-0"
          :class="isSidebarCompact ? 'flex-col gap-1.5' : ''"
        >
          <button
            v-if="isSidebarCompact"
            type="button"
            class="hidden md:inline-flex btn-ghost btn-icon-xs"
            :title="t('common.expandSidebar')"
            :aria-label="t('common.expandSidebar')"
            @mouseenter="
              showSidebarHover($event, {
                label: t('common.expandSidebar'),
                icon: PanelLeftOpen,
                iconClass: 'text-zinc-300',
              })
            "
            @focus="
              showSidebarHover($event, {
                label: t('common.expandSidebar'),
                icon: PanelLeftOpen,
                iconClass: 'text-zinc-300',
              })
            "
            @mouseleave="hideSidebarHover"
            @blur="hideSidebarHover"
            @click="toggleSidebarCollapsed"
          >
            <PanelLeftOpen class="w-3.5 h-3.5" />
          </button>
          <button
            type="button"
            :title="t('anydrop.createTopicTitle')"
            :aria-label="t('anydrop.createTopicTitle')"
            class="btn-ghost btn-icon-xs"
            @mouseenter="
              showSidebarHover($event, {
                label: t('anydrop.createTopicTitle'),
                icon: Plus,
                iconClass: 'text-sky-400',
                iconWrapClass: 'bg-sky-500/15',
              })
            "
            @focus="
              showSidebarHover($event, {
                label: t('anydrop.createTopicTitle'),
                icon: Plus,
                iconClass: 'text-sky-400',
                iconWrapClass: 'bg-sky-500/15',
              })
            "
            @mouseleave="hideSidebarHover"
            @blur="hideSidebarHover"
            @click="hideSidebarHover(); openCreateTopicModal()"
          >
            <Plus class="w-3.5 h-3.5" />
          </button>
          <button
            v-if="!isSidebarCompact"
            type="button"
            class="hidden md:inline-flex btn-ghost btn-icon-xs"
            :title="t('common.collapseSidebar')"
            :aria-label="t('common.collapseSidebar')"
            @click="toggleSidebarCollapsed"
          >
            <PanelLeftClose class="w-3.5 h-3.5" />
          </button>
        </div>
      </div>

      <!-- 活跃主题列表 -->
      <div
        class="flex-1 overflow-y-auto space-y-3"
        :class="isSidebarCompact ? 'p-2 no-scrollbar' : 'p-2.5'"
        @scroll="hideSidebarHover"
      >
        <div class="space-y-1">
          <button
            v-for="tp in activeTopics"
            :key="tp.id"
            type="button"
            class="app-nav-item flex items-center rounded-xl text-left cursor-pointer"
            :class="[
              tp.id === activeTopicId ? 'app-nav-item-active' : '',
              isSidebarCompact
                ? 'w-10 h-10 mx-auto p-0 justify-center transition-transform duration-150 hover:scale-110'
                : 'w-full gap-2.5 px-2.5 py-2',
            ]"
            @mouseenter="
              showSidebarHover($event, {
                label: localizeTopicName(tp.name),
                subtitle: tp.last_preview || t('anydrop.noMessages'),
                icon: topicIconComponent(tp.icon),
                iconClass: tp.id === activeTopicId ? 'ui-accent-text' : 'text-zinc-300',
                iconWrapClass: tp.id === activeTopicId ? 'bg-sky-500/18' : 'bg-white/10',
              })
            "
            @focus="
              showSidebarHover($event, {
                label: localizeTopicName(tp.name),
                subtitle: tp.last_preview || t('anydrop.noMessages'),
                icon: topicIconComponent(tp.icon),
                iconClass: tp.id === activeTopicId ? 'ui-accent-text' : 'text-zinc-300',
                iconWrapClass: tp.id === activeTopicId ? 'bg-sky-500/18' : 'bg-white/10',
              })
            "
            @mouseleave="hideSidebarHover"
            @blur="hideSidebarHover"
            @click="hideSidebarHover(); selectTopic(tp.id)"
          >
            <div
              class="w-7 h-7 rounded-lg flex items-center justify-center shrink-0"
              :class="
                tp.id === activeTopicId
                  ? 'bg-sky-500/15 ui-accent-text'
                  : 'bg-zinc-500/10 text-zinc-400'
              "
            >
              <component :is="topicIconComponent(tp.icon)" class="w-3.5 h-3.5" />
            </div>

            <div v-if="!isSidebarCompact" class="min-w-0 flex-1">
              <div class="flex items-center justify-between gap-1.5">
                <span
                  class="text-[13px] truncate"
                  :class="tp.id === activeTopicId ? 'font-semibold text-white' : 'font-medium text-zinc-200'"
                >
                  {{ localizeTopicName(tp.name) }}
                </span>
                <span class="text-[10px] text-zinc-500 shrink-0">
                  {{ tp.last_message_at ? formatShortTime(tp.last_message_at) : '' }}
                </span>
              </div>
              <div class="text-[11px] text-zinc-400 truncate mt-0.5">
                {{ tp.last_preview || t('anydrop.noMessages') }}
              </div>
            </div>
          </button>
        </div>

        <!-- 已归档主题折叠分组 -->
        <div v-if="archivedTopics.length > 0" class="space-y-1 pt-2 border-t border-[var(--canvas-border)]">
          <button
            type="button"
            class="app-nav-item flex items-center rounded-xl text-xs cursor-pointer"
            :class="
              isSidebarCompact
                ? 'w-10 h-10 mx-auto p-0 justify-center transition-transform duration-150 hover:scale-110'
                : 'w-full justify-between px-2.5 py-1.5'
            "
            @mouseenter="
              showSidebarHover($event, {
                label: t('anydrop.archived', { count: archivedTopics.length }),
                icon: Archive,
                iconClass: 'text-zinc-300',
              })
            "
            @focus="
              showSidebarHover($event, {
                label: t('anydrop.archived', { count: archivedTopics.length }),
                icon: Archive,
                iconClass: 'text-zinc-300',
              })
            "
            @mouseleave="hideSidebarHover"
            @blur="hideSidebarHover"
            @click="showArchived = !showArchived"
          >
            <span class="inline-flex items-center gap-2">
              <Archive class="w-3.5 h-3.5" />
              <span v-if="!isSidebarCompact">{{ t('anydrop.archived', { count: archivedTopics.length }) }}</span>
            </span>
            <ChevronDown
              v-if="!isSidebarCompact"
              class="w-3.5 h-3.5 transition-transform"
              :class="showArchived ? 'rotate-180' : ''"
            />
          </button>

          <div v-if="showArchived" class="space-y-1">
            <button
              v-for="tp in archivedTopics"
              :key="tp.id"
              type="button"
              class="app-nav-item flex items-center rounded-xl text-left text-xs cursor-pointer"
              :class="[
                tp.id === activeTopicId ? 'app-nav-item-active' : '',
                isSidebarCompact
                  ? 'w-10 h-10 mx-auto p-0 justify-center transition-transform duration-150 hover:scale-110'
                  : 'w-full gap-2.5 px-2.5 py-2',
              ]"
              @mouseenter="
                showSidebarHover($event, {
                  label: localizeTopicName(tp.name),
                  subtitle: tp.last_preview || t('anydrop.noMessages'),
                  icon: topicIconComponent(tp.icon),
                  iconClass: 'text-zinc-300',
                  badge: tp.message_count,
                })
              "
              @focus="
                showSidebarHover($event, {
                  label: localizeTopicName(tp.name),
                  subtitle: tp.last_preview || t('anydrop.noMessages'),
                  icon: topicIconComponent(tp.icon),
                  iconClass: 'text-zinc-300',
                  badge: tp.message_count,
                })
              "
              @mouseleave="hideSidebarHover"
              @blur="hideSidebarHover"
              @click="hideSidebarHover(); selectTopic(tp.id)"
            >
              <component :is="topicIconComponent(tp.icon)" class="w-3.5 h-3.5 shrink-0" />
              <span v-if="!isSidebarCompact" class="truncate flex-1">{{ localizeTopicName(tp.name) }}</span>
              <span v-if="!isSidebarCompact" class="text-[10px] text-zinc-500">{{ tp.message_count }}</span>
            </button>
          </div>
        </div>
      </div>

      <!-- 底部存储路径提示 -->
      <div
        class="border-t border-[var(--canvas-border)] text-[11px] text-zinc-500 flex items-center shrink-0"
        :class="isSidebarCompact ? 'py-2.5 justify-center' : 'px-3.5 py-2 gap-2'"
        @mouseenter="
          showSidebarHover($event, {
            label: storageDir || '~/Anydrop',
            icon: FolderOpen,
            iconClass: 'text-amber-400',
            iconWrapClass: 'bg-amber-500/15',
          })
        "
        @mouseleave="hideSidebarHover"
      >
        <FolderOpen class="w-3.5 h-3.5 text-zinc-500 shrink-0" />
        <span v-if="!isSidebarCompact" class="truncate font-mono" :title="storageDir">{{ storageDir || '~/Anydrop' }}</span>
      </div>
    </aside>

    <!-- 中间主列：聊天时间流 / 检索视图切换 -->
    <div class="flex-1 min-w-0 flex flex-col min-h-0">
      <!-- 检索与筛选视图（日期筛选 + 消息类别筛选，点击结果直接跳回对应消息） -->
      <section
        v-if="searchMode"
        class="flex-1 flex flex-col min-w-0 min-h-0 overflow-hidden"
      >
        <div class="shrink-0 px-4 sm:px-5 py-3.5 border-b border-[var(--canvas-border)] space-y-3">
          <div class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2 min-w-0">
              <button
                type="button"
                class="md:hidden btn-ghost btn-icon-sm shrink-0"
                :aria-label="t('anydrop.topics', { count: activeTopics.length })"
                @click="mobileSidebarOpen = !mobileSidebarOpen"
              >
                <Menu class="w-4 h-4" />
              </button>
              <h2 class="text-sm font-semibold text-white truncate">{{ t('anydrop.drawerTitle') }}</h2>
              <span class="text-[11px] font-mono px-1.5 py-0.5 rounded-full bg-sky-500/12 text-sky-400 shrink-0">
                {{ drawerResults.length }}
              </span>
              <span class="hidden sm:inline text-xs text-zinc-400 truncate">
                · {{ localizeTopicName(activeTopic?.name) }}
              </span>
            </div>

            <div class="flex items-center gap-1.5 shrink-0">
              <button
                v-if="hasActiveDrawerFilter"
                type="button"
                class="btn-ghost btn-sm"
                @click="resetAllSearchFilters"
              >
                {{ t('common.clear') }}
              </button>
              <button
                type="button"
                class="btn-ghost btn-sm"
                @click="exitSearchMode"
              >
                <ArrowLeft class="w-3.5 h-3.5" />
                <span>{{ t('common.back') }}</span>
              </button>
            </div>
          </div>

          <!-- 第一行：日期筛选 -->
          <div class="flex flex-wrap items-center gap-2">
            <span class="inline-flex items-center gap-1 text-[11px] text-zinc-400 shrink-0">
              <Calendar class="w-3.5 h-3.5 ui-accent-text" />
              <span>{{ t('anydrop.dateSearch') }}</span>
            </span>

            <div class="flex flex-wrap items-center gap-1.5">
              <button
                v-for="preset in datePresets"
                :key="preset.value"
                type="button"
                class="ui-pill ui-pill-sm"
                :class="drawerDatePreset === preset.value && !drawerDate ? 'ui-pill-active' : ''"
                @click="selectDatePreset(preset.value)"
              >
                {{ preset.label }}
              </button>
            </div>

            <input
              v-model="drawerDate"
              type="date"
              class="ui-input ui-input-sm w-auto"
              @change="onExactDatePicked"
            />

            <button
              v-if="drawerDatePreset !== 'all' || drawerDate"
              type="button"
              class="text-[11px] ui-accent-text hover:opacity-80 cursor-pointer"
              @click="clearDateFilter"
            >
              {{ t('anydrop.resetDate') }}
            </button>
          </div>

          <!-- 第二行：消息类别筛选 -->
          <div class="flex flex-wrap items-center gap-1.5">
            <button
              v-for="tab in filterTabs"
              :key="tab.value"
              type="button"
              class="ui-pill ui-pill-sm"
              :class="drawerFilter === tab.value ? 'ui-pill-active' : ''"
              @click="drawerFilter = tab.value"
            >
              {{ tab.label }}
            </button>
          </div>
        </div>

        <!-- 检索结果区 -->
        <div class="flex-1 overflow-y-auto px-4 sm:px-5 py-4">
          <div v-if="drawerLoading" class="py-16 text-center text-xs text-zinc-400">
            {{ t('anydrop.searching') }}
          </div>
          <div v-else-if="drawerResults.length === 0" class="py-20 text-center text-xs text-zinc-500">
            {{ t('anydrop.noMatch') }}
          </div>

          <!-- 图片分类采用自适应多列缩略图网格 -->
          <div v-else-if="drawerFilter === 'image'" class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3">
            <button
              v-for="item in drawerResults"
              :key="item.id"
              type="button"
              class="group relative rounded-xl overflow-hidden border border-[var(--canvas-border)] hover:border-sky-400/60 bg-black/40 aspect-square text-left cursor-pointer"
              @click="jumpToMessage(item.id)"
            >
              <img
                :src="`/api/v1/anydrop/messages/${item.id}/raw`"
                :alt="item.file_name"
                class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-200"
              />
              <div
                class="keep-light-text absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/85 via-black/40 to-transparent p-2"
              >
                <div class="text-[10px] text-white truncate">{{ item.file_name }}</div>
                <div class="text-[9px] text-zinc-300">{{ formatShortTime(item.created_at) }}</div>
              </div>
            </button>
          </div>

          <!-- 文本 / 链接 / 视频 / 文件 / 全部：结果卡片列表，点击直达聊天位置 -->
          <div v-else class="space-y-2.5">
            <button
              v-for="item in drawerResults"
              :key="item.id"
              type="button"
              class="app-subpanel w-full rounded-xl hover:border-sky-400/45 p-3 text-left transition-all space-y-1.5 cursor-pointer"
              @click="jumpToMessage(item.id)"
            >
              <div class="flex items-center justify-between gap-2 text-[10px]">
                <span class="px-1.5 py-0.5 rounded bg-sky-500/12 text-sky-400 font-medium">
                  {{ kindLabel(item.kind) }}
                </span>
                <span class="text-zinc-500">{{ formatFullTime(item.created_at) }}</span>
              </div>

              <div class="text-xs sm:text-[13px] text-zinc-100 line-clamp-2 break-all leading-relaxed">
                {{ item.file_name || item.link_title || item.content }}
              </div>

              <div class="text-[10px] ui-accent-text flex items-center justify-between">
                <span>{{ item.file_size ? formatBytes(item.file_size) : item.device_label }}</span>
                <span>{{ t('anydrop.jumpTo') }}</span>
              </div>
            </button>
          </div>
        </div>
      </section>

      <!-- 聊天记录与悬浮操作栏/输入栏（使用 v-show 保留滚动 DOM 与 messageRefs） -->
      <section
        v-show="!searchMode"
        class="flex-1 flex flex-col min-w-0 min-h-0 relative overflow-hidden"
      >
        <!-- 右上角悬浮液态玻璃操作组（多选时原地替换为单条批量操作栏） -->
        <div
          v-if="!selectMode"
          class="absolute top-3 inset-x-3 sm:top-3.5 sm:inset-x-4 z-20 flex items-center justify-between gap-2 pointer-events-none"
        >
          <!-- 移动端左上角悬浮主题切换按钮（桌面端左侧主题栏常驻，左上角保持留白） -->
          <button
            v-liquid-glass
            type="button"
            class="md:hidden liquid-glass liquid-pill liquid-glass-popover pointer-events-auto h-[38px] px-2.5 inline-flex items-center gap-1.5 max-w-[46%] min-w-0"
            :aria-label="t('anydrop.topics', { count: activeTopics.length })"
            @click="mobileSidebarOpen = !mobileSidebarOpen"
          >
            <Menu class="w-4 h-4 shrink-0" />
            <span class="text-xs font-semibold text-white truncate">
              {{ localizeTopicName(activeTopic?.name) }}
            </span>
          </button>
          <div class="hidden md:block" />

          <!-- 右上角悬浮液态玻璃操作组（仅图标：多选 / 手机扫码 / 更多操作） -->
          <div
            v-liquid-glass
            class="liquid-glass liquid-pill liquid-glass-popover pointer-events-auto h-[38px] px-1 inline-flex items-center gap-0.5 shrink-0"
          >
            <button
              type="button"
              class="btn-ghost btn-icon-sm shrink-0"
              :title="t('anydrop.select')"
              :aria-label="t('anydrop.select')"
              @click="toggleSelectMode"
            >
              <CheckSquare class="w-4 h-4 text-sky-400" />
            </button>

            <div class="h-4 w-px bg-[var(--canvas-border)] shrink-0" />

            <button
              type="button"
              class="btn-ghost btn-icon-sm shrink-0"
              :title="t('anydrop.mobileConnect')"
              :aria-label="t('anydrop.mobileConnect')"
              @click="openQrModal"
            >
              <QrCode class="w-4 h-4 text-violet-400" />
            </button>

            <div class="h-4 w-px bg-[var(--canvas-border)] shrink-0" />

            <button
              ref="topicMenuBtnRef"
              type="button"
              class="btn-ghost btn-icon-sm shrink-0"
              :title="t('anydrop.renameTopic')"
              :aria-label="t('anydrop.renameTopic')"
              @click="toggleTopicMenu"
            >
              <MoreVertical class="w-4 h-4" />
            </button>
          </div>
        </div>

        <div
          v-else
          class="absolute top-3 inset-x-3 sm:top-3.5 sm:inset-x-4 z-20"
        >
          <div
            v-liquid-glass
            class="liquid-glass liquid-pill liquid-glass-popover h-[40px] pl-1.5 pr-1 flex items-center justify-between gap-2 w-full"
          >
            <div class="flex items-center gap-2 min-w-0">
              <button
                type="button"
                class="btn-ghost btn-icon-sm shrink-0"
                :title="t('common.cancel')"
                :aria-label="t('common.cancel')"
                @click="toggleSelectMode"
              >
                <X class="w-4 h-4" />
              </button>
              <div class="h-4 w-px bg-[var(--canvas-border)] shrink-0" />
              <span class="px-2.5 py-0.5 rounded-full text-xs font-semibold ui-pill-active shrink-0">
                {{ t('anydrop.selectedMsgs', { count: selectedIds.size }) }}
              </span>
            </div>

            <div class="flex items-center gap-0.5 shrink-0">
              <button
                type="button"
                class="btn-ghost btn-sm"
                @click="toggleSelectAllMessages"
              >
                <CheckSquare class="w-3.5 h-3.5 text-sky-400" />
                <span>{{ allMessagesSelected ? t('anydrop.unselectAll') : t('anydrop.selectAll') }}</span>
              </button>

              <div class="h-4 w-px bg-[var(--canvas-border)] mx-1 shrink-0" />

              <button
                type="button"
                :disabled="selectedIds.size === 0"
                class="btn-danger-solid h-[32px] px-3.5 shrink-0"
                @click="batchDeleteSelected"
              >
                <Trash2 class="w-3.5 h-3.5" />
                <span>{{ t('anydrop.batchDelete', { count: selectedIds.size }) }}</span>
              </button>
            </div>
          </div>
        </div>

        <!-- 中间可滚动聊天时间流 -->
        <div
          ref="chatScrollRef"
          class="flex-1 overflow-y-auto px-4 sm:px-5 pt-16 pb-24 space-y-5"
          @click="topicMenuOpen = false"
        >
        <div v-if="loadingMessages && messages.length === 0" class="py-16 text-center text-sm text-zinc-400">
          {{ t('anydrop.loadingMsgs') }}
        </div>

        <div
          v-else-if="messages.length === 0"
          class="h-full flex flex-col items-center justify-center text-center space-y-3 py-12"
        >
          <div class="w-14 h-14 rounded-2xl bg-sky-500/15 border border-sky-400/25 flex items-center justify-center">
            <MessageSquare class="w-7 h-7 text-sky-400" />
          </div>
          <div class="space-y-1">
            <p class="text-sm font-medium text-zinc-200">
              {{ t('anydrop.emptyTopic', { topic: localizeTopicName(activeTopic?.name) }) }}
            </p>
            <p class="text-xs text-zinc-400">
              {{ t('anydrop.emptyTopicHint') }}
            </p>
          </div>
        </div>

        <button
          v-if="historyEnd"
          type="button"
          class="btn-soft btn-sm sticky top-0 z-10 mx-auto"
          @click="loadTopicMessages(true)"
        >
          {{ t('anydrop.returnLatest') }}
        </button>

        <!-- 聊天气泡列表（时间正序，点击搜索结果精准滚动定位并高亮！） -->
        <div
          v-for="msg in messages"
          :key="msg.id"
          :ref="(el) => setMessageRef(msg.id, el as HTMLElement | null)"
          class="group flex items-start gap-3 transition-all duration-300"
        >
          <!-- 多选复选框 -->
          <input
            v-if="selectMode"
            type="checkbox"
            :checked="selectedIds.has(msg.id)"
            class="ui-checkbox mt-3"
            @change="toggleMessageSelect(msg.id)"
          />

          <div class="max-w-xl w-full space-y-1.5">
            <!-- 聊天气泡主体（子画布层次，兼顾明暗双主题对比度） -->
            <div
              class="app-subpanel rounded-2xl overflow-hidden transition-all duration-200"
              :class="[
                highlightedId === msg.id
                  ? 'ring-2 ring-sky-400 shadow-[0_0_24px_rgba(56,189,248,0.28)] scale-[1.01]'
                  : selectMode && selectedIds.has(msg.id)
                    ? 'ring-1 ring-[var(--accent-top)]'
                    : msg.pinned
                      ? 'ring-1 ring-amber-400/45'
                      : '',
                msg.kind === 'image' || msg.kind === 'video' ? 'p-2.5' : 'px-4 py-3',
              ]"
            >
              <!-- 图片气泡（顶部大图 + 底部文件名/大小/下载按钮条） -->
              <template v-if="msg.kind === 'image'">
                <img
                  :src="`/api/v1/anydrop/messages/${msg.id}/raw`"
                  :alt="msg.file_name"
                  class="w-full max-h-80 object-cover rounded-xl bg-black/40 cursor-zoom-in"
                  @click="lightboxUrl = `/api/v1/anydrop/messages/${msg.id}/raw`"
                />
                <div class="flex items-center justify-between gap-3 pt-2.5 px-1.5">
                  <div class="flex items-center gap-2.5 min-w-0">
                    <div class="w-8 h-8 rounded-lg bg-sky-500/12 flex items-center justify-center shrink-0">
                      <ImageIcon class="w-4 h-4 text-sky-400" />
                    </div>
                    <div class="min-w-0">
                      <div class="text-[13px] font-medium text-white truncate">{{ msg.file_name }}</div>
                      <div class="text-[11px] font-mono text-zinc-400">{{ formatBytes(msg.file_size) }}</div>
                    </div>
                  </div>
                  <a
                    :href="`/api/v1/anydrop/messages/${msg.id}/raw?download=1`"
                    title="下载原图"
                    class="btn-ghost btn-icon-sm shrink-0"
                  >
                    <Download class="w-4 h-4" />
                  </a>
                </div>
              </template>

              <!-- 视频气泡 -->
              <template v-else-if="msg.kind === 'video'">
                <video
                  :src="`/api/v1/anydrop/messages/${msg.id}/raw`"
                  controls
                  class="w-full max-h-80 rounded-xl bg-black"
                />
                <div class="flex items-center justify-between gap-3 pt-2.5 px-1.5">
                  <div class="flex items-center gap-2.5 min-w-0">
                    <div class="w-8 h-8 rounded-lg bg-violet-500/12 flex items-center justify-center shrink-0">
                      <Film class="w-4 h-4 text-violet-400" />
                    </div>
                    <div class="min-w-0">
                      <div class="text-[13px] font-medium text-white truncate">{{ msg.file_name }}</div>
                      <div class="text-[11px] font-mono text-zinc-400">{{ formatBytes(msg.file_size) }}</div>
                    </div>
                  </div>
                  <a
                    :href="`/api/v1/anydrop/messages/${msg.id}/raw?download=1`"
                    title="下载视频"
                    class="btn-ghost btn-icon-sm shrink-0"
                  >
                    <Download class="w-4 h-4" />
                  </a>
                </div>
              </template>

              <!-- 链接富卡片气泡 -->
              <a
                v-else-if="msg.kind === 'link'"
                :href="msg.content"
                target="_blank"
                rel="noopener noreferrer"
                class="block space-y-1.5 group/link"
              >
                <div class="flex items-center gap-2 text-[13.5px] font-semibold text-white group-hover/link:ui-accent-text transition-colors">
                  <ExternalLink class="w-4 h-4 text-sky-400 shrink-0" />
                  <span class="truncate">{{ msg.link_title || msg.content }}</span>
                </div>
                <p v-if="msg.link_desc" class="text-xs text-zinc-300 line-clamp-2 leading-relaxed">
                  {{ msg.link_desc }}
                </p>
                <div class="text-[11px] font-mono text-zinc-400 truncate">{{ msg.content }}</div>
              </a>

              <!-- 通用文件附件气泡 -->
              <div v-else-if="msg.kind === 'file'" class="flex items-center justify-between gap-3">
                <div class="flex items-center gap-3 min-w-0">
                  <div class="w-10 h-10 rounded-xl bg-sky-500/12 flex items-center justify-center shrink-0">
                    <FileText class="w-5 h-5 text-sky-400" />
                  </div>
                  <div class="min-w-0">
                    <div class="text-[13px] font-medium text-white truncate">{{ msg.file_name }}</div>
                    <div class="text-[11px] font-mono text-zinc-400">{{ formatBytes(msg.file_size) }}</div>
                  </div>
                </div>
                <a
                  :href="`/api/v1/anydrop/messages/${msg.id}/raw?download=1`"
                  class="btn-secondary btn-icon-sm shrink-0"
                  title="下载文件"
                >
                  <Download class="w-4 h-4" />
                </a>
              </div>

              <!-- 纯文本聊天气泡 -->
              <pre
                v-else
                class="text-[13.5px] text-zinc-100 whitespace-pre-wrap break-words font-sans leading-relaxed"
              >{{ msg.content }}</pre>
            </div>

            <!-- 气泡下方时间戳 + 设备来源 + 悬浮快捷操作 -->
            <div class="flex items-center justify-between gap-2 px-1 text-[11px] text-zinc-500">
              <div class="flex items-center gap-1.5">
                <span class="w-1.5 h-1.5 rounded-full bg-sky-400/70" />
                <span>{{ formatFullTime(msg.created_at) }}</span>
                <span v-if="msg.device_label">· {{ msg.device_label }}</span>
                <span v-if="msg.pinned" class="text-amber-400 font-medium">· ★ {{ t('anydrop.pinned') }}</span>
              </div>

              <div class="flex items-center gap-0.5 opacity-80 sm:opacity-0 sm:group-hover:opacity-100 transition-opacity">
                <button
                  v-if="msg.content"
                  type="button"
                  title="复制文字"
                  class="btn-ghost btn-icon-xs"
                  @click="copyText(msg.content)"
                >
                  <Copy class="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  :title="msg.pinned ? '取消置顶' : '置顶收藏'"
                  class="btn-ghost btn-icon-xs"
                  :class="msg.pinned ? '!text-amber-400' : ''"
                  @click="togglePin(msg)"
                >
                  <Pin class="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  title="删除"
                  class="btn-ghost btn-icon-xs hover:!bg-rose-500/18 hover:!text-rose-400"
                  @click="deleteSingleMessage(msg)"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 底部悬浮液态玻璃输入栏 -->
      <div class="absolute bottom-3 inset-x-3 sm:bottom-4 sm:inset-x-4 z-20 pointer-events-none space-y-2">
        <div
          v-if="uploading"
          v-liquid-glass
          class="liquid-glass liquid-glass-popover pointer-events-auto rounded-2xl px-3.5 py-2 space-y-1"
        >
          <div class="flex justify-between text-xs ui-accent-text">
            <span>正在流式上传附件到「{{ activeTopic?.name }}」({{ uploadPercent }}%)...</span>
          </div>
          <div class="h-1.5 w-full rounded-full bg-zinc-500/15 overflow-hidden">
            <div
              class="h-full rounded-full bg-gradient-to-r from-sky-400 to-blue-500 transition-all"
              :style="{ width: `${uploadPercent}%` }"
            />
          </div>
        </div>

        <div
          v-liquid-glass
          class="liquid-glass liquid-pill liquid-glass-popover !rounded-[24px] pointer-events-auto px-2 py-1.5 flex items-end gap-1.5"
        >
          <div class="flex items-center gap-0.5 pb-0.5 shrink-0">
            <button
              type="button"
              title="发送图片或视频"
              class="btn-ghost btn-icon-sm hover:!text-sky-400"
              @click="mediaInputRef?.click()"
            >
              <ImageIcon class="w-4 h-4" />
            </button>
            <input
              ref="mediaInputRef"
              type="file"
              accept="image/*,video/*"
              multiple
              class="hidden"
              @change="handleFileSelect"
            />

            <button
              type="button"
              title="发送任意文件附件"
              class="btn-ghost btn-icon-sm hover:!text-sky-400"
              @click="fileInputRef?.click()"
            >
              <Paperclip class="w-4 h-4" />
            </button>
            <input
              ref="fileInputRef"
              type="file"
              multiple
              class="hidden"
              @change="handleFileSelect"
            />
          </div>

          <textarea
            v-model="draftText"
            rows="1"
            :placeholder="t('anydrop.composerPlaceholder')"
            class="flex-1 bg-transparent text-[13.5px] text-white placeholder-zinc-400 py-1.5 px-1 focus:outline-none resize-none max-h-32 leading-relaxed"
            @keydown.ctrl.enter.prevent="sendText"
            @keydown.meta.enter.prevent="sendText"
            @paste="handlePaste"
          />

          <button
            type="button"
            :disabled="sending || !draftText.trim()"
            title="发送 (Ctrl + Enter)"
            class="btn-primary !p-0 w-8 h-8 shrink-0"
            @click="sendText"
          >
            <ArrowUp class="w-4 h-4 stroke-[2.5]" />
          </button>
        </div>
      </div>
      </section>
    </div>
    </div>

    <!-- 主题操作下拉菜单（Teleport 至 body，避免被裁剪与嵌套 backdrop-filter） -->
    <Teleport to="body">
      <div
        v-if="topicMenuOpen"
        class="fixed inset-0 z-40"
        @click="topicMenuOpen = false"
      />
      <div
        v-if="topicMenuOpen && activeTopic"
        class="fluent-popover fixed z-50 w-48 rounded-2xl p-1.5 text-xs space-y-0.5"
        :style="{ top: `${topicMenuPos.top}px`, right: `${topicMenuPos.right}px` }"
      >
        <button
          type="button"
          class="w-full flex items-center gap-2 px-3 py-2 rounded-lg text-zinc-200 hover:bg-[var(--canvas-row-hover)] text-left transition-colors cursor-pointer"
          @click="openEditTopicModal"
        >
          <Pencil class="w-3.5 h-3.5 text-sky-400" />
          <span>{{ t('anydrop.renameTopic') }}</span>
        </button>
        <button
          v-if="!activeTopic.is_default"
          type="button"
          class="w-full flex items-center gap-2 px-3 py-2 rounded-lg text-zinc-200 hover:bg-[var(--canvas-row-hover)] text-left transition-colors cursor-pointer"
          @click="toggleArchiveTopic"
        >
          <Archive class="w-3.5 h-3.5 text-amber-400" />
          <span>{{ activeTopic.archived ? t('anydrop.unarchiveTopic') : t('anydrop.archiveTopic') }}</span>
        </button>
        <div class="my-1 border-t border-[var(--canvas-border)]" />
        <button
          type="button"
          :disabled="activeTopic.is_default"
          class="w-full flex items-center gap-2 px-3 py-2 rounded-lg text-left transition-colors"
          :class="
            activeTopic.is_default
              ? 'text-zinc-500 cursor-not-allowed'
              : 'text-rose-400 hover:bg-rose-500/15 cursor-pointer'
          "
          @click="openDeleteTopicConfirm"
        >
          <Trash2 class="w-3.5 h-3.5" />
          <span>{{ activeTopic.is_default ? t('anydrop.deleteTopicLocked') : t('anydrop.deleteTopic') }}</span>
        </button>
      </div>
    </Teleport>

    <!-- 新建 / 编辑主题弹窗 -->
    <Teleport to="body">
      <div
        v-if="topicModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="topicModalOpen = false"
      >
        <form
          class="fluent-popover w-full max-w-md rounded-2xl p-6 space-y-4"
          @submit.prevent="saveTopic"
        >
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">
              {{ editingTopic ? t('anydrop.editTopicTitle') : t('anydrop.createTopicTitle') }}
            </h3>
            <button type="button" class="btn-ghost btn-icon-sm" :aria-label="t('common.close')" @click="topicModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1">{{ t('anydrop.topicName') }}</label>
            <input
              v-model="topicForm.name"
              required
              :placeholder="t('anydrop.topicNamePlaceholder')"
              class="ui-input ui-input-md"
            />
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1">{{ t('anydrop.topicDesc') }}</label>
            <input
              v-model="topicForm.description"
              :placeholder="t('anydrop.topicDescPlaceholder')"
              class="ui-input ui-input-md"
            />
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1.5">{{ t('anydrop.topicIcon') }}</label>
            <div class="grid grid-cols-5 gap-2">
              <button
                v-for="opt in topicIconOptions"
                :key="opt.value"
                type="button"
                class="p-2.5 rounded-xl border flex flex-col items-center gap-1 text-[11px] transition-colors"
                :class="
                  topicForm.icon === opt.value
                    ? 'ui-accent-active'
                    : 'app-subpanel text-zinc-400 hover:text-white'
                "
                @click="topicForm.icon = opt.value"
              >
                <component :is="opt.comp" class="w-4 h-4" />
                <span>{{ opt.label }}</span>
              </button>
            </div>
          </div>

          <div class="flex justify-end gap-2 pt-2 border-t border-[var(--canvas-border)]">
            <button
              type="button"
              class="btn-ghost"
              @click="topicModalOpen = false"
            >
              {{ t('common.cancel') }}
            </button>
            <button
              type="submit"
              :disabled="savingTopic"
              class="btn-primary px-5"
            >
              {{ savingTopic ? t('common.saving') : t('anydrop.saveTopic') }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <!-- 删除主题二次确认弹窗 -->
    <Teleport to="body">
      <div
        v-if="deleteTopicModal.open && activeTopic"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="deleteTopicModal.open = false"
      >
        <div class="fluent-popover w-full max-w-md rounded-2xl p-6 border border-rose-400/30 space-y-4">
          <div class="flex items-start gap-3">
            <div class="w-10 h-10 rounded-xl bg-rose-500/20 border border-rose-400/35 flex items-center justify-center shrink-0">
              <AlertTriangle class="w-5 h-5 text-rose-300" />
            </div>
            <div class="space-y-1">
              <h3 class="text-base font-semibold text-white">
                {{ t('anydrop.deleteConfirmTitle', { topic: localizeTopicName(activeTopic.name) }) }}
              </h3>
              <p class="text-xs text-zinc-300 leading-relaxed">
                {{ t('anydrop.deleteConfirmBody', { count: messages.length }) }}
              </p>
            </div>
          </div>

          <div class="flex justify-end gap-2 pt-2 border-t border-[var(--canvas-border)]">
            <button
              type="button"
              :disabled="deleteTopicModal.busy"
              class="btn-ghost"
              @click="deleteTopicModal.open = false"
            >
              {{ t('common.cancel') }}
            </button>
            <button
              type="button"
              :disabled="deleteTopicModal.busy"
              class="btn-danger-solid px-5"
              @click="confirmDeleteTopic"
            >
              {{ deleteTopicModal.busy ? t('common.deleting') : t('anydrop.confirmDeleteTopic') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 图片全屏灯箱 -->
    <Teleport to="body">
      <div
        v-if="lightboxUrl"
        class="fixed inset-0 z-50 bg-black/88 flex items-center justify-center p-4 cursor-zoom-out"
        @click="lightboxUrl = ''"
      >
        <img :src="lightboxUrl" class="max-h-[92vh] max-w-[94vw] rounded-2xl shadow-2xl" />
      </div>
    </Teleport>

    <!-- 手机扫码直连 & 快捷指令弹窗 -->
    <Teleport to="body">
      <div
        v-if="qrModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="qrModalOpen = false"
      >
        <div class="fluent-popover w-full max-w-lg max-h-[90dvh] overflow-y-auto rounded-2xl p-5 sm:p-6 space-y-4">
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">{{ t('anydrop.qrModalTitle') }}</h3>
            <button type="button" class="btn-ghost btn-icon-sm" :aria-label="t('common.close')" @click="qrModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <p class="text-xs text-zinc-300">
            {{ t('anydrop.qrDesc', { topic: localizeTopicName(activeTopic?.name) }) }}
          </p>

          <!-- 二维码画布 -->
          <div class="flex flex-col items-center gap-3 py-2">
            <div class="p-3.5 rounded-2xl bg-white shadow-xl">
              <svg
                v-if="qrSvg.size > 0"
                :viewBox="`0 0 ${qrSvg.size} ${qrSvg.size}`"
                class="w-44 h-44 block"
                shape-rendering="crispEdges"
              >
                <rect width="100%" height="100%" fill="#ffffff" />
                <path :d="qrSvg.path" fill="#090c14" />
              </svg>
            </div>

            <div class="w-full space-y-2">
              <label class="block text-[11px] text-zinc-400">{{ t('anydrop.lanHostLabel') }}</label>
              <div class="flex items-center gap-2">
                <input v-model="qrTargetUrl" type="text" class="ui-input ui-input-sm font-mono flex-1" />
                <button type="button" class="btn-secondary btn-sm shrink-0" @click="copyQuickText(qrTargetUrl)">
                  <Copy class="w-3.5 h-3.5" />
                </button>
              </div>
              <div v-if="lanIPs.length > 0" class="flex flex-wrap gap-1.5">
                <button
                  v-for="ip in lanIPs"
                  :key="ip"
                  type="button"
                  class="ui-pill !text-[11px] !py-0.5 !px-2.5 font-mono"
                  @click="selectLanIP(ip)"
                >
                  {{ ip }}
                </button>
              </div>
            </div>
          </div>

          <!-- iOS 快捷指令 / 脚本投递示例 -->
          <div class="app-subpanel rounded-xl p-3.5 space-y-2">
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-semibold text-white">{{ t('anydrop.shortcutTitle') }}</span>
              <button
                type="button"
                class="text-[11px] text-sky-400 hover:underline"
                @click="goCreatePat"
              >
                {{ t('anydrop.goCreatePat') }}
              </button>
            </div>
            <p class="text-[11px] text-zinc-400 leading-relaxed">{{ t('anydrop.shortcutDesc') }}</p>
            <div class="keep-light-text relative rounded-lg bg-[#090c14] border border-white/10 p-2.5">
              <pre class="text-[11px] font-mono text-sky-300 whitespace-pre-wrap break-all pr-8">{{ shortcutCurlSnippet }}</pre>
              <button
                type="button"
                class="btn-ghost btn-icon-sm absolute top-1.5 right-1.5"
                @click="copyQuickText(shortcutCurlSnippet)"
              >
                <Copy class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </Teleport>

    <SidebarHoverPill :state="sidebarHover" />
  </div>
</template>

<script setup lang="ts">
import { computed, inject, nextTick, onMounted, onUnmounted, reactive, ref, watch, type Component } from 'vue'
import {
  AlertTriangle,
  Archive,
  ArrowLeft,
  ArrowUp,
  BookOpen,
  Briefcase,
  Calendar,
  CheckSquare,
  ChevronDown,
  Copy,
  Download,
  ExternalLink,
  FileText,
  Film,
  FolderOpen,
  Home,
  Image as ImageIcon,
  Menu,
  MessageSquare,
  MoreVertical,
  PanelLeftClose,
  PanelLeftOpen,
  Paperclip,
  Pencil,
  Pin,
  Plus,
  QrCode,
  SlidersHorizontal,
  Sparkles,
  Trash2,
  Upload,
  X,
} from 'lucide-vue-next'
import {
  apiClient,
  extractApiError,
  uploadMultipartWithProgress,
  type AnydropMessage,
  type AnydropTopic,
} from '@/api/client'
import { useRoute, useRouter } from 'vue-router'
import AppHeaderPortal from '@/components/AppHeaderPortal.vue'
import SearchInput from '@/components/SearchInput.vue'
import SidebarHoverPill from '@/components/SidebarHoverPill.vue'
import { useAppHeader } from '@/composables/useAppHeader'
import { useCollapsibleSidebar } from '@/composables/useCollapsibleSidebar'
import { localizeTopicName, useI18n } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import { formatBytes } from '@/utils/format'
import { copyToClipboard } from '@/utils/clipboard'
import { generateQRCodeSvgPath } from '@/utils/qrcode'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const inAppModal = inject<boolean>('inAppModal', false)
const telemetry = useTelemetryStore()
const toast = useToastStore()

const topics = ref<AnydropTopic[]>([])
const activeTopicId = ref<number>(1)
const storageDir = ref('')
const showArchived = ref(false)
const mobileSidebarOpen = ref(false)
const {
  collapsed: sidebarCollapsed,
  hover: sidebarHover,
  showHover: showSidebarHover,
  hideHover: hideSidebarHover,
  toggleCollapsed: toggleSidebarCollapsed,
} = useCollapsibleSidebar('mingyue.sidebar.collapsed.anydrop', { minDesktopWidth: 768 })
const isSidebarCompact = computed(() => sidebarCollapsed.value && !mobileSidebarOpen.value)
const topicMenuOpen = ref(false)
const topicMenuBtnRef = ref<HTMLElement | null>(null)
const topicMenuPos = reactive({ top: 0, right: 16 })

function toggleTopicMenu() {
  if (topicMenuOpen.value) {
    topicMenuOpen.value = false
    return
  }
  const rect = topicMenuBtnRef.value?.getBoundingClientRect()
  if (rect) {
    topicMenuPos.top = rect.bottom + 8
    topicMenuPos.right = Math.max(12, window.innerWidth - rect.right)
  }
  topicMenuOpen.value = true
}

const messages = ref<AnydropMessage[]>([])
const historyEnd = ref<number>()
const loadingMessages = ref(false)
const chatScrollRef = ref<HTMLElement | null>(null)
const messageRefs = new Map<number, HTMLElement>()
const highlightedId = ref<number | null>(null)
let highlightTimer: ReturnType<typeof setTimeout> | null = null

// 发送区状态
const drafts = reactive(new Map<number, string>())
const draftText = computed({
  get: () => drafts.get(activeTopicId.value) ?? '',
  set: (text: string) => {
    if (text) drafts.set(activeTopicId.value, text)
    else drafts.delete(activeTopicId.value)
  },
})
const pendingTopics = reactive(new Set<number>())
const sending = computed(() => pendingTopics.has(activeTopicId.value))
let listRequest = 0
let topicsRequest = 0
let searchRequest = 0
const uploading = ref(false)
const uploadPercent = ref(0)
const dragActive = ref(false)
const mediaInputRef = ref<HTMLInputElement | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)
const lightboxUrl = ref('')

// 多选模式
const selectMode = ref(false)
const selectedIds = ref<Set<number>>(new Set())

// 检索与筛选视图状态
const searchMode = ref(false)
const searchInputRef = ref<InstanceType<typeof SearchInput> | null>(null)
const drawerQuery = ref('')
const drawerFilter = ref<'all' | 'pinned' | 'text' | 'link' | 'image' | 'video' | 'file'>('all')
const drawerDatePreset = ref<'all' | 'today' | '7d' | '30d'>('all')
const drawerDate = ref('')
const drawerLoading = ref(false)
const drawerRemoteMessages = ref<AnydropMessage[] | null>(null)

const datePresets = computed<{ value: typeof drawerDatePreset.value; label: string }[]>(() => [
  { value: 'all', label: t('anydrop.dateAll') },
  { value: 'today', label: t('anydrop.dateToday') },
  { value: '7d', label: t('anydrop.date7d') },
  { value: '30d', label: t('anydrop.date30d') },
])

// 删除主题二次确认弹窗
const deleteTopicModal = reactive({
  open: false,
  busy: false,
})

const filterTabs = computed<{ value: typeof drawerFilter.value; label: string }[]>(() => [
  { value: 'all', label: t('anydrop.filterAll') },
  { value: 'pinned', label: t('anydrop.pinned') },
  { value: 'text', label: t('anydrop.filterText') },
  { value: 'link', label: t('anydrop.filterLink') },
  { value: 'image', label: t('anydrop.filterImage') },
  { value: 'video', label: t('anydrop.filterVideo') },
  { value: 'file', label: t('anydrop.filterFile') },
])

// 主题弹窗
const topicModalOpen = ref(false)
const editingTopic = ref<AnydropTopic | null>(null)
const savingTopic = ref(false)
const topicForm = reactive({
  name: '',
  description: '',
  icon: 'message-square',
})

const topicIconOptions: { value: string; label: string; comp: Component }[] = [
  { value: 'home', label: '默认', comp: Home },
  { value: 'message-square', label: '日常', comp: MessageSquare },
  { value: 'briefcase', label: '工作', comp: Briefcase },
  { value: 'sparkles', label: '灵感', comp: Sparkles },
  { value: 'book', label: '笔记', comp: BookOpen },
]

function topicIconComponent(icon: string): Component {
  return topicIconOptions.find((o) => o.value === icon)?.comp ?? MessageSquare
}

const activeTopics = computed(() => topics.value.filter((t) => !t.archived))
const archivedTopics = computed(() => topics.value.filter((t) => t.archived))
const activeTopic = computed(() => topics.value.find((t) => t.id === activeTopicId.value) ?? topics.value[0] ?? null)

function computeDateBounds(): { from?: string; to?: string } {
  if (drawerDate.value) {
    const parts = drawerDate.value.split('-').map((n) => Number(n))
    if (parts.length === 3 && parts[0] && parts[1] && parts[2]) {
      const start = new Date(parts[0], parts[1] - 1, parts[2], 0, 0, 0, 0)
      const end = new Date(parts[0], parts[1] - 1, parts[2], 23, 59, 59, 999)
      return { from: start.toISOString(), to: end.toISOString() }
    }
  }
  const now = new Date()
  if (drawerDatePreset.value === 'today') {
    const start = new Date(now.getFullYear(), now.getMonth(), now.getDate(), 0, 0, 0, 0)
    return { from: start.toISOString(), to: now.toISOString() }
  }
  if (drawerDatePreset.value === '7d') {
    const start = new Date(now.getTime() - 7 * 24 * 60 * 60 * 1000)
    return { from: start.toISOString(), to: now.toISOString() }
  }
  if (drawerDatePreset.value === '30d') {
    const start = new Date(now.getTime() - 30 * 24 * 60 * 60 * 1000)
    return { from: start.toISOString(), to: now.toISOString() }
  }
  return {}
}

async function fetchDateFilteredMessages() {
  const request = ++searchRequest
  const topic = activeTopicId.value
  drawerLoading.value = false
  const bounds = computeDateBounds()
  if (!bounds.from && !bounds.to) {
    drawerRemoteMessages.value = null
    return
  }
  drawerLoading.value = true
  try {
    const { data, error } = await apiClient.GET('/api/v1/anydrop/messages', {
      params: {
        query: {
          topic_id: activeTopicId.value,
          date_from: bounds.from,
          date_to: bounds.to,
          limit: 500,
        },
      },
    })
    if (request !== searchRequest || topic !== activeTopicId.value) return
    if (error || !data) {
      toast.error(extractApiError(error, '按日期检索失败'))
      return
    }
    drawerRemoteMessages.value = data.messages ?? []
  } finally {
    if (request === searchRequest) drawerLoading.value = false
  }
}

function selectDatePreset(preset: typeof drawerDatePreset.value) {
  drawerDate.value = ''
  drawerDatePreset.value = preset
  void fetchDateFilteredMessages()
}

function onExactDatePicked() {
  if (drawerDate.value) {
    drawerDatePreset.value = 'all'
  }
  void fetchDateFilteredMessages()
}

function clearDateFilter() {
  ++searchRequest
  drawerLoading.value = false
  drawerDate.value = ''
  drawerDatePreset.value = 'all'
  drawerRemoteMessages.value = null
}

// 抽屉内对当前主题消息做即时分类 + 关键词 + 日期检索（最新优先方便翻找，点击直接跳主聊天框）
const drawerResults = computed(() => {
  const source = drawerRemoteMessages.value ?? messages.value
  const q = drawerQuery.value.trim().toLowerCase()
  return [...source]
    .reverse()
    .filter((m) => {
      if (drawerFilter.value === 'pinned' && !m.pinned) return false
      if (drawerFilter.value !== 'all' && drawerFilter.value !== 'pinned' && m.kind !== drawerFilter.value) {
        return false
      }
      if (!q) return true
      return (
        m.content.toLowerCase().includes(q) ||
        m.file_name.toLowerCase().includes(q) ||
        m.link_title.toLowerCase().includes(q) ||
        m.link_desc.toLowerCase().includes(q)
      )
    })
})

function setMessageRef(id: number, el: HTMLElement | null) {
  if (el) messageRefs.set(id, el)
  else messageRefs.delete(id)
}

async function scrollToBottom(request: number) {
  await nextTick()
  if (request !== listRequest) return
  const el = chatScrollRef.value
  if (!el) return
  el.scrollTo({
    top: el.scrollHeight,
    behavior: 'auto',
  })
}

async function jumpToMessage(msgId: number) {
  const search = searchRequest
  const topic = activeTopicId.value
  if (!messageRefs.has(msgId)) {
    const request = ++listRequest
    loadingMessages.value = false
    const { data, error } = await apiClient.GET('/api/v1/anydrop/messages', {
      params: { query: { topic_id: topic, through_id: msgId, limit: 500 } },
    })
    if (request !== listRequest || search !== searchRequest || !searchMode.value || topic !== activeTopicId.value) return
    if (error || !data?.messages?.some((msg) => msg.id === msgId && msg.topic_id === topic)) {
      toast.info('未找到该消息，请刷新搜索结果')
      return
    }
    messages.value = data.messages
    historyEnd.value = msgId
    await nextTick()
  }
  const targetEl = messageRefs.get(msgId)
  if (!targetEl || topic !== activeTopicId.value || search !== searchRequest) return
  searchMode.value = false
  await nextTick()
  if (messageRefs.get(msgId) !== targetEl || searchMode.value) return
  targetEl.scrollIntoView({ behavior: 'smooth', block: 'center' })
  highlightedId.value = msgId
  if (highlightTimer) clearTimeout(highlightTimer)
  highlightTimer = setTimeout(() => {
    highlightedId.value = null
  }, 2400)
}

async function loadTopics() {
  const request = ++topicsRequest
  const { data, error } = await apiClient.GET('/api/v1/anydrop/topics')
  if (request !== topicsRequest) return
  if (error || !data) {
    toast.error(extractApiError(error, '加载主题列表失败'))
    return
  }
  storageDir.value = data.storage_dir
  topics.value = data.topics ?? []
  if (topics.value.length > 0 && !topics.value.some((t) => t.id === activeTopicId.value)) {
    await selectTopic(topics.value[0]!.id)
  }
}

async function loadTopicMessages(autoScrollBottom = false, throughId?: number) {
  const request = ++listRequest
  const topic = activeTopicId.value
  loadingMessages.value = true
  try {
    const { data, error } = await apiClient.GET('/api/v1/anydrop/messages', {
      params: {
        query: {
          topic_id: activeTopicId.value,
          kind: 'all',
          through_id: throughId,
          limit: 300,
        },
      },
    })
    if (request !== listRequest || topic !== activeTopicId.value) return
    if (error || !data) {
      toast.error(extractApiError(error, '加载主题消息失败'))
      return
    }
    messages.value = data.messages ?? []
    historyEnd.value = throughId
    if (autoScrollBottom) {
      await scrollToBottom(request)
    }
  } finally {
    if (request === listRequest) loadingMessages.value = false
  }
}

async function selectTopic(id: number) {
  if (activeTopicId.value !== id) {
    messages.value = []
    historyEnd.value = undefined
    highlightedId.value = null
  }
  activeTopicId.value = id
  mobileSidebarOpen.value = false
  topicMenuOpen.value = false
  searchMode.value = false
  selectMode.value = false
  selectedIds.value = new Set()
  drawerQuery.value = ''
  clearDateFilter()
  await loadTopicMessages(true)
}

function toggleSelectMode() {
  selectMode.value = !selectMode.value
  if (!selectMode.value) selectedIds.value = new Set()
}

function toggleMessageSelect(id: number) {
  const next = new Set(selectedIds.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  selectedIds.value = next
}

const allMessagesSelected = computed(
  () => messages.value.length > 0 && messages.value.every((m) => selectedIds.value.has(m.id)),
)

function toggleSelectAllMessages() {
  if (allMessagesSelected.value) {
    selectedIds.value = new Set()
  } else {
    selectedIds.value = new Set(messages.value.map((m) => m.id))
  }
}

async function batchDeleteSelected() {
  const ids = Array.from(selectedIds.value)
  if (ids.length === 0) return
  if (!window.confirm(`确认批量删除已选中的 ${ids.length} 条消息及关联附件吗？`)) return

  const { data, error } = await apiClient.POST('/api/v1/anydrop/messages/batch/delete', {
    body: { ids, delete_files: true },
  })
  if (error || !data) {
    toast.error(extractApiError(error, '批量删除失败'))
    return
  }
  toast.success(`已删除 ${data.deleted} 条消息`)
  selectMode.value = false
  selectedIds.value = new Set()
  await Promise.all([loadTopics(), loadTopicMessages(false)])
}

function enterSearchMode() {
  topicMenuOpen.value = false
  if (selectMode.value) {
    selectMode.value = false
    selectedIds.value = new Set()
  }
  searchMode.value = true
}

function exitSearchMode() {
  searchMode.value = false
}

async function toggleSearchMode() {
  if (searchMode.value) {
    exitSearchMode()
    return
  }
  enterSearchMode()
  await nextTick()
  searchInputRef.value?.focus()
}

function onHeaderSearchKeydown(ev: KeyboardEvent) {
  if (ev.key === 'Escape' && searchMode.value) {
    ev.stopPropagation()
    exitSearchMode()
    ;(ev.target as HTMLElement | null)?.blur()
  }
}

function resetAllSearchFilters() {
  drawerQuery.value = ''
  drawerFilter.value = 'all'
  clearDateFilter()
}

const hasActiveDrawerFilter = computed(() =>
  Boolean(
    drawerQuery.value.trim() ||
      drawerFilter.value !== 'all' ||
      drawerDatePreset.value !== 'all' ||
      drawerDate.value,
  ),
)

watch(drawerQuery, (val) => {
  if (val.trim() && !searchMode.value) {
    enterSearchMode()
  }
})

async function sendText() {
  const topic = activeTopicId.value
  const draft = draftText.value
  if (pendingTopics.has(topic) || !draft.trim()) return
  pendingTopics.add(topic)
  try {
    const { error } = await apiClient.POST('/api/v1/anydrop/messages', {
      body: { topic_id: topic, content: draft.trim() },
    })
    if (error) {
      toast.error(extractApiError(error, '发送失败'))
      return
    }
    if (drafts.get(topic) === draft) drafts.delete(topic)
    await Promise.all([loadTopics(), topic === activeTopicId.value && loadTopicMessages(true)])
  } finally {
    pendingTopics.delete(topic)
  }
}

async function uploadAttachments(files: FileList | File[]) {
  if (!files || files.length === 0) return
  uploading.value = true
  uploadPercent.value = 0
  try {
    const url = `/api/v1/anydrop/upload?topic_id=${activeTopicId.value}`
    await uploadMultipartWithProgress(url, files, (pct) => {
      uploadPercent.value = pct
    })
    toast.success(`已发送 ${files.length} 个文件到「${activeTopic.value?.name}」`)
    await Promise.all([loadTopics(), loadTopicMessages(true)])
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '附件发送失败')
  } finally {
    uploading.value = false
    uploadPercent.value = 0
  }
}

function handleFileSelect(e: Event) {
  const input = e.target as HTMLInputElement
  if (input.files && input.files.length > 0) {
    uploadAttachments(input.files)
    input.value = ''
  }
}

function handleDrop(e: DragEvent) {
  dragActive.value = false
  if (e.dataTransfer?.files && e.dataTransfer.files.length > 0) {
    uploadAttachments(e.dataTransfer.files)
  }
}

function handlePaste(e: ClipboardEvent) {
  const items = e.clipboardData?.files
  if (items && items.length > 0) {
    e.preventDefault()
    uploadAttachments(items)
  }
}

async function togglePin(msg: AnydropMessage) {
  const { error } = await apiClient.PUT('/api/v1/anydrop/messages/{id}/pin', {
    params: { path: { id: msg.id } },
    body: { pinned: !msg.pinned },
  })
  if (error) {
    toast.error(extractApiError(error, '操作失败'))
    return
  }
  await loadTopicMessages(false)
}

async function deleteSingleMessage(msg: AnydropMessage) {
  if (!window.confirm('确认删除这条消息及关联附件吗？')) return
  const { error } = await apiClient.DELETE('/api/v1/anydrop/messages/{id}', {
    params: { path: { id: msg.id }, query: { delete_file: true } },
  })
  if (error) {
    toast.error(extractApiError(error, '删除失败'))
    return
  }
  await Promise.all([loadTopics(), loadTopicMessages(false)])
}

function openCreateTopicModal() {
  editingTopic.value = null
  topicForm.name = ''
  topicForm.description = ''
  topicForm.icon = 'message-square'
  topicModalOpen.value = true
}

function openEditTopicModal() {
  topicMenuOpen.value = false
  if (!activeTopic.value) return
  editingTopic.value = activeTopic.value
  topicForm.name = activeTopic.value.name
  topicForm.description = activeTopic.value.description
  topicForm.icon = activeTopic.value.icon || 'message-square'
  topicModalOpen.value = true
}

async function saveTopic() {
  if (!topicForm.name.trim()) return
  savingTopic.value = true
  try {
    if (editingTopic.value) {
      const { error } = await apiClient.PUT('/api/v1/anydrop/topics/{id}', {
        params: { path: { id: editingTopic.value.id } },
        body: {
          name: topicForm.name.trim(),
          description: topicForm.description.trim(),
          icon: topicForm.icon,
        },
      })
      if (error) {
        toast.error(extractApiError(error, '更新主题失败'))
        return
      }
      toast.success('主题信息已更新')
      await loadTopics()
    } else {
      const { data, error } = await apiClient.POST('/api/v1/anydrop/topics', {
        body: {
          name: topicForm.name.trim(),
          description: topicForm.description.trim(),
          icon: topicForm.icon,
        },
      })
      if (error || !data) {
        toast.error(extractApiError(error, '创建主题失败'))
        return
      }
      toast.success(`已创建主题「${data.name}」`)
      await loadTopics()
      await selectTopic(data.id)
    }
    topicModalOpen.value = false
  } finally {
    savingTopic.value = false
  }
}

async function toggleArchiveTopic() {
  topicMenuOpen.value = false
  if (!activeTopic.value) return
  const nextArch = !activeTopic.value.archived
  const { error } = await apiClient.PUT('/api/v1/anydrop/topics/{id}', {
    params: { path: { id: activeTopic.value.id } },
    body: { name: activeTopic.value.name, archived: nextArch },
  })
  if (error) {
    toast.error(extractApiError(error, '操作失败'))
    return
  }
  toast.success(nextArch ? '主题已归档' : '已恢复到活跃主题列表')
  await loadTopics()
}

function openDeleteTopicConfirm() {
  topicMenuOpen.value = false
  if (!activeTopic.value || activeTopic.value.is_default) return
  deleteTopicModal.open = true
}

async function confirmDeleteTopic() {
  if (!activeTopic.value || activeTopic.value.is_default) return
  const targetName = activeTopic.value.name
  deleteTopicModal.busy = true
  try {
    const { error } = await apiClient.DELETE('/api/v1/anydrop/topics/{id}', {
      params: { path: { id: activeTopic.value.id }, query: { delete_files: true } },
    })
    if (error) {
      toast.error(extractApiError(error, '删除主题失败'))
      return
    }
    toast.success(`已永久删除主题「${targetName}」及全部历史记录`)
    deleteTopicModal.open = false
    clearDateFilter()
    await loadTopics()
    await loadTopicMessages(true)
  } finally {
    deleteTopicModal.busy = false
  }
}

async function copyText(text: string) {
  const ok = await copyToClipboard(text)
  if (ok) {
    toast.success('已复制到剪贴板')
  } else {
    toast.info('复制受限，请手动选中复制')
  }
}

function kindLabel(kind: string): string {
  const map: Record<string, string> = {
    text: '文字',
    link: '链接',
    image: '图片',
    video: '视频',
    file: '文件',
  }
  return map[kind] ?? kind
}

function formatShortTime(iso: string): string {
  try {
    const d = new Date(iso)
    const now = new Date()
    if (d.toDateString() === now.toDateString()) {
      return d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', hour12: false })
    }
    return `${d.getMonth() + 1}/${d.getDate()}`
  } catch {
    return ''
  }
}

function formatFullTime(iso: string): string {
  try {
    const d = new Date(iso)
    return `${d.getFullYear()}/${String(d.getMonth() + 1).padStart(2, '0')}/${String(d.getDate()).padStart(2, '0')} ${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
  } catch {
    return iso
  }
}

// 跨终端 SSE 实时同步
watch(
  () => telemetry.anydropTick,
  async () => {
    await Promise.all([loadTopics(), loadTopicMessages(!historyEnd.value, historyEnd.value)])
  },
)

const qrModalOpen = ref(false)
const lanIPs = ref<string[]>([])
const qrTargetUrl = ref('')

const qrSvg = computed(() => {
  const txt = qrTargetUrl.value.trim()
  if (!txt) return { size: 0, path: '' }
  try {
    return generateQRCodeSvgPath(txt)
  } catch {
    return { size: 0, path: '' }
  }
})

const shortcutCurlSnippet = computed(() => {
  let origin = window.location.origin
  try {
    origin = new URL(qrTargetUrl.value).origin
  } catch {
    // keep current origin
  }
  return `curl -X POST "${origin}/api/v1/anydrop/messages" \\\n  -H "Authorization: Bearer <YOUR_PAT>" \\\n  -H "Content-Type: application/json" \\\n  -d '{"topic_id":${activeTopicId.value},"content":"Hello from iPhone!","device_label":"iPhone"}'`
})

function buildTopicUrl(hostWithPort: string): string {
  return `${window.location.protocol}//${hostWithPort}/apps/anydrop?topic=${activeTopicId.value}`
}

function selectLanIP(ip: string) {
  const port = window.location.port ? `:${window.location.port}` : ''
  qrTargetUrl.value = buildTopicUrl(`${ip}${port}`)
}

async function openQrModal() {
  qrTargetUrl.value = buildTopicUrl(window.location.host)
  qrModalOpen.value = true
  const { data } = await apiClient.GET('/api/v1/anydrop/connect-info')
  if (data?.lan_ips && data.lan_ips.length > 0) {
    lanIPs.value = data.lan_ips
    const host = window.location.hostname
    const firstIp = data.lan_ips[0]
    if (firstIp && (host === 'localhost' || host === '127.0.0.1')) {
      selectLanIP(firstIp)
    }
  }
}

async function copyQuickText(text: string) {
  const ok = await copyToClipboard(text)
  if (ok) toast.success(t('common.copied'))
  else toast.info(text)
}

function goCreatePat() {
  qrModalOpen.value = false
  void router.push('/system/account')
}

useAppHeader({
  refresh: {
    handler: () => Promise.all([loadTopics(), loadTopicMessages(false)]),
    loading: loadingMessages,
  },
})

onMounted(async () => {
  telemetry.anydropOpen = true
  telemetry.anydropUnread = 0
  await loadTopics()
  const qTopic = Number(route.query.topic)
  if (Number.isFinite(qTopic) && qTopic > 0 && topics.value.some((tp) => tp.id === qTopic)) {
    activeTopicId.value = qTopic
  }
  await loadTopicMessages(true)
})

onUnmounted(() => {
  ++listRequest
  ++topicsRequest
  ++searchRequest
  if (highlightTimer) clearTimeout(highlightTimer)
  telemetry.anydropOpen = false
})
</script>
