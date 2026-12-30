<template>
  <div
    class="relative flex flex-col gap-3.5 md:flex-1 md:min-h-0"
    @dragover.prevent="dragActive = true"
    @dragleave.self="dragActive = false"
    @drop.prevent="handleDropFiles"
  >
    <!-- 顶部标题栏居中搜索框 -->
    <AppHeaderSearch
      v-model="searchQuery"
      :placeholder="t('files.filterPlaceholder')"
    />

    <!-- 拖拽上传高亮遮罩 -->
    <div
      v-if="dragActive"
      class="fixed inset-0 z-50 bg-sky-950/60 flex items-center justify-center pointer-events-none"
    >
      <MyPanel class="rounded-3xl px-10 py-8 border-2 border-dashed border-sky-400 text-center space-y-2">
        <Upload class="w-10 h-10 text-sky-300 mx-auto" />
        <p class="text-lg font-semibold text-white">{{ t('files.dropTitle') }}</p>
        <p class="text-xs text-zinc-300 font-mono">{{ currentPath }}</p>
      </MyPanel>
    </div>

    <!-- 顶部悬浮液态水晶胶囊导航与工具栏（多选时原地等高替换为批量操作条，避免列表抖动） -->
    <div class="space-y-2.5 shrink-0">
      <input
        ref="fileInputRef"
        type="file"
        multiple
        class="hidden"
        @change="handleInputFiles"
      />

      <div
        v-if="selectedCount === 0"
        class="flex flex-wrap items-center justify-between gap-2.5"
      >
        <!-- 左侧：返回 / 上级 / 面包屑路径 / 收藏 统一胶囊 -->
        <MyCapsule class="h-[40px] px-1.5 flex items-center gap-1 flex-1 min-w-[220px]">
          <MyButton class="lg:hidden shrink-0" size="icon-sm" variant="ghost"
            :aria-label="t('files.quickRoots')" :aria-expanded="mobileSidebarOpen"
            aria-haspopup="dialog" @click="mobileSidebarOpen = true">
            <PanelLeftOpen class="size-4" />
          </MyButton>
          <MyButton
            v-if="returnContext"
            variant="soft" size="xs" class="shrink-0"
            @click="handleReturnToSource"
          >
            <ArrowLeft class="w-3.5 h-3.5" />
            <span>{{ returnContext.label }}</span>
          </MyButton>

          <MyButton
            :disabled="!parentPath"
            :title="t('files.parentDir')"
            variant="ghost" size="icon-sm" class="shrink-0"
            @click="parentPath && loadDir(parentPath)"
          >
            <ArrowUp class="w-4 h-4" />
          </MyButton>

          <div class="h-4 w-px bg-[var(--my-canvas-border)] shrink-0" />

          <!-- 可点击面包屑路径栏 -->
          <div
            class="flex items-center gap-1 overflow-x-auto no-scrollbar px-2 text-xs font-mono text-zinc-200 flex-1 min-w-0"
          >
            <button
              v-for="(crumb, idx) in breadcrumbs"
              :key="crumb.path"
              type="button"
              class="inline-flex items-center gap-1 hover:text-sky-400 shrink-0 transition-colors cursor-pointer"
              @click="loadDir(crumb.path)"
            >
              <span v-if="idx > 0" class="text-zinc-500">/</span>
              <span :class="idx === breadcrumbs.length - 1 ? 'my-accent-text font-semibold' : ''">
                {{ crumb.label }}
              </span>
            </button>
          </div>

          <div class="h-4 w-px bg-[var(--my-canvas-border)] shrink-0" />

          <MyButton
            :title="t('files.bookmark')"
            :aria-label="t('files.bookmark')"
            variant="ghost" size="icon-sm" class="shrink-0 hover:!text-amber-400"
            @click="bookmarkCurrentDir"
          >
            <Star class="w-3.5 h-3.5 text-amber-400" />
          </MyButton>
          <AddWidgetButton kind="files" :target="currentPath" :disabled="!currentPath || loading" />
        </MyCapsule>

        <!-- 右侧：视图切换胶囊 + 操作胶囊 + 主上传胶囊 -->
        <div class="flex flex-wrap items-center gap-2 max-w-full">
          <MySegmented
            icon-only
            class="h-[40px] p-1 shrink-0"
            :aria-label="t('files.view')"
            :model-value="viewMode"
            :options="[
              { value: 'list', label: t('files.listView') },
              { value: 'grid', label: t('files.gridView') },
            ]"
            @update:model-value="setViewMode"
          >
            <template #item-icon="{ option }">
              <List v-if="option.value === 'list'" class="w-3.5 h-3.5" />
              <LayoutGrid v-else class="w-3.5 h-3.5" />
            </template>
          </MySegmented>

          <MyCapsule class="h-[40px] px-1.5 gap-0.5 shrink-0">
            <MyButton
              variant="ghost" size="sm"
              :disabled="loading || !currentPath" :title="t('files.newFolder')"
              @click="promptMkdir"
            >
              <FolderPlus class="w-3.5 h-3.5 text-sky-400" />
              <span class="max-[360px]:sr-only">{{ t('files.newFolder') }}</span>
            </MyButton>

            <div class="h-4 w-px bg-[var(--my-canvas-border)] shrink-0" />

            <MyButton
              variant="ghost" size="sm" aria-label="WebDAV"
              @click="webdavModalOpen = true"
            >
              <Cloud class="w-3.5 h-3.5" :class="webdav.enabled ? 'text-emerald-400' : ''" />
              <span class="hidden sm:inline">WebDAV</span>
              <span
                v-if="webdav.enabled"
                class="w-1.5 h-1.5 rounded-full bg-emerald-400 shadow-[0_0_6px_rgba(52,211,153,0.7)]"
              />
            </MyButton>
          </MyCapsule>

          <MyButton
            variant="primary" class="h-10 w-10 sm:w-auto px-0 sm:px-4 shrink-0"
            :aria-label="t('files.streamUpload')"
            @click="fileInputRef?.click()"
          >
            <Upload class="w-3.5 h-3.5" />
            <span class="hidden sm:inline">{{ t('files.streamUpload') }}</span>
          </MyButton>
        </div>
      </div>

      <!-- 工具栏按实际宽度收纳次要操作，委托和下载入口始终可见。 -->
      <MyToolbar
        v-else class="my-panel rounded-2xl p-1"
        :label="t('files.batchActions')" :more-label="t('files.batchActions')"
        :actions="batchActions" @select="runBatchAction"
      >
        <div class="flex items-center gap-2 min-w-0">
          <MyButton
            variant="ghost" size="icon-sm" class="shrink-0"
            :title="t('files.clearSelect')"
            :aria-label="t('files.clearSelect')"
            @click="clearSelection"
          >
            <X class="w-4 h-4" />
          </MyButton>
          <div class="h-4 w-px bg-[var(--my-canvas-border)] shrink-0" />
          <MyBadge tone="accent" class="px-2.5 py-0.5 text-xs font-semibold shrink-0">
            {{ t('files.selectedCount', { count: selectedCount }) }}
          </MyBadge>
          <span v-if="selectedFileBytes > 0" class="hidden sm:inline text-xs font-mono text-zinc-300 shrink-0">
            {{ formatBytes(selectedFileBytes) }}
          </span>
          <span class="hidden 2xl:inline text-[11px] text-zinc-500 truncate">
            {{ t('files.shiftHint') }}
          </span>
        </div>

        <template #icon="{ item }">
          <component :is="batchIcons.get(item.id)" class="size-3.5" aria-hidden="true" />
        </template>
        <template #end>
          <MyButton
            variant="secondary" size="sm" aria-haspopup="dialog"
            :aria-label="t('agents.delegate')"
            :title="t(canDelegateSelection ? 'agents.delegate' : 'files.agentRegularOnly')"
            :disabled="batchBusy || loading || !currentPath || !canDelegateSelection"
            @click="delegateSelection"
          >
            <Bot class="size-4 my-accent-text" />
            <span class="hidden min-[375px]:inline sm:hidden">Agent</span>
            <span class="hidden sm:inline">{{ t('agents.delegate') }}</span>
          </MyButton>
          <MyButton
            :disabled="batchBusy"
            :aria-label="t('files.batchZip')"
            variant="primary" class="h-[32px] px-3.5 shrink-0"
            @click="triggerBatchZipDownload"
          >
            <FileArchive class="w-3.5 h-3.5" />
            <span class="hidden sm:inline">{{ t('files.batchZip') }}</span>
          </MyButton>
        </template>
      </MyToolbar>

      <!-- 上传实时进度条 -->
      <MyPanel v-if="uploading" class="rounded-2xl px-4 py-2.5 space-y-1.5">
        <div class="flex items-center justify-between text-xs text-sky-300">
          <span>{{ t('files.uploadingProgress', { percent: uploadPercent }) }}</span>
          <span>{{ t('files.uploadingNote') }}</span>
        </div>
        <MyProgress
          :value="uploadPercent"
          :aria-label="t('common.upload')"
          height="0.375rem"
          fill="linear-gradient(90deg, var(--color-sky-400), var(--color-cyan-300))"
        />
      </MyPanel>
    </div>

    <!-- 一体化两栏工作台：左侧快捷入口/收藏夹轨道 + 右侧文件画布 -->
    <AppWorkspace
      v-model:mobile-open="mobileSidebarOpen"
      class="file-workspace min-h-[420px] md:min-h-0"
      desktop-width="14rem" drawer-below="lg"
      :drawer-title="t('files.quickRoots')" :compact="sidebarCollapsed"
      @breakpoint="hideSidebarHover"
    >
      <template #sidebar>
        <div
          class="lg:p-3 space-y-3 lg:space-y-4 lg:overflow-y-auto lg:min-h-0"
          :class="{ 'lg:px-2': sidebarCollapsed }"
          @scroll="hideSidebarHover"
        >
          <div class="space-y-1.5 lg:space-y-1">
            <!-- 标题与桌面端折叠/展开按钮 -->
            <div
              class="hidden lg:flex items-center px-2"
              :class="sidebarCollapsed ? 'lg:justify-center lg:px-0 lg:pb-1' : 'justify-between'"
            >
              <div
                class="text-[11px] font-medium uppercase tracking-wider text-zinc-500 truncate"
                :class="sidebarCollapsed ? 'lg:hidden' : ''"
              >
                {{ t('files.quickRoots') }}
              </div>
              <MyButton
                variant="ghost" size="icon-xs" class="hidden lg:inline-flex shrink-0"
                :title="sidebarCollapsed ? t('common.expandSidebar') : t('common.collapseSidebar')"
                :aria-label="sidebarCollapsed ? t('common.expandSidebar') : t('common.collapseSidebar')"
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
                <PanelLeftOpen v-if="sidebarCollapsed" class="w-3.5 h-3.5" />
                <PanelLeftClose v-else class="w-3.5 h-3.5" />
              </MyButton>
            </div>
            <AppSidebarNav
              :label="t('files.quickRoots')"
              :items="rootNav"
              :selected="currentPath"
              :compact="sidebarCollapsed && !mobileSidebarOpen"
              @select="mobileSidebarOpen = false; loadDir($event.id)"
            />
          </div>

          <div v-if="bookmarks.length > 0" class="space-y-1.5 lg:space-y-1 pt-2 border-t border-[var(--my-canvas-border)]">
            <div
              class="px-2 text-[11px] font-medium uppercase tracking-wider text-zinc-500"
              :class="sidebarCollapsed ? 'lg:hidden' : ''"
            >
              {{ t('files.bookmarks', { count: bookmarks.length }) }}
            </div>
            <AppSidebarNav
              :label="t('files.bookmarks', { count: bookmarks.length })"
              :items="bookmarkNav"
              :selected="currentPath"
              :compact="sidebarCollapsed && !mobileSidebarOpen"
              @select="mobileSidebarOpen = false; loadDir($event.id)"
            >
              <template #actions="{ item }">
                <MyButton
                  :title="t('common.delete') + ' ' + item.label"
                  variant="ghost" size="icon-xs" class="hover:!text-rose-400"
                  @click="removeBookmark(item.bookmarkId)"
                >
                  <X class="w-3.5 h-3.5" />
                </MyButton>
              </template>
            </AppSidebarNav>
          </div>
          <div
            v-else
            class="hidden space-y-1 pt-2 border-t border-[var(--my-canvas-border)]"
            :class="sidebarCollapsed ? '' : 'lg:block'"
          >
            <div class="px-2 text-[11px] font-medium uppercase tracking-wider text-zinc-500">
              {{ t('files.bookmarks', { count: 0 }) }}
            </div>
            <div class="px-2 py-2 text-[11px] text-zinc-500">
              {{ t('files.bookmarksEmpty') }}
            </div>
          </div>
        </div>
      </template>

      <!-- 右侧文件列表 -->
      <section class="flex-1 min-w-0 min-h-0 flex flex-col overflow-hidden">
        <div ref="fileScroll" class="file-scroll flex-1 min-h-0 overflow-auto">
          <div v-if="errorMsg" class="p-6 text-sm text-rose-300">{{ errorMsg }}</div>
          <div v-else-if="loading && entries.length === 0" class="p-8 text-center text-sm text-zinc-400">
            {{ t('files.readingDir') }}
          </div>
          <MyEmptyState v-else-if="filteredEntries.length === 0" :title="t('files.emptyDir')">
            <template #icon><FolderOpen class="w-6 h-6" /></template>
          </MyEmptyState>

          <!-- 网格视图（macOS Finder 无边框呼吸感 + iOS Squircle 图标 + 胶囊悬停操作） -->
          <div
            v-else-if="viewMode === 'grid'"
            class="p-4 sm:p-5 grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 2xl:grid-cols-7 gap-2.5 sm:gap-3"
          >
            <div
              v-for="(item, idx) in pageEntries"
              :key="item.path"
              class="file-tile group relative rounded-2xl border px-2.5 pt-3.5 pb-2.5 flex flex-col items-center text-center gap-2 cursor-pointer transition-all duration-150"
              :class="
                selectedPaths.has(item.path)
                  ? 'bg-sky-500/14 border-sky-400/40 shadow-[inset_0_1px_0_rgba(255,255,255,0.12)]'
                  : 'bg-transparent border-transparent hover:bg-[var(--my-canvas-row-hover)] hover:border-[var(--my-canvas-border)]'
              "
              :title="item.name"
              @click="openEntry(item)"
            >
              <input
                type="checkbox"
                :checked="selectedPaths.has(item.path)"
                :aria-label="t('files.selectFile', { name: item.name })"
                class="my-checkbox absolute top-2 left-2 z-10 transition-opacity duration-150"
                :class="
                  selectedPaths.has(item.path) || selectedCount > 0
                    ? 'opacity-100'
                    : 'opacity-0 group-hover:opacity-100 focus:opacity-100'
                "
                @click.stop="toggleRowSelection(item, pageOffset + idx, $event)"
              />

              <MyCapsule
                class="file-tools order-last z-10 max-w-full flex-wrap justify-center px-0.5 gap-0.5 opacity-90 sm:opacity-0 sm:group-hover:opacity-100 focus-within:opacity-100 transition-opacity duration-150"
                @click.stop
              >
                <MyButton
                  v-if="!selectedCount && isAgentSourceFile(item)"
                  variant="ghost" size="icon-xs" aria-haspopup="dialog"
                  :title="t('agents.delegate')" :aria-label="t('agents.delegate')"
                  :disabled="batchBusy || loading || !currentPath"
                  @click="openFileTask([item], currentPath)"
                >
                  <Bot class="size-3.5 my-accent-text" />
                </MyButton>
                <MyButton
                  v-if="!item.is_dir && isExtractableArchive(item.name)"
                  :disabled="loading || !currentPath" :title="t('files.extract')"
                  variant="ghost" size="icon-xs" class="hover:!text-amber-300"
                  @click="extractArchiveFile(item)"
                >
                  <ArchiveRestore class="w-3 h-3" />
                </MyButton>
                <a
                  v-if="!item.is_dir"
                  :href="rawUrl(item.path, true)"
                  :title="t('files.downloadOriginal')"
                  class="my-btn hover:!text-sky-300" data-variant="ghost" data-size="icon-xs"
                >
                  <Download class="w-3 h-3" />
                </a>
                <MyButton
                  :title="t('files.renameMove')"
                  variant="ghost" size="icon-xs"
                  @click="promptRename(item)"
                >
                  <Pencil class="w-3 h-3" />
                </MyButton>
                <MyButton
                  :title="t('common.delete')"
                  variant="ghost" size="icon-xs" class="hover:!bg-rose-500/18 hover:!text-rose-400"
                  @click="removeEntry(item)"
                >
                  <Trash2 class="w-3 h-3" />
                </MyButton>
              </MyCapsule>

              <!-- 统一高度视觉舞台：图片为相框缩略图，文件夹与其他文件为 Squircle 图标 -->
              <div class="w-full h-[78px] sm:h-[84px] flex items-center justify-center">
                <div
                  v-if="!item.is_dir && item.category === 'image'"
                  class="relative w-[96px] sm:w-[104px] h-[74px] sm:h-[80px] rounded-xl overflow-hidden bg-[var(--my-canvas-sub)] border border-[var(--my-canvas-border)] shadow-md transition-transform duration-200 group-hover:scale-[1.04]"
                >
                  <img
                    :src="thumbUrl(item.path)"
                    :alt="item.name"
                    loading="lazy"
                    class="w-full h-full object-cover"
                  />
                  <span
                    v-if="item.is_symlink"
                    class="absolute bottom-1 left-1 px-1 py-0.5 rounded bg-black/65 text-[9px] font-medium text-zinc-100 leading-none"
                  >
                    {{ t('files.symlink') }}
                  </span>
                </div>

                <div
                  v-else
                  class="relative w-[62px] h-[62px] sm:w-[66px] sm:h-[66px] rounded-[22.5%] border flex items-center justify-center transition-transform duration-150 group-hover:scale-105"
                  :class="gridTileStyle(item).tileClass"
                >
                  <component
                    :is="gridTileStyle(item).icon"
                    class="w-7 h-7 sm:w-8 sm:h-8"
                    :class="gridTileStyle(item).iconClass"
                  />
                  <span
                    v-if="!item.is_dir && fileExtBadge(item.name)"
                    class="absolute -bottom-1 -right-1 px-1.5 py-0.5 rounded-md text-[9px] font-mono font-semibold tracking-tight leading-none bg-[var(--my-canvas-sticky-bg)] border border-[var(--my-canvas-border)] text-zinc-300 shadow-sm"
                  >
                    {{ fileExtBadge(item.name) }}
                  </span>
                  <span
                    v-if="item.is_symlink"
                    class="absolute -bottom-1 -left-1 px-1 py-0.5 rounded-md text-[9px] font-medium leading-none bg-[var(--my-canvas-sticky-bg)] border border-[var(--my-canvas-border)] text-zinc-300 shadow-sm"
                  >
                    {{ t('files.symlink') }}
                  </span>
                </div>
              </div>

              <div class="w-full min-w-0 space-y-0.5">
                <button type="button" class="file-open text-xs font-medium text-zinc-100 leading-snug line-clamp-2 break-all mx-auto"
                  @click.stop="openEntry(item)">
                  {{ item.name }}
                </button>
                <div class="text-[10px] text-zinc-500 font-mono truncate">
                  {{ item.is_dir ? t('files.folder') : formatBytes(item.size) }}
                </div>
              </div>
            </div>
          </div>

        <!-- 列表视图 -->
        <MyDataTable
          responsive="list" action-column="actions"
          :label="t('files.listView')"
          v-else
          :columns="fileColumns"
          :rows="pageEntries"
          row-key="path"
          selectable
          :selected-keys="Array.from(selectedPaths)"
          :selection-anchor="selectionAnchor"
          range-selection
          preserve-selection
          :select-all-label="t(paged ? 'files.selectPage' : 'files.selectVisible')"
          :row-select-label="row => t('files.selectFile', { name: row.name })"
          @update:selected-keys="keys => selectedPaths = new Set(keys.map(String))"
          @selection-change="syncRangeSelection"
          @row-click="(_, index) => openEntry(pageEntries[index]!)"
          class="text-xs overflow-visible border-0 rounded-none bg-transparent [&_table]:table-fixed [&_tbody_tr]:cursor-pointer"
        >
          <template #cell-name="{ row: item }">
            <div class="flex items-center gap-2.5 min-w-0">
              <Folder v-if="item.is_dir" class="w-[18px] h-[18px] text-amber-400 fill-amber-400/25 shrink-0" />
              <ImageIcon v-else-if="item.category === 'image'" class="w-[17px] h-[17px] text-pink-400 fill-pink-400/15 shrink-0" />
              <Film v-else-if="item.category === 'video'" class="w-[17px] h-[17px] text-violet-400 fill-violet-400/15 shrink-0" />
              <Music v-else-if="item.category === 'audio'" class="w-[17px] h-[17px] text-emerald-400 fill-emerald-400/15 shrink-0" />
              <FileCode v-else-if="item.category === 'text'" class="w-[17px] h-[17px] text-sky-400 fill-sky-400/15 shrink-0" />
              <FileArchive v-else-if="item.category === 'archive'" class="w-[17px] h-[17px] text-orange-400 fill-orange-400/15 shrink-0" />
              <FileText v-else class="w-[17px] h-[17px] text-zinc-400 fill-zinc-400/10 shrink-0" />

              <button type="button" class="file-open min-w-0 text-left text-[13px] text-zinc-100 truncate font-medium"
                :title="item.name" @click.stop="openEntry(item as FileEntry)">{{ item.name }}</button>
              <span
                v-if="item.is_symlink"
                class="text-[10px] px-1.5 py-0.2 rounded bg-white/8 text-zinc-400"
              >
                {{ t('files.symlink') }}
              </span>
            </div>
          </template>
          <template #cell-size="{ row: item }">
            <span class="text-zinc-400 whitespace-nowrap">{{ item.is_dir ? '—' : formatBytes(item.size) }}</span>
          </template>
          <template #cell-mode_octal="{ row: item }">
            <span class="font-mono text-zinc-400">{{ item.mode_octal }}</span>
          </template>
          <template #cell-mod_time="{ row: item }">
            <span class="text-zinc-400 whitespace-nowrap">{{ formatTime(item.mod_time) }}</span>
          </template>
          <template #cell-actions="{ row: item }">
            <div class="whitespace-nowrap" @click.stop>
              <div class="inline-flex max-w-full flex-wrap justify-end items-center gap-0.5">
                <MyButton
                  v-if="!selectedCount && isAgentSourceFile(item as FileEntry)"
                  variant="ghost" size="icon-xs" aria-haspopup="dialog"
                  :title="t('agents.delegate')" :aria-label="t('agents.delegate')"
                  :disabled="batchBusy || loading || !currentPath"
                  @click="openFileTask([item as FileEntry], currentPath)"
                >
                  <Bot class="size-3.5 my-accent-text" />
                </MyButton>
                <MyButton
                  v-if="!item.is_dir && isExtractableArchive(item.name)"
                  :disabled="loading || !currentPath" :title="t('files.extract')"
                  variant="ghost" size="icon-xs" class="hover:!text-amber-300"
                  @click="extractArchiveFile(item as FileEntry)"
                >
                  <ArchiveRestore class="w-3.5 h-3.5" />
                </MyButton>
                <a
                  v-if="!item.is_dir"
                  :href="rawUrl(item.path, true)"
                  :title="t('files.downloadOriginal')"
                  class="my-btn hover:!text-sky-300" data-variant="ghost" data-size="icon-xs"
                >
                  <Download class="w-3.5 h-3.5" />
                </a>
                <MyButton
                  :title="t('files.renameMove')"
                  variant="ghost" size="icon-xs"
                  @click="promptRename(item as FileEntry)"
                >
                  <Pencil class="w-3.5 h-3.5" />
                </MyButton>
                <MyButton
                  :title="t('common.delete')"
                  variant="ghost" size="icon-xs" class="hover:!bg-rose-500/18 hover:!text-rose-400"
                  @click="removeEntry(item as FileEntry)"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </MyButton>
              </div>
            </div>
          </template>
        </MyDataTable>
        </div>

        <footer
          class="border-t border-[var(--my-canvas-border)] px-4 py-2 text-[11px] text-zinc-400 flex flex-wrap items-center justify-between gap-2 shrink-0"
        >
          <MyPagination
            v-if="paged" :page="filePage" :page-size="pageSize" :total="filteredEntries.length"
            :sibling-count="0" :show-total="false" :aria-label="t('files.pagination')"
            @update:page="changeFilePage"
          />
          <span v-else class="truncate font-mono">{{ currentPath || '/' }}</span>
          <MyButton v-if="paged" variant="ghost" size="sm" :aria-pressed="allMatchesSelected" @click="toggleMatches">
            {{ t(allMatchesSelected ? 'files.deselectMatches' : 'files.selectMatches', { count: filteredEntries.length }) }}
          </MyButton>
          <span v-else class="shrink-0 font-mono">{{ filteredEntries.length }}</span>
        </footer>
      </section>
    </AppWorkspace>

    <!-- 隐藏原生表单用于零内存流式打包下载 .zip -->
    <form
      ref="zipFormRef"
      method="POST"
      action="/api/v1/files/batch/download"
      class="hidden"
    >
      <input type="hidden" name="paths" :value="zipPathsJSON" />
    </form>

    <!-- 批量移动 / 复制目标文件夹选择弹窗 -->
    <MyModal
      v-if="batchModalMode"
      :open="true"
      @update:open="batchModalMode = null"
      :title="batchModalMode === 'move' ? t('files.batchMoveTitle') : t('files.batchCopyTitle')"
      :close-label="t('common.close')"
      width="32rem"
      :z-index="50"
      :close-disabled="batchBusy"
    >
      <template #header>
        <h3 class="text-base font-semibold text-white">
          {{ batchModalMode === 'move' ? t('files.batchMoveTitle') : t('files.batchCopyTitle') }}
          <span class="text-xs font-normal my-accent-text ml-1">({{ selectedCount }})</span>
        </h3>
      </template>

      <MyForm native-validation :id="batchModalModeFormId" class="gap-4" @submit="confirmBatchTransfer">
        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">{{ t('files.targetDir') }}</label>
          <PathInput
            v-model="batchDestDir"
            required
            placeholder="/home/user/..."
          />
        </div>
        <div class="space-y-2">
          <div class="text-[11px] text-zinc-400">{{ t('files.quickTargets') }}</div>
          <div class="flex flex-wrap gap-1.5 max-h-40 overflow-y-auto">
            <MyButton
              v-for="cand in destSuggestions"
              :key="cand.path"
              size="sm"
              :aria-pressed="batchDestDir === cand.path"
              :variant="batchDestDir === cand.path ? 'soft' : 'secondary'"
              @click="batchDestDir = cand.path"
            >
              <Folder class="w-3 h-3 text-amber-400" />
              <span>{{ cand.label }}</span>
            </MyButton>
          </div>
        </div>
      </MyForm>

      <template #footer>
        <MyButton :disabled="batchBusy"
          variant="ghost"
          @click="batchModalMode = null"
        >
          {{ t('common.cancel') }}
        </MyButton>
        <MyButton
          type="submit" :form="batchModalModeFormId"
          :disabled="batchBusy"
          variant="primary" class="px-5"
        >
          {{ batchBusy ? t('common.loading') : batchModalMode === 'move' ? t('files.confirmMove') : t('files.confirmCopy') }}
        </MyButton>
      </template>
    </MyModal>

    <!-- 流式预览 / 在线代码编辑弹窗 -->
    <MyModal
      v-if="previewEntry"
      :open="true"
      @update:open="previewEntry = null"
      :title="previewEntry.name"
      :close-label="t('common.close')"
      width="56rem"
      :z-index="50"
    >
      <template #header>
        <div class="min-w-0 flex-1 flex flex-wrap items-center justify-between gap-2">
          <div class="min-w-0">
            <div class="text-sm font-semibold text-white truncate">{{ previewEntry.name }}</div>
            <div class="text-[11px] font-mono text-zinc-400 truncate">
              {{ previewEntry.path }} · {{ formatBytes(previewEntry.size) }}
            </div>
          </div>
          <div class="flex items-center gap-2 shrink-0">
            <MyButton
              v-if="previewEntry.category === 'text'"
              :disabled="savingText"
              variant="primary" size="sm"
              @click="saveEditorText"
            >
              {{ savingText ? t('common.saving') : t('files.saveChanges') }}
            </MyButton>
            <a
              :href="rawUrl(previewEntry.path, true)"
              class="my-btn" data-variant="secondary" data-size="sm"
            >
              {{ t('common.download') }}
            </a>
          </div>
        </div>
      </template>

      <div class="p-4 bg-black/35 flex items-center justify-center">
        <img
          v-if="previewEntry.category === 'image'"
          :src="rawUrl(previewEntry.path, false)"
          :alt="previewEntry.name"
          class="max-h-[70vh] max-w-full rounded-xl object-contain"
        />
        <video
          v-else-if="previewEntry.category === 'video'"
          :src="rawUrl(previewEntry.path, false)"
          controls
          autoplay
          class="max-h-[70vh] w-full rounded-xl bg-black"
        />
        <audio
          v-else-if="previewEntry.category === 'audio'"
          :src="rawUrl(previewEntry.path, false)"
          controls
          class="w-full max-w-lg"
        />
        <iframe
          v-else-if="previewEntry.category === 'pdf'"
          :src="rawUrl(previewEntry.path, false)"
          class="w-full h-[70vh] rounded-xl bg-white"
        />
        <MyTextarea
          v-else-if="previewEntry.category === 'text'"
          v-model="editorContent"
          spellcheck="false"
          class="keep-light-text w-full h-[65vh] rounded-xl app-code-surface border border-white/10 p-4 font-mono text-xs text-zinc-100 leading-relaxed focus:outline-none focus:border-sky-400 resize-none"
        />
        <div v-else class="py-12 text-center space-y-3">
          <FileText class="w-12 h-12 text-zinc-500 mx-auto" />
          <p class="text-sm text-zinc-300">{{ t('files.noPreview') }}</p>
          <a
            :href="rawUrl(previewEntry.path, true)"
            class="my-btn" data-variant="primary"
          >
            {{ t('files.downloadNow', { size: formatBytes(previewEntry.size) }) }}
          </a>
        </div>
      </div>
    </MyModal>

    <!-- 内置零依赖 WebDAV 配置弹窗 -->
    <MyModal
      v-model:open="webdavModalOpen"
      :title="t('files.webdavTitle')"
      :close-label="t('common.close')"
      width="28rem"
      :z-index="50"
      :close-disabled="savingWebDAV"
    >
      <template #header>
        <h3 class="text-base font-semibold text-white flex items-center gap-2">
          <Cloud class="w-4 h-4 my-accent-text" />
          <span>{{ t('files.webdavTitle') }}</span>
        </h3>
      </template>

      <MyForm native-validation :id="webdavFormId" class="gap-4" @submit="saveWebDAV">
        <p class="text-xs text-zinc-400 leading-relaxed">
          {{ t('files.webdavDesc') }}
        </p>
        <MyCheckbox v-model="webdavForm.enabled" class="gap-2.5 text-sm text-zinc-200">{{ t('files.webdavEnable') }} (<code class="text-sky-300">/dav/</code>)</MyCheckbox>
        <div>
          <label class="block text-xs text-zinc-400 mb-1">{{ t('files.webdavRoot') }}</label>
          <MyInput
            v-model="webdavForm.root_dir"
            required
            class="font-mono"
          />
        </div>
        <MyPanel sub
          v-if="webdavForm.enabled"
          class="rounded-xl p-3 text-xs space-y-1"
        >
          <div class="text-zinc-400">{{ t('files.webdavEndpoint') }}</div>
          <div class="flex items-center justify-between gap-2">
            <code class="text-emerald-300 font-mono truncate">{{ webdavEndpoint }}</code>
            <MyButton
              variant="secondary" size="sm" class="shrink-0"
              @click="copyWebDAVUrl"
            >
              {{ t('common.copy') }}
            </MyButton>
          </div>
        </MyPanel>
      </MyForm>

      <template #footer>
        <MyButton :disabled="savingWebDAV"
          variant="ghost"
          @click="webdavModalOpen = false"
        >
          {{ t('common.close') }}
        </MyButton>
        <MyButton
          type="submit" :form="webdavFormId"
          :disabled="savingWebDAV"
          variant="primary" class="px-5"
        >
          {{ savingWebDAV ? t('common.saving') : t('files.webdavSave') }}
        </MyButton>
      </template>
    </MyModal>

    <!-- 在线压缩弹窗 -->
    <MyModal
      v-model:open="archiveModalOpen"
      :title="t('files.archiveModalTitle')"
      :close-label="t('common.close')"
      width="28rem"
      :z-index="50"
      :close-disabled="archiving"
    >
      <MyForm native-validation :id="archiveFormId" class="gap-4" @submit="confirmCreateArchive">
        <div>
          <label class="block text-xs text-zinc-400 mb-1">{{ t('files.archiveName') }}</label>
          <MyInput
            v-model="archiveForm.name"
            required
            placeholder="backup"
            class="font-mono"
          />
        </div>
        <div>
          <label class="block text-xs text-zinc-400 mb-1">{{ t('files.archiveFormat') }}</label>
          <MySegmented
            v-model="archiveForm.format"
            :options="[
              { value: 'zip', label: '.zip' },
              { value: 'tar.gz', label: '.tar.gz' },
            ]"
          />
        </div>
      </MyForm>

      <template #footer>
        <MyButton :disabled="archiving" variant="secondary" size="sm" @click="archiveModalOpen = false">
          {{ t('common.cancel') }}
        </MyButton>
        <MyButton type="submit" :form="archiveFormId" :disabled="archiving" variant="primary" size="sm">
          {{ archiving ? t('files.archiveCreating') : t('files.archiveConfirm') }}
        </MyButton>
      </template>
    </MyModal>

    <SidebarHoverPill :state="sidebarHover" />
  </div>
</template>

<script setup lang="ts">
import { onAppLaunch } from '@/composables/useAppLaunch'
import { confirmAction, promptText } from '@/composables/useAppDialog'
import { useAppHeader, MyBadge, MyButton, MyForm, MyCapsule, MyCheckbox, MyDataTable, MyPagination, MyEmptyState, MyInput, MyToolbar, MyModal, MyPanel, MyProgress, MySegmented, MyTextarea, type MyToolbarAction, type MyTableColumn, type MyTableSelectionChange } from '@mingyue-ui/vue'
import { useId, computed, inject, nextTick, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArchiveRestore,
  ArrowLeft,
  ArrowUp,
  Bot,
  Cloud,
  Copy,
  FolderInput,
  Disc,
  Download,
  FileArchive,
  FileCode,
  FileText,
  Film,
  Folder,
  FolderOpen,
  FolderPlus,
  FolderRoot,
  HardDrive,
  Home,
  Image as ImageIcon,
  LayoutGrid,
  List,
  Music,
  PanelLeftClose,
  PanelLeftOpen,
  Pencil,
  Send,
  Server,
  Star,
  Trash2,
  Upload,
  X,
} from 'lucide-vue-next'
import AddWidgetButton from '@/components/widgets/AddWidgetButton.vue'
import PathInput from '@/components/PathInput.vue'
import AppHeaderSearch from '@/components/AppHeaderSearch.vue'
import AppWorkspace from '@/components/AppWorkspace.vue'
import AppSidebarNav from '@/components/AppSidebarNav.vue'
import SidebarHoverPill from '@/components/SidebarHoverPill.vue'
import { useCollapsibleSidebar } from '@/composables/useCollapsibleSidebar'
import {
  apiClient,
  actionError,
  uploadMultipartWithProgress,
  type FileBookmark,
  type FileEntry,
  type QuickRoot,
  type WebDAVSettings,
} from '@/api/client'
import { useI18n } from '@/i18n'
import { useAgentTask } from '@/stores/agentTask'
import { usePortalStore } from '@/stores/portal'
import { useToastStore } from '@/stores/toast'
import { isAgentSourceFile } from '@/utils/agentTasks'
import { formatBytes } from '@/utils/format'
import { copyToClipboard } from '@/utils/clipboard'

const { t } = useI18n()
const { openFileTask } = useAgentTask()
const batchModalModeFormId = useId()
const webdavFormId = useId()
const archiveFormId = useId()

const mobileSidebarOpen = ref(false)
const fileColumns = computed<MyTableColumn[]>(() => [
  { key: 'name', label: t('files.colName') },
  { key: 'size', label: t('files.colSize'), width: '6rem' },
  { key: 'mode_octal', label: t('files.colPerms'), width: '5rem' },
  { key: 'mod_time', label: t('files.colModTime'), width: '10rem' },
  { key: 'actions', label: t('files.colActions'), align: 'right', width: '10rem' },
])

const route = useRoute()
const router = useRouter()
const portal = usePortalStore()
const toast = useToastStore()
const inAppModal = inject<boolean>('inAppModal', false)

const {
  collapsed: sidebarCollapsed,
  hover: sidebarHover,
  showHover: showSidebarHover,
  hideHover: hideSidebarHover,
  toggleCollapsed: toggleSidebarCollapsed,
} = useCollapsibleSidebar('mingyue.sidebar.collapsed.files', { minDesktopWidth: 1024 })

function quickRootMeta(r: QuickRoot) {
  if (r.name.includes('Anydrop')) {
    return { icon: Send, iconClass: 'text-violet-400', iconWrapClass: 'bg-violet-500/15' }
  }
  if (r.path === '/') {
    return { icon: FolderRoot, iconClass: 'text-amber-400', iconWrapClass: 'bg-amber-500/15' }
  }
  if (r.path === '/mnt') {
    return { icon: HardDrive, iconClass: 'text-emerald-400', iconWrapClass: 'bg-emerald-500/15' }
  }
  if (r.path === '/media') {
    return { icon: Disc, iconClass: 'text-cyan-400', iconWrapClass: 'bg-cyan-500/15' }
  }
  if (r.path === '/srv') {
    return { icon: Server, iconClass: 'text-indigo-400', iconWrapClass: 'bg-indigo-500/15' }
  }
  if (r.name.includes('~') || r.path.startsWith('/home/') || r.path === '/root') {
    return { icon: Home, iconClass: 'text-sky-400', iconWrapClass: 'bg-sky-500/15' }
  }
  return { icon: Folder, iconClass: 'text-amber-400 fill-amber-400/20', iconWrapClass: 'bg-amber-500/15' }
}

function fileExtBadge(name: string): string {
  const lastDot = name.lastIndexOf('.')
  if (lastDot <= 0 || lastDot >= name.length - 1) return ''
  const ext = name.slice(lastDot + 1).trim().toUpperCase()
  if (!ext || ext.length > 4) return ''
  return ext
}

function gridTileStyle(item: FileEntry) {
  if (item.is_dir) {
    return {
      icon: Folder,
      iconClass: 'text-amber-400 fill-amber-400/30',
      tileClass:
        'bg-gradient-to-br from-amber-400/22 via-amber-500/14 to-orange-500/18 border-amber-400/28 shadow-[0_6px_16px_rgba(245,158,11,0.12),inset_0_1px_0_rgba(255,255,255,0.2)]',
    }
  }
  switch (item.category) {
    case 'video':
      return {
        icon: Film,
        iconClass: 'text-violet-400',
        tileClass:
          'bg-gradient-to-br from-violet-500/22 to-fuchsia-500/14 border-violet-400/28 shadow-[0_6px_16px_rgba(139,92,246,0.12),inset_0_1px_0_rgba(255,255,255,0.18)]',
      }
    case 'audio':
      return {
        icon: Music,
        iconClass: 'text-emerald-400',
        tileClass:
          'bg-gradient-to-br from-emerald-500/22 to-teal-500/14 border-emerald-400/28 shadow-[0_6px_16px_rgba(16,185,129,0.12),inset_0_1px_0_rgba(255,255,255,0.18)]',
      }
    case 'text':
      return {
        icon: FileCode,
        iconClass: 'text-sky-400',
        tileClass:
          'bg-gradient-to-br from-sky-500/22 to-cyan-500/14 border-sky-400/28 shadow-[0_6px_16px_rgba(56,189,248,0.12),inset_0_1px_0_rgba(255,255,255,0.18)]',
      }
    case 'archive':
      return {
        icon: FileArchive,
        iconClass: 'text-orange-400',
        tileClass:
          'bg-gradient-to-br from-orange-500/22 to-amber-500/14 border-orange-400/28 shadow-[0_6px_16px_rgba(249,115,22,0.12),inset_0_1px_0_rgba(255,255,255,0.18)]',
      }
    default:
      return {
        icon: FileText,
        iconClass: 'text-zinc-400',
        tileClass:
          'bg-[var(--my-canvas-sub)] border-[var(--my-canvas-border)] shadow-[0_4px_12px_rgba(0,0,0,0.12),inset_0_1px_0_rgba(255,255,255,0.1)]',
      }
  }
}

const returnContext = computed(() => portal.filesReturnContext)

function handleReturnToSource() {
  portal.returnFromFiles(router, inAppModal)
}

const currentPath = ref('')
const parentPath = ref('')
const entries = ref<FileEntry[]>([])
const quickRoots = ref<QuickRoot[]>([])
const bookmarks = ref<FileBookmark[]>([])
const rootNav = computed(() => quickRoots.value.map(root => ({
  id: root.path, label: root.name, subtitle: root.path, ...quickRootMeta(root),
})))
const bookmarkNav = computed(() => bookmarks.value.map(bookmark => ({
  id: bookmark.path, bookmarkId: bookmark.id, label: bookmark.name, subtitle: bookmark.path,
  icon: Star, iconClass: 'text-amber-400 fill-amber-400/25', iconWrapClass: 'bg-amber-500/15',
})))
const webdav = ref<WebDAVSettings>({ enabled: false, root_dir: '' })
const loading = ref(false)
const errorMsg = ref('')
const searchQuery = ref('')

// 视图模式（列表 / 网格），记忆在浏览器本地
const VIEW_MODE_KEY = 'mingyue.files.viewMode'
const viewMode = ref<'list' | 'grid'>(
  localStorage.getItem(VIEW_MODE_KEY) === 'grid' ? 'grid' : 'list',
)
function setViewMode(mode: string) {
  if (mode !== 'list' && mode !== 'grid') return
  viewMode.value = mode
  localStorage.setItem(VIEW_MODE_KEY, mode)
}

// 多选与批量操作状态
const selectedPaths = ref<Set<string>>(new Set())
const selectionAnchor = ref<string | number | null>(null)
const batchBusy = ref(false)
const batchCommands = [
  { id: 'files.batchArchive', icon: FileArchive, run: openArchiveModal },
  { id: 'files.batchMove', icon: FolderInput, run: () => openBatchDestModal('move') },
  { id: 'files.batchCopy', icon: Copy, run: () => openBatchDestModal('copy') },
  { id: 'files.batchDelete', icon: Trash2, run: runBatchDelete },
] as const
const batchIcons = new Map<string, typeof FileArchive>(batchCommands.map(({ id, icon }) => [id, icon]))
const batchActions = computed<MyToolbarAction[]>(() => batchCommands.map(({ id }) => ({
  id, label: t(id), disabled: batchBusy.value,
  priority: id === 'files.batchMove' ? 2 : id === 'files.batchCopy' ? 1 : 0,
  tone: id === 'files.batchDelete' ? 'danger' : 'default',
})))
function runBatchAction(action: MyToolbarAction) {
  if (!batchBusy.value) batchCommands.find(command => command.id === action.id)?.run()
}
const batchModalMode = ref<'move' | 'copy' | null>(null)
const batchDestDir = ref('')
const zipFormRef = ref<HTMLFormElement | null>(null)
const zipPathsJSON = ref('[]')

const fileInputRef = ref<HTMLInputElement | null>(null)
const dragActive = ref(false)
const uploading = ref(false)
const uploadPercent = ref(0)

const previewEntry = ref<FileEntry | null>(null)
const editorContent = ref('')
const savingText = ref(false)

const webdavModalOpen = ref(false)
const savingWebDAV = ref(false)
const webdavForm = reactive<WebDAVSettings>({ enabled: false, root_dir: '' })

const webdavEndpoint = computed(() => `${window.location.origin}/dav/`)

const filteredEntries = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return entries.value
  return entries.value.filter((e) => e.name.toLowerCase().includes(q))
})

// Bound the table and thumbnail DOM. Paths, selection and filtering span the entire directory.
const pageSize = 60
const filePage = ref(1)
const fileScroll = ref<HTMLElement | null>(null)
const paged = computed(() => filteredEntries.value.length > pageSize)
const pageOffset = computed(() => (filePage.value - 1) * pageSize)
const pageEntries = computed(() => filteredEntries.value.slice(pageOffset.value, pageOffset.value + pageSize))
const allMatchesSelected = computed(() => filteredEntries.value.every(row => selectedPaths.value.has(row.path)))

watch([searchQuery, currentPath], () => { filePage.value = 1 })
watch(filteredEntries, rows => {
  filePage.value = Math.min(filePage.value, Math.max(1, Math.ceil(rows.length / pageSize)))
})
watch([filePage, searchQuery, currentPath], () => {
  if (fileScroll.value) fileScroll.value.scrollTop = 0
}, { flush: 'post' })

async function changeFilePage(page: number) {
  filePage.value = page
  await nextTick()
  const target = fileScroll.value
  if (!target) return
  if (target.getBoundingClientRect().top < 0) target.scrollIntoView({ block: 'start' })
  target.querySelector<HTMLButtonElement>('.file-open')?.focus({ preventScroll: true })
}

function toggleMatches() {
  const next = new Set(selectedPaths.value)
  const clear = allMatchesSelected.value
  for (const row of filteredEntries.value) {
    if (clear) next.delete(row.path)
    else next.add(row.path)
  }
  selectedPaths.value = next
  selectionAnchor.value = null
}

// MyDataTable handles ranges on the current page. Extend an off-page Shift anchor by path.
function syncRangeSelection(change: MyTableSelectionChange) {
  if (change.scope === 'visible') return
  if (change.scope === 'row' && change.event?.shiftKey && selectionAnchor.value !== null) {
    applyRange(pageOffset.value + change.index, change.selected, true)
  }
  selectionAnchor.value = String(change.key)
}

const selectedCount = computed(() => selectedPaths.value.size)

// Use the entire directory, including selections hidden by search or pagination.
const selectedEntries = computed(() => entries.value.filter(e => selectedPaths.value.has(e.path)))
const selectedFileBytes = computed(() =>
  selectedEntries.value.reduce((total, e) => total + (e.is_dir ? 0 : e.size), 0),
)
const canDelegateSelection = computed(() =>
  selectedCount.value > 0 && selectedEntries.value.length === selectedCount.value &&
  selectedEntries.value.every(isAgentSourceFile),
)

function delegateSelection() {
  if (batchBusy.value || loading.value || !currentPath.value || !canDelegateSelection.value) return
  openFileTask(selectedEntries.value, currentPath.value)
}

const destSuggestions = computed(() => {
  const seen = new Set<string>()
  const list: { label: string; path: string }[] = []
  const push = (label: string, p: string) => {
    if (!p || seen.has(p)) return
    seen.add(p)
    list.push({ label, path: p })
  }
  if (parentPath.value) push(t('files.parentDir'), parentPath.value)
  if (currentPath.value && batchModalMode.value === 'copy') {
    push(t('files.copyHere'), currentPath.value)
  }
  for (const r of quickRoots.value) push(r.name, r.path)
  for (const bm of bookmarks.value) push(`★ ${bm.name}`, bm.path)
  for (const e of entries.value) {
    if (e.is_dir && !selectedPaths.value.has(e.path)) {
      push(`./${e.name}`, e.path)
    }
  }
  return list
})

const breadcrumbs = computed(() => {
  const p = currentPath.value
  if (!p) return []
  const isWin = /^[a-zA-Z]:\\/.test(p)
  if (isWin) {
    const parts = p.split('\\').filter(Boolean)
    return parts.map((part, idx) => ({
      label: part,
      path: idx === 0 ? `${part}\\` : `${parts.slice(0, idx + 1).join('\\')}`,
    }))
  }
  const parts = p.split('/').filter(Boolean)
  const list = [{ label: '/', path: '/' }]
  parts.forEach((part, idx) => {
    list.push({
      label: part,
      path: '/' + parts.slice(0, idx + 1).join('/'),
    })
  })
  return list
})

function clearSelection() {
  selectedPaths.value = new Set()
  selectionAnchor.value = null
}

// Keep the grid and table anchored to the same path, even when filtering reorders rows.
function toggleRowSelection(item: FileEntry, idx: number, ev: MouseEvent) {
  applyRange(idx, !selectedPaths.value.has(item.path), ev.shiftKey)
  selectionAnchor.value = item.path
}

function applyRange(idx: number, select: boolean, shift: boolean) {
  const next = new Set(selectedPaths.value)
  const anchor = shift ? filteredEntries.value.findIndex(row => row.path === selectionAnchor.value) : -1
  const start = anchor < 0 ? idx : Math.min(anchor, idx)
  const end = Math.max(anchor, idx)
  for (const row of filteredEntries.value.slice(start, end + 1)) {
    if (select) next.add(row.path)
    else next.delete(row.path)
  }
  selectedPaths.value = next
}

async function triggerBatchZipDownload() {
  const paths = Array.from(selectedPaths.value)
  if (paths.length === 0) return
  zipPathsJSON.value = JSON.stringify(paths)
  await nextTick()
  zipFormRef.value?.submit()
  toast.info(t('files.zipStarted', { count: paths.length }))
}

function openBatchDestModal(mode: 'move' | 'copy') {
  batchModalMode.value = mode
  batchDestDir.value = mode === 'copy' ? currentPath.value : parentPath.value || currentPath.value
}

async function confirmBatchTransfer() {
  const mode = batchModalMode.value
  const paths = Array.from(selectedPaths.value)
  if (!mode || paths.length === 0 || !batchDestDir.value.trim()) return

  batchBusy.value = true
  try {
    const endpoint = mode === 'move' ? '/api/v1/files/batch/move' : '/api/v1/files/batch/copy'
    const { data, error } = await apiClient.POST(endpoint, {
      body: { paths, dest_dir: batchDestDir.value.trim() },
    })
    if (error || !data) {
      toast.error(actionError(error, t('files.batchFailed')))
      return
    }
    const summary = t(mode === 'move' ? 'files.movedCount' : 'files.copiedCount', { count: data.succeeded })
    showBatchResult(summary, data.failed)
    batchModalMode.value = null
    clearSelection()
    await loadDir(currentPath.value)
  } finally {
    batchBusy.value = false
  }
}

function showBatchResult(summary: string, failed?: { error: string }[] | null) {
  if (!failed?.length) {
    toast.success(summary)
    return
  }
  const totals = summary + ' · ' + t('files.failedCount', { count: failed.length })
  toast.error(actionError(failed[0]?.error, totals))
}

async function runBatchDelete() {
  const paths = Array.from(selectedPaths.value)
  if (batchBusy.value || !paths.length) return
  const directory = currentPath.value
  const request = directoryRequest
  if (!(await confirmAction(t('files.batchDeleteConfirm', { count: paths.length })))) return
  if (batchBusy.value || directoryChanged(directory, request)) return
  batchBusy.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/files/batch/delete', {
      body: { paths },
    })
    if (error || !data) {
      toast.error(actionError(error, t('files.deleteFailed')))
      return
    }
    showBatchResult(t('files.deletedCount', { count: data.succeeded }), data.failed)
    if (request === directoryRequest) await loadDir(directory)
  } catch {
    toast.error(t('files.deleteFailed'))
  } finally {
    batchBusy.value = false
  }
}

function rawUrl(filePath: string, download: boolean): string {
  const q = new URLSearchParams({ path: filePath })
  if (download) q.set('download', '1')
  return `/api/v1/files/raw?${q.toString()}`
}

function formatTime(iso: string): string {
  try {
    return new Date(iso).toLocaleString('zh-CN', { hour12: false })
  } catch {
    return iso
  }
}

let directoryRequest = 0
let previewRequest = 0

function normalizeFilePath(path: string) {
  return path.replace(/\\/g, '/').replace(/\/+$/, '')
}

async function applyLaunchTarget(dir?: string, filePath?: string): Promise<boolean> {
  const cleanDir = dir?.trim()
  if (!cleanDir) return false
  previewEntry.value = null
  const result = await loadDir(cleanDir)
  if (filePath && result && result.id === directoryRequest) {
    const target = normalizeFilePath(filePath)
    const item = result.entries.find((e) => !e.is_dir && normalizeFilePath(e.path) === target)
    if (item) await openEntry(item)
  }
  // Even an unsuccessful explicit launch consumes the target. Never fall back to an older one.
  return true
}

async function loadRoots() {
  const { data } = await apiClient.GET('/api/v1/files/roots')
  if (!data) return false
  quickRoots.value = data.quick_roots ?? []
  bookmarks.value = data.bookmarks ?? []
  webdav.value = data.webdav
  webdavForm.enabled = data.webdav.enabled
  webdavForm.root_dir = data.webdav.root_dir

  const launch = portal.consumeFilesLaunchTarget()
  if (launch && (await applyLaunchTarget(launch.dir, launch.filePath))) {
    return
  }
  const queryPath = !inAppModal && typeof route.query.path === 'string' ? route.query.path : ''
  const queryFile = !inAppModal && typeof route.query.file === 'string' ? route.query.file : ''
  if (queryPath && (await applyLaunchTarget(queryPath, queryFile))) {
    return
  }
  if (!currentPath.value) {
    await loadDir(data.default_home)
  }
}

async function loadDir(dirPath: string) {
  const id = ++directoryRequest
  ++previewRequest
  loading.value = true
  errorMsg.value = ''
  clearSelection()
  try {
    const { data, error } = await apiClient.GET('/api/v1/files/list', {
      params: { query: { path: dirPath } },
    })
    if (id !== directoryRequest) return
    if (error || !data) {
      errorMsg.value = actionError(error, t('files.readFailed'))
      return
    }
    currentPath.value = data.path
    portal.lastOpenedFilesDir = data.path
    parentPath.value = data.parent
    entries.value = data.entries ?? []
    searchQuery.value = ''
    return { id, entries: entries.value }
  } catch {
    if (id === directoryRequest) errorMsg.value = t('files.readFailed')
  } finally {
    if (id === directoryRequest) loading.value = false
  }
}

async function openEntry(item: FileEntry) {
  if (item.is_dir) {
    await loadDir(item.path)
    return
  }
  const id = ++previewRequest
  if (item.category === 'text') {
    const { data, error } = await apiClient.GET('/api/v1/files/text', {
      params: { query: { path: item.path } },
    })
    if (id !== previewRequest) return
    if (error || !data) {
      toast.error(actionError(error, t('files.openFailed')))
      return
    }
    editorContent.value = data.content
  }
  previewEntry.value = item
}

async function saveEditorText() {
  if (!previewEntry.value) return
  savingText.value = true
  try {
    const { error } = await apiClient.PUT('/api/v1/files/text', {
      body: { path: previewEntry.value.path, content: editorContent.value },
    })
    if (error) {
      toast.error(actionError(error, t('files.saveFailed')))
      return
    }
    toast.success(t('files.saved'))
    await loadDir(currentPath.value)
  } finally {
    savingText.value = false
  }
}

async function uploadFiles(files: FileList | File[]) {
  if (!files || files.length === 0) return
  uploading.value = true
  uploadPercent.value = 0
  try {
    const url = `/api/v1/files/upload?dir=${encodeURIComponent(currentPath.value)}`
    await uploadMultipartWithProgress(url, files, (pct) => {
      uploadPercent.value = pct
    })
    toast.success(t('files.uploaded', { count: files.length }))
    await loadDir(currentPath.value)
  } catch (err) {
    toast.error(actionError(err, t('files.uploadFailed')))
  } finally {
    uploading.value = false
    uploadPercent.value = 0
  }
}

function handleInputFiles(e: Event) {
  const input = e.target as HTMLInputElement
  if (input.files && input.files.length > 0) {
    uploadFiles(input.files)
    input.value = ''
  }
}

function handleDropFiles(e: DragEvent) {
  dragActive.value = false
  if (e.dataTransfer?.files && e.dataTransfer.files.length > 0) {
    uploadFiles(e.dataTransfer.files)
  }
}

function directoryChanged(path: string, request: number) {
  if (directoryRequest === request && currentPath.value === path) return false
  toast.info(t('files.directoryChanged'))
  return true
}

async function promptMkdir() {
  if (loading.value || !currentPath.value) return
  const directory = currentPath.value
  const request = directoryRequest
  const name = await promptText(t('files.folderName'))
  if (!name || !name.trim()) return
  if (directoryChanged(directory, request)) return
  const sep = directory.includes('\\') ? '\\' : '/'
  const target = directory + (directory.endsWith(sep) ? '' : sep) + name.trim()

  const { error } = await apiClient.POST('/api/v1/files/mkdir', {
    body: { path: target },
  })
  if (error) {
    toast.error(actionError(error, t('files.folderFailed')))
    return
  }
  toast.success(t('files.folderCreated'))
  if (request === directoryRequest) await loadDir(directory)
}

async function promptRename(item: FileEntry) {
  const nextPath = await promptText(t('files.newPath'), item.path)
  if (!nextPath || nextPath.trim() === '' || nextPath.trim() === item.path) return
  const { error } = await apiClient.POST('/api/v1/files/rename', {
    body: { src: item.path, dst: nextPath.trim() },
  })
  if (error) {
    toast.error(actionError(error, t('files.renameFailed')))
    return
  }
  toast.success(t('files.pathUpdated'))
  await loadDir(currentPath.value)
}

async function removeEntry(item: FileEntry) {
  const directory = currentPath.value
  const request = directoryRequest
  const warn = t(item.is_dir ? 'files.deleteFolderConfirm' : 'files.deleteFileConfirm', { name: item.name })
  if (!(await confirmAction(warn)) || directoryChanged(directory, request)) return

  try {
    const { error } = await apiClient.DELETE('/api/v1/files', {
      params: { query: { path: item.path } },
    })
    if (error) {
      toast.error(actionError(error, t('files.deleteFailed')))
      return
    }
    toast.success(t('files.deleted', { name: item.name }))
    if (request === directoryRequest) await loadDir(directory)
  } catch {
    toast.error(t('files.deleteFailed'))
  }
}

async function bookmarkCurrentDir() {
  if (!currentPath.value) return
  const { error } = await apiClient.POST('/api/v1/files/bookmarks', {
    body: { path: currentPath.value },
  })
  if (error) {
    toast.error(actionError(error, t('files.bookmarkFailed')))
    return
  }
  toast.success(t('files.bookmarked'))
  await loadRoots()
}

async function removeBookmark(id: number) {
  await apiClient.DELETE('/api/v1/files/bookmarks/{id}', {
    params: { path: { id } },
  })
  await loadRoots()
}

async function saveWebDAV() {
  savingWebDAV.value = true
  try {
    const { data, error } = await apiClient.PUT('/api/v1/files/webdav', {
      body: { ...webdavForm },
    })
    if (error || !data) {
      toast.error(actionError(error, t('files.webdavFailed')))
      return
    }
    webdav.value = data
    toast.success(t(data.enabled ? 'files.webdavEnabled' : 'files.webdavDisabled'))
    webdavModalOpen.value = false
  } finally {
    savingWebDAV.value = false
  }
}

async function copyWebDAVUrl() {
  const ok = await copyToClipboard(webdavEndpoint.value)
  if (ok) {
    toast.success(t('files.webdavCopied'))
  } else {
    toast.info(t('common.copyFailedManual', { text: webdavEndpoint.value }))
  }
}

function thumbUrl(path: string): string {
  return `/api/v1/files/thumb?path=${encodeURIComponent(path)}`
}

function isExtractableArchive(name: string): boolean {
  const lower = name.toLowerCase()
  return lower.endsWith('.zip') || lower.endsWith('.tar.gz') || lower.endsWith('.tgz') || lower.endsWith('.tar')
}

const archiveModalOpen = ref(false)
const archiving = ref(false)
const archiveForm = reactive({
  name: 'archive',
  format: 'zip' as 'zip' | 'tar.gz',
})

function openArchiveModal() {
  if (selectedPaths.value.size === 0) return
  const now = new Date()
  archiveForm.name = `archive-${now.getFullYear()}${String(now.getMonth() + 1).padStart(2, '0')}${String(now.getDate()).padStart(2, '0')}`
  archiveForm.format = 'zip'
  archiveModalOpen.value = true
}

async function confirmCreateArchive() {
  const paths = Array.from(selectedPaths.value)
  if (paths.length === 0) return
  const baseName = archiveForm.name.trim()
  if (!baseName) return
  const sep = currentPath.value.includes('\\') ? '\\' : '/'
  const dir = currentPath.value.endsWith(sep) ? currentPath.value.slice(0, -1) : currentPath.value
  const destPath = `${dir}${sep}${baseName}`

  archiving.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/files/archive', {
      body: {
        paths,
        dest_path: destPath,
        format: archiveForm.format,
      },
    })
    if (error || !data) {
      toast.error(actionError(error, t('files.archiveFailed')))
      return
    }
    toast.success(t('files.archiveSuccess', { count: data.entry_count, name: data.path.split(/[/\\]/).pop() || baseName }))
    archiveModalOpen.value = false
    clearSelection()
    await loadDir(currentPath.value)
  } finally {
    archiving.value = false
  }
}

async function extractArchiveFile(item: FileEntry) {
  if (loading.value || !currentPath.value) return
  const directory = currentPath.value
  const request = directoryRequest
  if (!(await confirmAction(t('files.extractConfirm', { name: item.name }), 'primary'))) return
  if (directoryChanged(directory, request)) return
  const { data, error } = await apiClient.POST('/api/v1/files/extract', {
    body: {
      archive_path: item.path,
      dest_dir: directory,
    },
  })
  if (error || !data) {
    toast.error(actionError(error, t('files.extractFailed')))
    return
  }
  toast.success(t('files.extractSuccess', { count: data.entry_count }))
  if (request === directoryRequest) await loadDir(directory)
}

useAppHeader({ refresh: { handler: async () => { await loadDir(currentPath.value) }, loading } })

watch(
  () => portal.filesLaunchTarget,
  async (next) => {
    if (!next) return
    const consumed = portal.consumeFilesLaunchTarget()
    if (consumed) {
      await applyLaunchTarget(consumed.dir, consumed.filePath)
    }
  },
)

onAppLaunch(loadRoots)
</script>

<style scoped>
.file-scroll { scroll-margin-top: calc(8.5rem + var(--my-safe-top)); }
.file-open:focus-visible {
  outline: 2px solid var(--my-accent-top);
  outline-offset: 2px;
}
/* Keep the five archive actions clear of the selection box on narrow tiles. */
.file-tile { container-type: inline-size; }
@media (pointer: fine) {
  @container (width >= 11rem) {
    .file-tools { position: absolute; top: .375rem; right: .375rem; }
  }
}
@media (pointer: coarse) {
  .file-tile .my-checkbox, .file-tile .file-tools { opacity: 1; }
  .file-scroll .my-btn[data-size="icon-xs"] { min-width: 2rem; min-height: 2rem; }
  .file-scroll .my-checkbox { width: 1.25rem; height: 1.25rem; }
}

/* 手机端文件列表随页面滚动。 */
@media (width < 48rem) {
  .file-workspace :deep(.my-split-main) {
    flex: auto;
  }
}
</style>
