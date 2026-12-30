<template>
  <div
    class="relative flex h-full min-h-0 flex-1 flex-col overflow-hidden"
    @dragover.prevent="dragActive = true"
    @dragleave.self="dragActive = false"
    @drop.prevent="handleDrop"
  >
    <!-- 顶部标题栏居中搜索框（点击或输入自动切换为检索页面） -->
    <AppHeaderSearch
      ref="searchInputRef"
      v-model="drawerQuery"
      :placeholder="t('anydrop.searchPlaceholder')"
      @focus="enterSearchMode"
      @click="enterSearchMode"
      @keydown="onHeaderSearchKeydown"
    >
      <template #suffix>
        <MyButton
          variant="ghost" size="icon-xs" class="shrink-0 !w-7 !h-7 relative"
          :class="searchMode || hasActiveDrawerFilter ? 'my-accent-text' : 'text-zinc-400 hover:text-white'"
          :title="t('anydrop.searchMedia')"
          :aria-label="t('anydrop.searchMedia')"
          @click.stop="toggleSearchMode"
        >
          <SlidersHorizontal class="w-3.5 h-3.5" />
          <span
            v-if="hasActiveDrawerFilter"
            class="absolute top-1 right-1 w-1.5 h-1.5 rounded-full bg-sky-400 shadow-[0_0_6px_rgba(56,189,248,0.7)]"
          />
        </MyButton>
      </template>
    </AppHeaderSearch>

    <!-- 全区拖拽上传高亮层 -->
    <div
      v-if="dragActive"
      class="absolute inset-0 z-40 rounded-2xl bg-sky-500/15 flex items-center justify-center pointer-events-none"
    >
      <MyPanel class="rounded-2xl px-10 py-8 border-2 border-dashed border-sky-400 text-center space-y-2">
        <Upload class="w-9 h-9 text-sky-400 mx-auto" />
        <p class="text-base font-semibold text-white">
          {{ t('anydrop.dropTitle', { topic: localizeTopicName(activeTopic?.name) }) }}
        </p>
        <p class="text-xs text-zinc-400">{{ t('anydrop.dropSub') }}</p>
      </MyPanel>
    </div>

    <!-- 一体化多栏工作台：左侧主题轨道 + 中间对话主栏 + 右侧检索抽屉 -->
    <AppWorkspace
      v-model:mobile-open="mobileSidebarOpen"
      :compact="sidebarCollapsed"
      desktop-width="15rem"
      :drawer-title="t('app.anydrop.title')"
      @breakpoint="hideSidebarHover"
    >
      <template #sidebar>
        <!-- 侧边栏头 + 新建主题 + 折叠按钮 -->
        <div
          class="border-b border-[var(--my-canvas-border)] shrink-0"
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
            <MyButton
              v-if="isSidebarCompact"
              variant="ghost" size="icon-xs" class="hidden md:inline-flex"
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
            </MyButton>
            <MyButton
              :title="t('anydrop.createTopicTitle')"
              :aria-label="t('anydrop.createTopicTitle')"
              variant="ghost" size="icon-xs"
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
            </MyButton>
            <MyButton
              v-if="!isSidebarCompact"
              variant="ghost" size="icon-xs" class="hidden md:inline-flex"
              :title="t('common.collapseSidebar')"
              :aria-label="t('common.collapseSidebar')"
              @click="toggleSidebarCollapsed"
            >
              <PanelLeftClose class="w-3.5 h-3.5" />
            </MyButton>
          </div>
        </div>

        <!-- 活跃主题列表 -->
        <div
          class="flex-1 overflow-y-auto space-y-3"
          :class="isSidebarCompact ? 'p-2 no-scrollbar' : 'p-2.5'"
          @scroll="hideSidebarHover"
        >
          <AppSidebarNav
            :label="t('anydrop.topics', { count: activeTopics.length })"
            :items="topicNav"
            :selected="String(activeTopicId)"
            :compact="isSidebarCompact"
            @select="selectTopic($event.topicId)"
          />

          <!-- 已归档主题折叠分组 -->
          <div v-if="archivedTopics.length > 0" class="space-y-1 pt-2 border-t border-[var(--my-canvas-border)]">
            <button
              type="button"
              class="my-nav-item flex items-center rounded-xl text-xs cursor-pointer"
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
              :aria-expanded="showArchived"
              :aria-label="t('anydrop.archived', { count: archivedTopics.length })"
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

            <AppSidebarNav
              v-if="showArchived"
              :label="t('anydrop.archived', { count: archivedTopics.length })"
              :items="archiveNav"
              :selected="String(activeTopicId)"
              :compact="isSidebarCompact"
              @select="selectTopic($event.topicId)"
            />
          </div>
        </div>

        <!-- 底部存储路径提示 -->
        <div
          class="border-t border-[var(--my-canvas-border)] text-[11px] text-zinc-500 flex items-center shrink-0"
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
      </template>

      <!-- 检索与筛选视图（日期筛选 + 消息类别筛选，点击结果直接跳回对应消息） -->
      <section
        v-if="searchMode"
        class="flex-1 flex flex-col min-w-0 min-h-0 overflow-hidden"
      >
        <div class="shrink-0 px-4 sm:px-5 py-3.5 border-b border-[var(--my-canvas-border)] space-y-3">
          <div class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2 min-w-0">
              <MyButton
                variant="ghost" size="icon-sm" class="md:hidden shrink-0"
                :aria-label="t('anydrop.topics', { count: activeTopics.length })"
                aria-haspopup="dialog" :aria-expanded="mobileSidebarOpen"
                @click="mobileSidebarOpen = true"
              >
                <Menu class="w-4 h-4" />
              </MyButton>
              <h2 class="text-sm font-semibold text-white truncate">{{ t('anydrop.drawerTitle') }}</h2>
              <span class="text-[11px] font-mono px-1.5 py-0.5 rounded-full bg-sky-500/12 text-sky-400 shrink-0">
                {{ drawerResults.length }}
              </span>
              <span class="hidden sm:inline text-xs text-zinc-400 truncate">
                · {{ localizeTopicName(activeTopic?.name) }}
              </span>
            </div>

            <div class="flex items-center gap-1.5 shrink-0">
              <MyButton
                v-if="hasActiveDrawerFilter"
                variant="ghost" size="sm"
                @click="resetAllSearchFilters"
              >
                {{ t('common.clear') }}
              </MyButton>
              <MyButton
                variant="ghost" size="sm"
                @click="exitSearchMode"
              >
                <ArrowLeft class="w-3.5 h-3.5" />
                <span>{{ t('common.back') }}</span>
              </MyButton>
            </div>
          </div>

          <!-- 第一行：日期筛选 -->
          <div class="flex flex-wrap items-center gap-2">
            <span class="inline-flex items-center gap-1 text-[11px] text-zinc-400 shrink-0">
              <Calendar class="w-3.5 h-3.5 my-accent-text" />
              <span>{{ t('anydrop.dateSearch') }}</span>
            </span>

            <MyChipGroup :label="t('anydrop.dateSearch')" class="-mx-1 gap-1.5">
              <MyChip
                v-for="preset in datePresets"
                :key="preset.value"
                class="h-7 px-2.5 text-[11px]"
                :active="drawerDatePreset === preset.value && !drawerDate"
                @click="selectDatePreset(preset.value)"
              >
                {{ preset.label }}
              </MyChip>
            </MyChipGroup>

            <MyDatePicker
              v-model="drawerDate" clearable width="13rem"
              :aria-label="t('anydrop.dateSearch')" :picker-label="t('anydrop.dateSearch')"
              :clear-label="t('common.clear')"
              @update:model-value="onExactDatePicked"
            />

            <button
              v-if="drawerDatePreset !== 'all' || drawerDate"
              type="button"
              class="text-[11px] my-accent-text hover:opacity-80 cursor-pointer"
              @click="clearDateFilter"
            >
              {{ t('anydrop.resetDate') }}
            </button>
          </div>

          <!-- 第二行：消息类别筛选 -->
          <MyChipGroup :label="t('anydrop.messageType')" class="-mx-1 gap-1.5">
            <MyChip
              v-for="tab in filterTabs"
              :key="tab.value"
              class="h-7 px-2.5 text-[11px]"
              :active="drawerFilter === tab.value"
              @click="drawerFilter = tab.value"
            >
              {{ tab.label }}
            </MyChip>
          </MyChipGroup>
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
              class="group relative rounded-xl overflow-hidden border border-[var(--my-canvas-border)] hover:border-sky-400/60 bg-black/40 aspect-square text-left cursor-pointer"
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
            <MyPanel as="button" sub
              v-for="item in drawerResults"
              :key="item.id"
              type="button"
              class="w-full rounded-xl hover:border-sky-400/45 p-3 text-left transition-all space-y-1.5 cursor-pointer"
              @click="jumpToMessage(item.id)"
            >
              <div class="flex items-center justify-between gap-2 text-[10px]">
                <span class="px-1.5 py-0.5 rounded bg-sky-500/12 text-sky-400 font-medium">
                  {{ item.is_reference ? t('files.reference') : kindLabel(item.kind) }}
                </span>
                <span class="text-zinc-500">{{ formatFullTime(item.created_at) }}</span>
              </div>

              <div class="text-xs sm:text-[13px] text-zinc-100 line-clamp-2 break-all leading-relaxed">
                {{ item.file_name || item.link_title || item.content }}
              </div>

              <div class="text-[10px] my-accent-text flex items-center justify-between">
                <span>{{ item.file_size ? formatBytes(item.file_size) : item.device_label }}</span>
                <span>{{ t('anydrop.jumpTo') }}</span>
              </div>
            </MyPanel>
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
          <MyCapsule
            as="button"
            glass
            type="button"
            class="md:hidden my-glass-popover pointer-events-auto h-[38px] px-2.5 inline-flex items-center gap-1.5 max-w-[46%] min-w-0"
            :aria-label="t('anydrop.topics', { count: activeTopics.length })"
            aria-haspopup="dialog" :aria-expanded="mobileSidebarOpen"
            @click="mobileSidebarOpen = true"
          >
            <Menu class="w-4 h-4 shrink-0" />
            <span class="text-xs font-semibold text-white truncate">
              {{ localizeTopicName(activeTopic?.name) }}
            </span>
          </MyCapsule>
          <div class="hidden md:block" />

          <!-- 右上角悬浮液态玻璃操作组（仅图标：多选 / 手机扫码 / 更多操作） -->
          <MyCapsule
            glass
            class="my-glass-popover pointer-events-auto h-[38px] px-1 inline-flex items-center gap-0.5 shrink-0"
          >
            <MyButton
              variant="ghost" size="icon-sm" class="shrink-0"
              :title="t('anydrop.select')"
              :aria-label="t('anydrop.select')"
              @click="toggleSelectMode"
            >
              <CheckSquare class="w-4 h-4 text-sky-400" />
            </MyButton>

            <div class="h-4 w-px bg-[var(--my-canvas-border)] shrink-0" />

            <MyButton
              variant="ghost" size="icon-sm" class="shrink-0"
              :title="t('anydrop.mobileConnect')"
              :aria-label="t('anydrop.mobileConnect')"
              @click="openQrModal"
            >
              <QrCode class="w-4 h-4 text-violet-400" />
            </MyButton>

            <div class="h-4 w-px bg-[var(--my-canvas-border)] shrink-0" />

            <MyMenu
              placement="bottom-end"
              v-if="activeTopic"
              v-model:open="topicMenuOpen"
              :items="topicMenuItems"
              @select="selectTopicAction"
              :label="t('anydrop.topicActions')"
              panel-class="w-48 max-h-[70dvh]"
            >
              <template #trigger>
                <MyButton
                  variant="ghost" size="icon-sm"
                  aria-haspopup="menu"
                  :aria-expanded="topicMenuOpen"
                  :title="t('anydrop.topicActions')"
                  :aria-label="t('anydrop.topicActions')"
                >
                  <MoreVertical class="w-4 h-4" />
                </MyButton>
              </template>
              <template #icon="{ item }">
                <Pencil v-if="item.id === 'edit'" class="w-3.5 h-3.5 text-sky-400" />
                <Archive v-else-if="item.id === 'archive'" class="w-3.5 h-3.5 text-amber-400" />
                <Trash2 v-else class="w-3.5 h-3.5" />
              </template>
            </MyMenu>
          </MyCapsule>
        </div>

        <div
          v-else
          class="absolute top-3 inset-x-3 sm:top-3.5 sm:inset-x-4 z-20"
        >
          <MyCapsule
            glass
            class="my-glass-popover h-[40px] pl-1.5 pr-1 flex items-center justify-between gap-2 w-full"
          >
            <div class="flex items-center gap-2 min-w-0">
              <MyButton
                variant="ghost" size="icon-sm" class="shrink-0"
                :title="t('common.cancel')"
                :aria-label="t('common.cancel')"
                @click="toggleSelectMode"
              >
                <X class="w-4 h-4" />
              </MyButton>
              <div class="h-4 w-px bg-[var(--my-canvas-border)] shrink-0" />
              <MyBadge tone="accent" class="shrink-0" role="status">
                {{ t('anydrop.selectedMsgs', { count: selectedIds.size }) }}
              </MyBadge>
            </div>

            <div class="flex items-center gap-0.5 shrink-0">
              <MyButton
                variant="ghost" size="sm"
                @click="toggleSelectAllMessages"
              >
                <CheckSquare class="w-3.5 h-3.5 text-sky-400" />
                <span class="max-sm:sr-only">{{ allMessagesSelected ? t('anydrop.unselectAll') : t('anydrop.selectAll') }}</span>
              </MyButton>

              <div class="h-4 w-px bg-[var(--my-canvas-border)] mx-1 shrink-0" />

              <MyButton
                :disabled="selectedIds.size === 0"
                variant="danger-solid" class="h-[32px] px-3.5 shrink-0"
                @click="batchDeleteSelected"
              >
                <Trash2 class="w-3.5 h-3.5" />
                <span class="max-sm:sr-only">{{ t('anydrop.batchDelete', { count: selectedIds.size }) }}</span>
              </MyButton>
            </div>
          </MyCapsule>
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
          class="min-h-full flex flex-col items-center justify-center text-center space-y-3 py-2"
        >
          <div class="w-14 h-14 shrink-0 rounded-2xl bg-sky-500/15 border border-sky-400/25 flex items-center justify-center">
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

        <MyButton
          v-if="historyEnd"
          variant="soft" size="sm" class="sticky top-0 z-10 mx-auto"
          @click="selectTopic(activeTopicId)"
        >
          {{ t('anydrop.returnLatest') }}
        </MyButton>

        <!-- 聊天气泡列表（时间正序，点击搜索结果精准滚动定位并高亮！） -->
        <div
          v-for="msg in messages"
          :key="msg.id"
          :ref="(el) => setMessageRef(msg.id, el as HTMLElement | null)"
          class="group flex items-start gap-3 transition-all duration-300"
        >
          <!-- 多选复选框 -->
          <MyCheckbox
            v-if="selectMode"
            :model-value="selectedIds.has(msg.id)"
            :aria-label="t('anydrop.selectMessage', { id: msg.id })"
            class="mt-3 shrink-0"
            @update:model-value="setMessageSelected(msg.id, $event)"
          />

          <div class="min-w-0 max-w-xl w-full space-y-1.5">
            <!-- 聊天气泡主体（子画布层次，兼顾明暗双主题对比度） -->
            <MyPanel sub
              class="rounded-2xl overflow-hidden transition-all duration-200"
              :class="[
                highlightedId === msg.id
                  ? 'ring-2 ring-sky-400 shadow-[0_0_24px_rgba(56,189,248,0.28)] scale-[1.01]'
                  : selectMode && selectedIds.has(msg.id)
                    ? 'ring-1 ring-[var(--my-accent-top)]'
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
                    class="my-btn shrink-0" data-variant="ghost" data-size="icon-sm"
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
                    class="my-btn shrink-0" data-variant="ghost" data-size="icon-sm"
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
                <div class="flex items-center gap-2 text-[13.5px] font-semibold text-white group-hover/link:my-accent-text transition-colors">
                  <ExternalLink class="w-4 h-4 text-sky-400 shrink-0" />
                  <span class="truncate">{{ msg.link_title || msg.content }}</span>
                </div>
                <p v-if="msg.link_desc" class="text-xs text-zinc-300 line-clamp-2 leading-relaxed">
                  {{ msg.link_desc }}
                </p>
                <div class="text-[11px] font-mono text-zinc-400 truncate">{{ msg.content }}</div>
              </a>

              <FileReferenceCard
                v-else-if="msg.is_reference"
                :name="msg.file_name"
                :size="msg.file_size"
                :url="`/api/v1/anydrop/messages/${msg.id}/raw?download=1`"
              />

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
                  class="my-btn shrink-0" data-variant="secondary" data-size="icon-sm"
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
            </MyPanel>

            <!-- 气泡下方时间戳 + 设备来源 + 悬浮快捷操作 -->
            <div class="flex items-center justify-between gap-2 px-1 text-[11px] text-zinc-500">
              <div class="flex items-center gap-1.5">
                <span class="w-1.5 h-1.5 rounded-full bg-sky-400/70" />
                <span>{{ formatFullTime(msg.created_at) }}</span>
                <span v-if="msg.device_label">· {{ msg.device_label }}</span>
                <span v-if="msg.pinned" class="text-amber-400 font-medium">· ★ {{ t('anydrop.pinned') }}</span>
              </div>

              <div class="flex items-center gap-0.5 opacity-80 sm:opacity-0 sm:group-hover:opacity-100 transition-opacity">
                <MyButton
                  v-if="msg.content"
                  title="复制文字"
                  variant="ghost" size="icon-xs"
                  @click="copyText(msg.content)"
                >
                  <Copy class="w-3.5 h-3.5" />
                </MyButton>
                <MyButton
                  :title="msg.pinned ? '取消置顶' : '置顶收藏'"
                  variant="ghost" size="icon-xs"
                  :class="msg.pinned ? '!text-amber-400' : ''"
                  @click="togglePin(msg)"
                >
                  <Pin class="w-3.5 h-3.5" />
                </MyButton>
                <MyButton
                  title="删除"
                  variant="ghost" size="icon-xs" class="hover:!bg-rose-500/18 hover:!text-rose-400"
                  @click="deleteSingleMessage(msg)"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </MyButton>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 底部悬浮液态玻璃输入栏 -->
      <div class="absolute bottom-3 inset-x-3 sm:bottom-4 sm:inset-x-4 z-20 pointer-events-none space-y-2">
        <MyGlass
          v-if="uploading"
          popover
          class="pointer-events-auto rounded-2xl px-3.5 py-2 space-y-1"
        >
          <div class="flex justify-between text-xs my-accent-text">
            <span>{{ t('anydrop.uploadProgress', { topic: activeTopic?.name ?? '', percent: uploadPercent }) }}</span>
          </div>
          <MyProgress
            :value="uploadPercent"
            :aria-label="t('common.upload')"
            height="0.375rem"
            fill="linear-gradient(90deg, var(--color-sky-400), var(--color-blue-500))"
          />
        </MyGlass>

        <MyCapsule
          glass
          class="my-glass-popover my-input-group !rounded-[24px] pointer-events-auto px-2 py-1.5 items-end gap-1.5"
        >
          <div class="flex items-center gap-0.5 pb-0.5 shrink-0">
            <MyButton
              :title="t('anydrop.media')"
              variant="ghost" size="icon-sm" class="hover:!text-sky-400"
              @click="mediaInputRef?.click()"
            >
              <ImageIcon class="w-4 h-4" />
            </MyButton>
            <input
              ref="mediaInputRef"
              type="file"
              accept="image/*,video/*"
              multiple
              class="hidden"
              @change="handleFileSelect"
            />

            <MyButton
              :title="t('anydrop.file')"
              variant="ghost" size="icon-sm" class="hover:!text-sky-400"
              @click="fileInputRef?.click()"
            >
              <Paperclip class="w-4 h-4" />
            </MyButton>
            <input
              ref="fileInputRef"
              type="file"
              multiple
              class="hidden"
              @change="handleFileSelect"
            />

            <MyButton
              :title="t('files.referenceServer')"
              :aria-label="t('files.referenceServer')"
              :disabled="sending || openingRecord || activeTopic?.id !== activeTopicId"
              variant="ghost" size="icon-sm" class="hover:!text-sky-400"
              @click="referenceTopic = activeTopicId"
            >
              <Link2 class="w-4 h-4" />
            </MyButton>
          </div>

          <MyTextarea
            v-model="draftText"
            :rows="1"
            :aria-label="t('anydrop.message')"
            :placeholder="t('anydrop.composerShort')"
            :title="t('anydrop.composerPlaceholder')"
            :aria-description="t('anydrop.composerPlaceholder')"
            aria-keyshortcuts="Control+Enter Meta+Enter"
            class="text-[13.5px] py-1.5 px-1 max-h-32 leading-relaxed"
            @keydown.enter="onComposerEnter"
            @paste="handlePaste"
          />

          <MyButton
            :disabled="sending || !draftText.trim()"
            :title="t('anydrop.send')"
            variant="primary" class="!p-0 w-8 h-8 shrink-0"
            @click="sendText"
          >
            <ArrowUp class="w-4 h-4 stroke-[2.5]" />
          </MyButton>
        </MyCapsule>
      </div>
      </section>
    </AppWorkspace>

    <ServerFilePicker
      v-if="referenceTopic"
      :excluded="[]"
      :limit="serverFileLimit"
      :hint="t('anydrop.referenceHint')"
      :confirm-label="t('files.sendReferences')"
      @select="sendReferences"
      @close="referenceTopic = undefined"
    />

    <!-- 新建 / 编辑主题弹窗 -->
    <MyModal
      v-model:open="topicModalOpen"
      :title="editingTopic ? t('anydrop.editTopicTitle') : t('anydrop.createTopicTitle')"
      :close-label="t('common.close')"
      width="28rem"
      :z-index="50"
      :close-disabled="savingTopic"
    >
      <MyForm native-validation :id="topicFormId" class="gap-4" @submit="saveTopic">
        <div>
          <label class="block text-xs text-zinc-400 mb-1">{{ t('anydrop.topicName') }}</label>
          <MyInput
            v-model="topicForm.name"
            required
            :placeholder="t('anydrop.topicNamePlaceholder')"
          />
        </div>
        <div>
          <label class="block text-xs text-zinc-400 mb-1">{{ t('anydrop.topicDesc') }}</label>
          <MyInput
            v-model="topicForm.description"
            :placeholder="t('anydrop.topicDescPlaceholder')"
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
                  ? 'my-accent-active'
                  : 'my-subpanel text-zinc-400 hover:text-white'
              "
              @click="topicForm.icon = opt.value"
            >
              <component :is="opt.comp" class="w-4 h-4" />
              <span>{{ opt.label }}</span>
            </button>
          </div>
        </div>
      </MyForm>

      <template #footer>
        <MyButton :disabled="savingTopic"
          variant="ghost"
          @click="topicModalOpen = false"
        >
          {{ t('common.cancel') }}
        </MyButton>
        <MyButton
          type="submit" :form="topicFormId"
          :disabled="savingTopic"
          variant="primary" class="px-5"
        >
          {{ savingTopic ? t('common.saving') : t('anydrop.saveTopic') }}
        </MyButton>
      </template>
    </MyModal>

    <!-- 删除主题二次确认弹窗 -->
    <MyModal
      v-if="activeTopic"
      v-model:open="deleteTopicModal.open"
      :close-disabled="deleteTopicModal.busy"
      :title="t('anydrop.deleteConfirmTitle', { topic: localizeTopicName(activeTopic.name) })"
      :close-label="t('common.close')"
      width="28rem"
      :z-index="50"
    >
      <div class="flex items-start gap-3">
        <div class="w-10 h-10 rounded-xl bg-rose-500/20 border border-rose-400/35 flex items-center justify-center shrink-0">
          <AlertTriangle class="w-5 h-5 text-rose-300" />
        </div>
        <div class="space-y-1">
          <p class="text-xs text-zinc-300 leading-relaxed">
            {{ t('anydrop.deleteConfirmBody', { count: messages.length }) }}
          </p>
        </div>
      </div>

      <template #footer>
        <MyButton
          :disabled="deleteTopicModal.busy"
          variant="ghost"
          @click="deleteTopicModal.open = false"
        >
          {{ t('common.cancel') }}
        </MyButton>
        <MyButton
          :disabled="deleteTopicModal.busy"
          variant="danger-solid" class="px-5"
          @click="confirmDeleteTopic"
        >
          {{ deleteTopicModal.busy ? t('common.deleting') : t('anydrop.confirmDeleteTopic') }}
        </MyButton>
      </template>
    </MyModal>

    <!-- 图片全屏灯箱 -->
    <AppImagePreview v-if="lightboxUrl" :src="lightboxUrl" @close="lightboxUrl = ''" />

    <!-- 手机扫码直连 & 快捷指令弹窗 -->
    <MyModal
      v-model:open="qrModalOpen"
      :title="t('anydrop.qrModalTitle')"
      :close-label="t('common.close')"
      width="32rem"
      :z-index="50"
    >
      <div class="space-y-4">
        <p class="text-xs text-zinc-300">
          {{ t('anydrop.qrDesc', { topic: localizeTopicName(activeTopic?.name) }) }}
        </p>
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
              <MyInput v-model="qrTargetUrl" type="text" size="sm" class="font-mono flex-1" />
              <MyButton variant="secondary" size="sm" class="shrink-0" @click="copyQuickText(qrTargetUrl)">
                <Copy class="w-3.5 h-3.5" />
              </MyButton>
            </div>
            <div v-if="lanIPs.length > 0" class="flex flex-wrap gap-1.5">
              <MyChip
                v-for="ip in lanIPs"
                :key="ip"
                class="!text-[11px] !py-0.5 !px-2.5 font-mono"
                @click="selectLanIP(ip)"
              >
                {{ ip }}
              </MyChip>
            </div>
          </div>
        </div>
        <MyPanel sub class="rounded-xl p-3.5 space-y-2">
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
          <div class="keep-light-text relative rounded-lg app-code-surface border border-white/10 p-2.5">
            <pre class="text-[11px] font-mono text-sky-300 whitespace-pre-wrap break-all pr-8">{{ shortcutCurlSnippet }}</pre>
            <MyButton
              variant="ghost" size="icon-sm" class="absolute top-1.5 right-1.5"
              @click="copyQuickText(shortcutCurlSnippet)"
            >
              <Copy class="w-3.5 h-3.5" />
            </MyButton>
          </div>
        </MyPanel>
      </div>
    </MyModal>

    <SidebarHoverPill :state="sidebarHover" />
  </div>
</template>

<script setup lang="ts">
import { onAppLaunch } from '@/composables/useAppLaunch'
import { confirmAction } from '@/composables/useAppDialog'
import { useAppHeader,
  MyBadge, MyButton, MyForm, MyDatePicker, MyCapsule, MyCheckbox, MyChip, MyChipGroup, MyGlass,
  MyInput, MyMenu, MyModal, MyPanel, MyProgress, MyTextarea, type MyMenuItem,
} from '@mingyue-ui/vue'
import { useId, computed, nextTick, onMounted, onUnmounted, reactive, ref, watch, type Component } from 'vue'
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
  Link2,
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
  type FileEntry,
} from '@/api/client'
import { useRouter } from 'vue-router'
import { useAppRecord } from '@/composables/useAppNavigation'
import AppImagePreview from '@/components/AppImagePreview.vue'
import AppWorkspace from '@/components/AppWorkspace.vue'
import AppHeaderSearch from '@/components/AppHeaderSearch.vue'
import AppSidebarNav from '@/components/AppSidebarNav.vue'
import FileReferenceCard from '@/components/FileReferenceCard.vue'
import ServerFilePicker from '@/components/ServerFilePicker.vue'
import SidebarHoverPill from '@/components/SidebarHoverPill.vue'
import { useCollapsibleSidebar } from '@/composables/useCollapsibleSidebar'
import { localizeTopicName, useI18n } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import { formatBytes } from '@/utils/format'
import { copyToClipboard } from '@/utils/clipboard'
import { generateQRCodeSvgPath } from '@/utils/qrcode'
import { serverFileLimit } from '@/utils/serverFiles'

const { t } = useI18n()
const topicFormId = useId()
const { readRecord, syncModalRecord, isActive } = useAppRecord('/apps/anydrop', openRequestedTopic)
const router = useRouter()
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
const loadedTopic = ref(0)
const openingRecord = ref(false)
let recordRequest = 0
let listRequest = 0
let topicsRequest = 0
let searchRequest = 0
const uploading = ref(false)
const uploadPercent = ref(0)
const dragActive = ref(false)
const mediaInputRef = ref<HTMLInputElement | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)
const referenceTopic = ref<number>()
const lightboxUrl = ref('')

// 多选模式
const selectMode = ref(false)
const selectedIds = ref<Set<number>>(new Set())

// 检索与筛选视图状态
const searchMode = ref(false)
const searchInputRef = ref<InstanceType<typeof AppHeaderSearch> | null>(null)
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

function topicEntry(topic: AnydropTopic) {
  const active = topic.id === activeTopicId.value
  return {
    id: String(topic.id), topicId: topic.id, label: localizeTopicName(topic.name),
    subtitle: topic.last_preview || t('anydrop.noMessages'), icon: topicIconComponent(topic.icon),
    iconClass: active ? 'my-accent-text' : 'text-zinc-400',
    iconWrapClass: active ? 'bg-sky-500/15' : 'bg-zinc-500/10',
    detail: !topic.archived,
    time: !topic.archived && topic.last_message_at ? formatShortTime(topic.last_message_at) : '',
    badge: topic.archived ? topic.message_count : undefined,
  }
}
const topicNav = computed(() => activeTopics.value.map(topicEntry))
const archiveNav = computed(() => archivedTopics.value.map(topicEntry))
const activeTopic = computed(() => topics.value.find((t) => t.id === activeTopicId.value) ?? topics.value[0] ?? null)
const topicMenuItems = computed<MyMenuItem[]>(() => {
  const topic = activeTopic.value
  if (!topic) return []
  const items: MyMenuItem[] = [{ id: 'edit', label: t('anydrop.renameTopic') }]
  if (!topic.is_default) {
    items.push({ id: 'archive', label: topic.archived ? t('anydrop.unarchiveTopic') : t('anydrop.archiveTopic') })
  }
  return [
    ...items,
    { id: 'divider', divider: true },
    {
      id: 'delete',
      label: topic.is_default ? t('anydrop.deleteTopicLocked') : t('anydrop.deleteTopic'),
      tone: 'danger',
      disabled: topic.is_default,
    },
  ]
})

function selectTopicAction(item: MyMenuItem) {
  if (item.id === 'edit') openEditTopicModal()
  if (item.id === 'archive') void toggleArchiveTopic()
  if (item.id === 'delete') openDeleteTopicConfirm()
}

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

async function jumpToMessage(msgId: number, fromSearch = true) {
  const search = searchRequest
  const topic = activeTopicId.value
  if (!messageRefs.has(msgId) || !messages.value.some((m) => m.id === msgId && m.topic_id === topic)) {
    const request = ++listRequest
    loadingMessages.value = false
    const { data, error } = await apiClient.GET('/api/v1/anydrop/messages', {
      params: { query: { topic_id: topic, through_id: msgId, limit: 500 } },
    })
    if (request !== listRequest || search !== searchRequest || searchMode.value !== fromSearch || topic !== activeTopicId.value) return
    if (error || !data?.messages?.some((msg) => msg.id === msgId && msg.topic_id === topic)) {
      toast.info(t('anydrop.messageMissing'))
      if (!fromSearch) syncModalRecord({ topic: String(topic) })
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
  syncModalRecord({ topic: String(topic), message: String(msgId) })
  targetEl.scrollIntoView({ behavior: 'smooth', block: 'center' })
  highlightedId.value = msgId
  if (highlightTimer) clearTimeout(highlightTimer)
  highlightTimer = setTimeout(() => {
    highlightedId.value = null
  }, 2400)
}

async function loadTopics(selectFallback = true) {
  const request = ++topicsRequest
  const { data, error } = await apiClient.GET('/api/v1/anydrop/topics')
  if (request !== topicsRequest) return
  if (error || !data) {
    toast.error(extractApiError(error, '加载主题列表失败'))
    return
  }
  storageDir.value = data.storage_dir
  topics.value = data.topics ?? []
  if (selectFallback && topics.value.length > 0 && !topics.value.some((t) => t.id === activeTopicId.value)) {
    await selectTopic(topics.value[0]!.id)
  }
  return true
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
    loadedTopic.value = topic
    historyEnd.value = throughId
    if (autoScrollBottom) {
      await scrollToBottom(request)
    }
    return true
  } finally {
    if (request === listRequest) loadingMessages.value = false
  }
}

async function openRequestedTopic() {
  const request = ++recordRequest
  const query = readRecord()
  // Cancel a previous message window while looking up the new link's topic.
  ++listRequest
  loadingMessages.value = false
  highlightedId.value = null
  openingRecord.value = true
  try {
    if (!(await loadTopics(false)) || request !== recordRequest) return
    const topic = query?.topic ? topics.value.find((tp) => tp.id === Number(query.topic)) : undefined
    if (!query || (query.topic && !topic)) {
      toast.info(t('anydrop.topicMissing'))
      if (loadedTopic.value === activeTopicId.value && activeTopic.value?.id === activeTopicId.value) {
        syncModalRecord({ topic: String(activeTopicId.value) })
        return
      }
    }
    const next = topic ?? activeTopic.value
    if (!next) return
    if (next.archived) showArchived.value = true
    await showTopic(next.id, request, topic && query?.message ? Number(query.message) : undefined)
  } finally {
    if (request === recordRequest) openingRecord.value = false
  }
}

function selectTopic(id: number) {
  openingRecord.value = false
  return showTopic(id, ++recordRequest)
}

async function showTopic(id: number, request: number, messageId?: number) {
  if (!messageId) syncModalRecord({ topic: String(id) })
  if (activeTopicId.value !== id) {
    referenceTopic.value = undefined
    messages.value = []
    loadedTopic.value = 0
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
  const loaded = await loadTopicMessages(!messageId)
  if (loaded && messageId && request === recordRequest) await jumpToMessage(messageId, false)
}

function toggleSelectMode() {
  selectMode.value = !selectMode.value
  if (!selectMode.value) selectedIds.value = new Set()
}

function setMessageSelected(id: number, selected: boolean) {
  const next = new Set(selectedIds.value)
  if (selected) next.add(id)
  else next.delete(id)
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
  if (!(await confirmAction(t('anydrop.deleteSelected', { count: ids.length })))) return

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

function onComposerEnter(event: KeyboardEvent) {
  if (event.isComposing || !(event.ctrlKey || event.metaKey)) return
  event.preventDefault()
  void sendText()
}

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

async function sendReferences(files: FileEntry[]) {
  const topic = referenceTopic.value
  referenceTopic.value = undefined
  if (!topic || topic !== activeTopicId.value || openingRecord.value || pendingTopics.has(topic) || !files.length) return
  pendingTopics.add(topic)
  let sent = false
  try {
    const { error, response } = await apiClient.POST('/api/v1/anydrop/references', {
      body: {
        topic_id: topic,
        paths: files.map(file => file.path),
      },
    })
    if (error) {
      toast.error(t(response?.status === 404 ? 'anydrop.topicMissing' : 'anydrop.referenceFailed'))
      return
    }
    sent = true
    if (openingRecord.value) return
    await Promise.all([loadTopics(), topic === activeTopicId.value && loadTopicMessages(true)])
  } catch {
    toast.error(t(sent ? 'window.loadFailed' : 'anydrop.referenceFailed'))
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
  if (!(await confirmAction(msg.is_reference ? t('anydrop.removeReference') : '确认删除这条消息及关联附件吗？'))) return
  const { error } = await apiClient.DELETE('/api/v1/anydrop/messages/{id}', {
    params: { path: { id: msg.id }, query: { delete_file: !msg.is_reference } },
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

// Replay updates that arrived during a notification jump without scrolling away from it.
let lastTick = telemetry.anydropTick
watch(
  [() => telemetry.anydropTick, openingRecord],
  async ([tick, opening]) => {
    if (opening || tick === lastTick) return
    lastTick = tick
    await Promise.all([loadTopics(), loadTopicMessages(!historyEnd.value && !highlightedId.value, historyEnd.value)])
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

onAppLaunch(openRequestedTopic)

// A background tab, search results or a historical window cannot display incoming messages.
const visible = ref(!document.hidden)
function onVisibilityChange() {
  visible.value = !document.hidden
}
onMounted(() => document.addEventListener('visibilitychange', onVisibilityChange))
watch(
  () => isActive.value && visible.value && !openingRecord.value && !historyEnd.value && !searchMode.value &&
    loadedTopic.value === activeTopicId.value ? activeTopicId.value : 0,
  (id) => telemetry.setActiveAnydropTopic(id),
  { flush: 'post' },
)

onUnmounted(() => {
  ++recordRequest
  ++listRequest
  ++topicsRequest
  ++searchRequest
  if (highlightTimer) clearTimeout(highlightTimer)
  document.removeEventListener('visibilitychange', onVisibilityChange)
  telemetry.setActiveAnydropTopic(0)
})
</script>
