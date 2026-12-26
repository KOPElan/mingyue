<template>
  <div
    class="relative flex flex-col gap-3.5 md:flex-1 md:min-h-0"
    @dragover.prevent="dragActive = true"
    @dragleave.self="dragActive = false"
    @drop.prevent="handleDropFiles"
  >
    <!-- 顶部标题栏居中搜索框 -->
    <AppHeaderPortal position="center">
      <SearchInput
        v-model="searchQuery"
        variant="glass"
        :placeholder="t('files.filterPlaceholder')"
        :clear-label="t('common.clear')"
        class="w-full max-w-md min-w-0"
      />
    </AppHeaderPortal>

    <!-- 拖拽上传高亮遮罩 -->
    <div
      v-if="dragActive"
      class="fixed inset-0 z-50 bg-sky-950/60 flex items-center justify-center pointer-events-none"
    >
      <div class="app-panel rounded-3xl px-10 py-8 border-2 border-dashed border-sky-400 text-center space-y-2">
        <Upload class="w-10 h-10 text-sky-300 mx-auto" />
        <p class="text-lg font-semibold text-white">{{ t('files.dropTitle') }}</p>
        <p class="text-xs text-zinc-300 font-mono">{{ currentPath }}</p>
      </div>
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
        class="flex flex-wrap md:flex-nowrap items-center justify-between gap-2.5"
      >
        <!-- 左侧：返回 / 上级 / 面包屑路径 / 收藏 统一胶囊 -->
        <div class="glass-capsule h-[40px] px-1.5 flex items-center gap-1 flex-1 min-w-[220px]">
          <button
            v-if="returnContext"
            type="button"
            class="btn-soft btn-xs shrink-0"
            @click="handleReturnToSource"
          >
            <ArrowLeft class="w-3.5 h-3.5" />
            <span>{{ returnContext.label }}</span>
          </button>

          <button
            type="button"
            :disabled="!parentPath"
            :title="t('files.parentDir')"
            class="btn-ghost btn-icon-sm shrink-0"
            @click="parentPath && loadDir(parentPath)"
          >
            <ArrowUp class="w-4 h-4" />
          </button>

          <div class="h-4 w-px bg-[var(--canvas-border)] shrink-0" />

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
              <span :class="idx === breadcrumbs.length - 1 ? 'ui-accent-text font-semibold' : ''">
                {{ crumb.label }}
              </span>
            </button>
          </div>

          <div class="h-4 w-px bg-[var(--canvas-border)] shrink-0" />

          <button
            type="button"
            :title="t('files.bookmark')"
            :aria-label="t('files.bookmark')"
            class="btn-ghost btn-icon-sm shrink-0 hover:!text-amber-400"
            @click="bookmarkCurrentDir"
          >
            <Star class="w-3.5 h-3.5 text-amber-400" />
          </button>
        </div>

        <!-- 右侧：视图切换胶囊 + 操作胶囊 + 主上传胶囊 -->
        <div class="flex flex-wrap items-center gap-2 shrink-0">
          <div class="glass-capsule h-[40px] p-1 inline-flex items-center gap-0.5 shrink-0" role="group">
            <button
              type="button"
              :title="t('files.listView')"
              :aria-label="t('files.listView')"
              class="liquid-pill-tab !h-[32px] !px-2.5"
              :class="viewMode === 'list' ? 'liquid-pill-tab-active' : ''"
              @click="setViewMode('list')"
            >
              <List class="w-3.5 h-3.5" />
            </button>
            <button
              type="button"
              :title="t('files.gridView')"
              :aria-label="t('files.gridView')"
              class="liquid-pill-tab !h-[32px] !px-2.5"
              :class="viewMode === 'grid' ? 'liquid-pill-tab-active' : ''"
              @click="setViewMode('grid')"
            >
              <LayoutGrid class="w-3.5 h-3.5" />
            </button>
          </div>

          <div class="glass-capsule h-[40px] px-1.5 inline-flex items-center gap-0.5 shrink-0">
            <button
              type="button"
              class="btn-ghost btn-sm"
              @click="promptMkdir"
            >
              <FolderPlus class="w-3.5 h-3.5 text-sky-400" />
              <span>{{ t('files.newFolder') }}</span>
            </button>

            <div class="h-4 w-px bg-[var(--canvas-border)] shrink-0" />

            <button
              type="button"
              class="btn-ghost btn-sm"
              @click="webdavModalOpen = true"
            >
              <Cloud class="w-3.5 h-3.5" :class="webdav.enabled ? 'text-emerald-400' : ''" />
              <span>WebDAV</span>
              <span
                v-if="webdav.enabled"
                class="w-1.5 h-1.5 rounded-full bg-emerald-400 shadow-[0_0_6px_rgba(52,211,153,0.7)]"
              />
            </button>
          </div>

          <button
            type="button"
            class="btn-primary h-[40px] px-4 shrink-0"
            @click="fileInputRef?.click()"
          >
            <Upload class="w-3.5 h-3.5" />
            <span>{{ t('files.streamUpload') }}</span>
          </button>
        </div>
      </div>

      <!-- 多选批量操作等高单条胶囊栏（原地替换顶部工具栏，零位移） -->
      <div
        v-else
        class="glass-capsule h-[40px] pl-1.5 pr-1 flex items-center justify-between gap-2 w-full"
      >
        <div class="flex items-center gap-2 min-w-0">
          <button
            type="button"
            class="btn-ghost btn-icon-sm shrink-0"
            :title="t('files.clearSelect')"
            :aria-label="t('files.clearSelect')"
            @click="clearSelection"
          >
            <X class="w-4 h-4" />
          </button>
          <div class="h-4 w-px bg-[var(--canvas-border)] shrink-0" />
          <span class="px-2.5 py-0.5 rounded-full text-xs font-semibold ui-pill-active shrink-0">
            {{ t('files.selectedCount', { count: selectedCount }) }}
          </span>
          <span v-if="selectedFileBytes > 0" class="text-xs font-mono text-zinc-300 shrink-0">
            {{ formatBytes(selectedFileBytes) }}
          </span>
          <span class="hidden xl:inline text-[11px] text-zinc-500 truncate">
            {{ t('files.shiftHint') }}
          </span>
        </div>

        <div class="flex items-center gap-0.5 shrink-0 overflow-x-auto no-scrollbar">
          <button
            type="button"
            :disabled="batchBusy"
            class="btn-ghost btn-sm"
            @click="openArchiveModal"
          >
            <PackagePlus class="w-3.5 h-3.5 text-amber-400" />
            <span>{{ t('files.batchArchive') }}</span>
          </button>

          <button
            type="button"
            :disabled="batchBusy"
            class="btn-ghost btn-sm"
            @click="openBatchDestModal('move')"
          >
            <FolderInput class="w-3.5 h-3.5 text-sky-400" />
            <span>{{ t('files.batchMove') }}</span>
          </button>

          <button
            type="button"
            :disabled="batchBusy"
            class="btn-ghost btn-sm"
            @click="openBatchDestModal('copy')"
          >
            <Copy class="w-3.5 h-3.5 text-emerald-400" />
            <span>{{ t('files.batchCopy') }}</span>
          </button>

          <button
            type="button"
            :disabled="batchBusy"
            class="btn-ghost btn-sm hover:!bg-rose-500/18 hover:!text-rose-400"
            @click="runBatchDelete"
          >
            <Trash2 class="w-3.5 h-3.5 text-rose-400" />
            <span>{{ t('files.batchDelete') }}</span>
          </button>

          <div class="h-4 w-px bg-[var(--canvas-border)] mx-1 shrink-0" />

          <button
            type="button"
            :disabled="batchBusy"
            class="btn-primary h-[32px] px-3.5 shrink-0"
            @click="triggerBatchZipDownload"
          >
            <FileArchive class="w-3.5 h-3.5" />
            <span>{{ t('files.batchZip') }}</span>
          </button>
        </div>
      </div>

      <!-- 上传实时进度条 -->
      <div v-if="uploading" class="app-panel rounded-2xl px-4 py-2.5 space-y-1.5">
        <div class="flex items-center justify-between text-xs text-sky-300">
          <span>{{ t('files.uploadingProgress', { percent: uploadPercent }) }}</span>
          <span>{{ t('files.uploadingNote') }}</span>
        </div>
        <div class="h-1.5 w-full rounded-full bg-white/10 overflow-hidden">
          <div
            class="h-full rounded-full bg-gradient-to-r from-sky-400 to-cyan-300 transition-all duration-200"
            :style="{ width: `${uploadPercent}%` }"
          />
        </div>
      </div>
    </div>

    <!-- 一体化两栏工作台：左侧快捷入口/收藏夹轨道 + 右侧文件画布 -->
    <div class="app-panel rounded-2xl overflow-hidden flex flex-col lg:flex-row flex-1 min-h-[420px] md:min-h-0">
      <!-- 快捷位置与收藏夹 -->
      <aside
        class="app-sidebar-rail p-3 space-y-3 lg:space-y-4 border-b lg:border-b-0 lg:border-r border-[var(--canvas-border)] lg:overflow-y-auto lg:min-h-0 lg:transition-[width] lg:duration-200 lg:ease-out shrink-0"
        :class="sidebarCollapsed ? 'lg:w-[60px] lg:px-2' : 'lg:w-56'"
        @scroll="hideSidebarHover"
      >
        <div class="space-y-1.5 lg:space-y-1">
          <!-- 标题与桌面端折叠/展开按钮 -->
          <div
            class="flex items-center px-2"
            :class="sidebarCollapsed ? 'lg:justify-center lg:px-0 lg:pb-1' : 'justify-between'"
          >
            <div
              class="text-[11px] font-medium uppercase tracking-wider text-zinc-500 truncate"
              :class="sidebarCollapsed ? 'lg:hidden' : ''"
            >
              {{ t('files.quickRoots') }}
            </div>
            <button
              type="button"
              class="hidden lg:inline-flex btn-ghost btn-icon-xs shrink-0"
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
            </button>
          </div>
          <div class="flex lg:flex-col gap-1 overflow-x-auto no-scrollbar p-[2px] -m-[2px]">
            <button
              v-for="r in quickRoots"
              :key="r.path"
              type="button"
              class="app-nav-item flex items-center gap-2 px-2.5 py-1.5 lg:py-2 rounded-xl text-xs text-left whitespace-nowrap shrink-0 cursor-pointer"
              :class="[
                currentPath === r.path ? 'app-nav-item-active' : '',
                sidebarCollapsed
                  ? 'lg:w-10 lg:h-10 lg:mx-auto lg:p-0 lg:justify-center lg:transition-transform lg:duration-150 lg:hover:scale-110'
                  : 'lg:w-full',
              ]"
              @mouseenter="
                showSidebarHover($event, {
                  label: r.name,
                  subtitle: r.path,
                  icon: quickRootMeta(r).icon,
                  iconClass: quickRootMeta(r).iconClass,
                  iconWrapClass: quickRootMeta(r).iconWrapClass,
                })
              "
              @focus="
                showSidebarHover($event, {
                  label: r.name,
                  subtitle: r.path,
                  icon: quickRootMeta(r).icon,
                  iconClass: quickRootMeta(r).iconClass,
                  iconWrapClass: quickRootMeta(r).iconWrapClass,
                })
              "
              @mouseleave="hideSidebarHover"
              @blur="hideSidebarHover"
              @click="hideSidebarHover(); loadDir(r.path)"
            >
              <component
                :is="quickRootMeta(r).icon"
                class="w-4 h-4 shrink-0"
                :class="quickRootMeta(r).iconClass"
              />
              <span class="truncate" :class="sidebarCollapsed ? 'lg:hidden' : ''">{{ r.name }}</span>
            </button>
          </div>
        </div>

        <div v-if="bookmarks.length > 0" class="space-y-1.5 lg:space-y-1 pt-2 border-t border-[var(--canvas-border)]">
          <div
            class="px-2 text-[11px] font-medium uppercase tracking-wider text-zinc-500"
            :class="sidebarCollapsed ? 'lg:hidden' : ''"
          >
            {{ t('files.bookmarks', { count: bookmarks.length }) }}
          </div>
          <div class="flex lg:flex-col gap-1 overflow-x-auto no-scrollbar p-[2px] -m-[2px]">
            <div
              v-for="bm in bookmarks"
              :key="bm.id"
              class="app-nav-item group flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl text-xs whitespace-nowrap shrink-0 cursor-pointer"
              :class="[
                currentPath === bm.path ? 'app-nav-item-active' : '',
                sidebarCollapsed
                  ? 'lg:w-10 lg:h-10 lg:mx-auto lg:p-0 lg:justify-center lg:transition-transform lg:duration-150 lg:hover:scale-110'
                  : 'justify-between',
              ]"
              @mouseenter="
                showSidebarHover($event, {
                  label: bm.name,
                  subtitle: bm.path,
                  icon: Star,
                  iconClass: 'text-amber-400 fill-amber-400/25',
                  iconWrapClass: 'bg-amber-500/15',
                })
              "
              @mouseleave="hideSidebarHover"
              @click="hideSidebarHover(); loadDir(bm.path)"
            >
              <div class="flex items-center gap-2 min-w-0">
                <Star class="w-3.5 h-3.5 text-amber-400 fill-amber-400/25 shrink-0" />
                <span class="truncate" :class="sidebarCollapsed ? 'lg:hidden' : ''">{{ bm.name }}</span>
              </div>
              <button
                type="button"
                title="移除收藏"
                class="opacity-70 lg:opacity-0 lg:group-hover:opacity-100 btn-ghost btn-icon-xs hover:!text-rose-400"
                :class="sidebarCollapsed ? 'lg:hidden' : ''"
                @click.stop="removeBookmark(bm.id)"
              >
                <X class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        </div>
        <div
          v-else
          class="hidden space-y-1 pt-2 border-t border-[var(--canvas-border)]"
          :class="sidebarCollapsed ? '' : 'lg:block'"
        >
          <div class="px-2 text-[11px] font-medium uppercase tracking-wider text-zinc-500">
            {{ t('files.bookmarks', { count: 0 }) }}
          </div>
          <div class="px-2 py-2 text-[11px] text-zinc-500">
            {{ t('files.bookmarksEmpty') }}
          </div>
        </div>
      </aside>

      <!-- 右侧文件列表 -->
      <section class="flex-1 min-w-0 min-h-0 flex flex-col overflow-hidden">
        <div class="flex-1 min-h-0 overflow-auto">
          <div v-if="errorMsg" class="p-6 text-sm text-rose-300">{{ errorMsg }}</div>
          <div v-else-if="loading && entries.length === 0" class="p-8 text-center text-sm text-zinc-400">
            {{ t('files.readingDir') }}
          </div>
          <div v-else-if="filteredEntries.length === 0" class="p-12 text-center space-y-2">
            <FolderOpen class="w-10 h-10 text-zinc-600 mx-auto" />
            <p class="text-sm text-zinc-400">{{ t('files.emptyDir') }}</p>
          </div>

          <!-- 网格视图（macOS Finder 无边框呼吸感 + iOS Squircle 图标 + 胶囊悬停操作） -->
          <div
            v-else-if="viewMode === 'grid'"
            class="p-4 sm:p-5 grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 2xl:grid-cols-7 gap-2.5 sm:gap-3"
          >
            <div
              v-for="(item, idx) in filteredEntries"
              :key="item.path"
              class="group relative rounded-2xl border px-2.5 pt-3.5 pb-2.5 flex flex-col items-center text-center gap-2 cursor-pointer transition-all duration-150"
              :class="
                selectedPaths.has(item.path)
                  ? 'bg-sky-500/14 border-sky-400/40 shadow-[inset_0_1px_0_rgba(255,255,255,0.12)]'
                  : 'bg-transparent border-transparent hover:bg-[var(--canvas-row-hover)] hover:border-[var(--canvas-border)]'
              "
              :title="item.name"
              @click="openEntry(item)"
            >
              <input
                type="checkbox"
                :checked="selectedPaths.has(item.path)"
                :aria-label="`选择 ${item.name}`"
                class="ui-checkbox absolute top-2 left-2 z-10 transition-opacity duration-150"
                :class="
                  selectedPaths.has(item.path) || selectedCount > 0
                    ? 'opacity-100'
                    : 'opacity-0 group-hover:opacity-100 focus:opacity-100'
                "
                @click.stop="toggleRowSelection(item, idx, $event)"
              />

              <div
                class="absolute top-1.5 right-1.5 z-10 glass-capsule h-7 px-0.5 inline-flex items-center gap-0.5 opacity-90 sm:opacity-0 sm:group-hover:opacity-100 transition-opacity duration-150"
                @click.stop
              >
                <button
                  v-if="!item.is_dir && isExtractableArchive(item.name)"
                  type="button"
                  :title="t('files.extract')"
                  class="btn-ghost btn-icon-xs hover:!text-amber-300"
                  @click="extractArchiveFile(item)"
                >
                  <ArchiveRestore class="w-3 h-3" />
                </button>
                <a
                  v-if="!item.is_dir"
                  :href="rawUrl(item.path, true)"
                  title="下载原文件"
                  class="btn-ghost btn-icon-xs hover:!text-sky-300"
                >
                  <Download class="w-3 h-3" />
                </a>
                <button
                  type="button"
                  title="重命名 / 移动"
                  class="btn-ghost btn-icon-xs"
                  @click="promptRename(item)"
                >
                  <Pencil class="w-3 h-3" />
                </button>
                <button
                  type="button"
                  title="删除"
                  class="btn-ghost btn-icon-xs hover:!bg-rose-500/18 hover:!text-rose-400"
                  @click="removeEntry(item)"
                >
                  <Trash2 class="w-3 h-3" />
                </button>
              </div>

              <!-- 统一高度视觉舞台：图片为相框缩略图，文件夹与其他文件为 Squircle 图标 -->
              <div class="w-full h-[78px] sm:h-[84px] flex items-center justify-center">
                <div
                  v-if="!item.is_dir && item.category === 'image'"
                  class="relative w-[96px] sm:w-[104px] h-[74px] sm:h-[80px] rounded-xl overflow-hidden bg-[var(--canvas-sub)] border border-[var(--canvas-border)] shadow-md transition-transform duration-200 group-hover:scale-[1.04]"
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
                    软链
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
                    class="absolute -bottom-1 -right-1 px-1.5 py-0.5 rounded-md text-[9px] font-mono font-semibold tracking-tight leading-none bg-[var(--canvas-sticky-bg)] border border-[var(--canvas-border)] text-zinc-300 shadow-sm"
                  >
                    {{ fileExtBadge(item.name) }}
                  </span>
                  <span
                    v-if="item.is_symlink"
                    class="absolute -bottom-1 -left-1 px-1 py-0.5 rounded-md text-[9px] font-medium leading-none bg-[var(--canvas-sticky-bg)] border border-[var(--canvas-border)] text-zinc-300 shadow-sm"
                  >
                    软链
                  </span>
                </div>
              </div>

              <div class="w-full min-w-0 space-y-0.5">
                <div class="text-xs font-medium text-zinc-100 leading-snug line-clamp-2 break-all">
                  {{ item.name }}
                </div>
                <div class="text-[10px] text-zinc-500 font-mono truncate">
                  {{ item.is_dir ? '文件夹' : formatBytes(item.size) }}
                </div>
              </div>
            </div>
          </div>

        <!-- 列表视图 -->
        <table v-else class="w-full text-left text-xs">
          <thead class="sticky top-0 z-10 text-[11px] font-medium text-zinc-400 bg-[var(--canvas-sticky-bg)] border-b border-[var(--canvas-border)]">
            <tr>
              <th class="py-3 pl-4 pr-2 w-10">
                <input
                  type="checkbox"
                  :checked="allVisibleSelected"
                  :indeterminate="someVisibleSelected && !allVisibleSelected"
                  aria-label="全选当前目录"
                  class="ui-checkbox align-middle transition-opacity duration-150"
                  :class="selectedCount > 0 ? 'opacity-100' : 'opacity-45 hover:opacity-100'"
                  @change="toggleSelectAll"
                />
              </th>
              <th class="py-3 px-2 font-medium">{{ t('files.colName') }}</th>
              <th class="py-3 px-3 font-medium w-28">{{ t('files.colSize') }}</th>
              <th class="py-3 px-3 font-medium w-28 hidden md:table-cell">{{ t('files.colPerms') }}</th>
              <th class="py-3 px-3 font-medium w-44 hidden sm:table-cell">{{ t('files.colModTime') }}</th>
              <th class="py-3 pl-3 pr-4 font-medium text-right w-40">{{ t('files.colActions') }}</th>
            </tr>
          </thead>
          <tbody class="app-table-divider">
            <tr
              v-for="(item, idx) in filteredEntries"
              :key="item.path"
              class="group transition-colors cursor-pointer"
              :class="
                selectedPaths.has(item.path)
                  ? 'bg-sky-400/12 hover:bg-sky-400/18'
                  : 'hover:bg-[var(--canvas-row-hover)]'
              "
              @click="openEntry(item)"
            >
                <td class="py-2.5 pl-4 pr-2" @click.stop>
                  <input
                    type="checkbox"
                    :checked="selectedPaths.has(item.path)"
                    :aria-label="`选择 ${item.name}`"
                    class="ui-checkbox align-middle transition-opacity duration-150"
                    :class="selectedPaths.has(item.path) || selectedCount > 0 ? 'opacity-100' : 'opacity-0 group-hover:opacity-100 focus:opacity-100'"
                    @click="toggleRowSelection(item, idx, $event)"
                  />
                </td>
                <td class="py-2.5 px-2">
                  <div class="flex items-center gap-2.5 min-w-0">
                    <Folder v-if="item.is_dir" class="w-[18px] h-[18px] text-amber-400 fill-amber-400/25 shrink-0" />
                    <ImageIcon v-else-if="item.category === 'image'" class="w-[17px] h-[17px] text-pink-400 fill-pink-400/15 shrink-0" />
                    <Film v-else-if="item.category === 'video'" class="w-[17px] h-[17px] text-violet-400 fill-violet-400/15 shrink-0" />
                    <Music v-else-if="item.category === 'audio'" class="w-[17px] h-[17px] text-emerald-400 fill-emerald-400/15 shrink-0" />
                    <FileCode v-else-if="item.category === 'text'" class="w-[17px] h-[17px] text-sky-400 fill-sky-400/15 shrink-0" />
                    <FileArchive v-else-if="item.category === 'archive'" class="w-[17px] h-[17px] text-orange-400 fill-orange-400/15 shrink-0" />
                    <FileText v-else class="w-[17px] h-[17px] text-zinc-400 fill-zinc-400/10 shrink-0" />

                    <span class="text-[13px] text-zinc-100 truncate font-medium">{{ item.name }}</span>
                    <span
                      v-if="item.is_symlink"
                      class="text-[10px] px-1.5 py-0.2 rounded bg-white/8 text-zinc-400"
                    >
                      软链
                    </span>
                  </div>
                </td>
                <td class="py-2.5 px-3 text-zinc-400 whitespace-nowrap">
                  {{ item.is_dir ? '—' : formatBytes(item.size) }}
                </td>
                <td class="py-2.5 px-3 font-mono text-zinc-500 hidden md:table-cell">
                  {{ item.mode_octal }}
                </td>
                <td class="py-2.5 px-3 text-zinc-400 whitespace-nowrap hidden sm:table-cell">
                  {{ formatTime(item.mod_time) }}
                </td>
                <td class="py-2.5 pl-3 pr-4 text-right whitespace-nowrap" @click.stop>
                  <div class="inline-flex items-center gap-0.5 opacity-80 sm:opacity-25 sm:group-hover:opacity-100 transition-opacity duration-150">
                    <button
                      v-if="!item.is_dir && isExtractableArchive(item.name)"
                      type="button"
                      :title="t('files.extract')"
                      class="btn-ghost btn-icon-xs hover:!text-amber-300"
                      @click="extractArchiveFile(item)"
                    >
                      <ArchiveRestore class="w-3.5 h-3.5" />
                    </button>
                    <a
                      v-if="!item.is_dir"
                      :href="rawUrl(item.path, true)"
                      title="下载原文件"
                      class="btn-ghost btn-icon-xs hover:!text-sky-300"
                    >
                      <Download class="w-3.5 h-3.5" />
                    </a>
                    <button
                      type="button"
                      title="重命名 / 移动"
                      class="btn-ghost btn-icon-xs"
                      @click="promptRename(item)"
                    >
                      <Pencil class="w-3.5 h-3.5" />
                    </button>
                    <button
                      type="button"
                      title="删除"
                      class="btn-ghost btn-icon-xs hover:!bg-rose-500/18 hover:!text-rose-400"
                      @click="removeEntry(item)"
                    >
                      <Trash2 class="w-3.5 h-3.5" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <footer
          class="border-t border-[var(--canvas-border)] px-4 py-2 text-[11px] text-zinc-400 flex items-center justify-between gap-3 shrink-0"
        >
          <span class="truncate font-mono">{{ currentPath || '/' }}</span>
          <span class="shrink-0 font-mono">{{ filteredEntries.length }}</span>
        </footer>
      </section>
    </div>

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
    <Teleport to="body">
      <div
        v-if="batchModalMode"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="batchModalMode = null"
      >
        <form
          class="fluent-popover w-full max-w-lg rounded-2xl p-6 space-y-4"
          @submit.prevent="confirmBatchTransfer"
        >
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">
              {{ batchModalMode === 'move' ? t('files.batchMoveTitle') : t('files.batchCopyTitle') }}
              <span class="text-xs font-normal ui-accent-text ml-1">({{ selectedCount }})</span>
            </h3>
            <button type="button" class="btn-ghost btn-icon-sm" :aria-label="t('common.close')" @click="batchModalMode = null">
              <X class="w-4 h-4" />
            </button>
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1.5">{{ t('files.targetDir') }}</label>
            <PathInput
              v-model="batchDestDir"
              required
              placeholder="/home/user/..."
            />
          </div>

          <!-- 快捷选择目标目录（常用位置 + 收藏夹 + 当前目录下的子目录） -->
          <div class="space-y-2">
            <div class="text-[11px] text-zinc-400">{{ t('files.quickTargets') }}</div>
            <div class="flex flex-wrap gap-1.5 max-h-40 overflow-y-auto">
              <button
                v-for="cand in destSuggestions"
                :key="cand.path"
                type="button"
                class="btn-sm"
                :class="batchDestDir === cand.path ? 'btn-soft' : 'btn-secondary'"
                @click="batchDestDir = cand.path"
              >
                <Folder class="w-3 h-3 text-amber-400" />
                <span>{{ cand.label }}</span>
              </button>
            </div>
          </div>

          <div class="flex justify-end gap-2 pt-2 border-t border-white/10">
            <button
              type="button"
              class="btn-ghost"
              @click="batchModalMode = null"
            >
              {{ t('common.cancel') }}
            </button>
            <button
              type="submit"
              :disabled="batchBusy"
              class="btn-primary px-5"
            >
              {{ batchBusy ? t('common.loading') : batchModalMode === 'move' ? t('files.confirmMove') : t('files.confirmCopy') }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <!-- 流式预览 / 在线代码编辑弹窗 -->
    <Teleport to="body">
      <div
        v-if="previewEntry"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="previewEntry = null"
      >
        <div
          class="fluent-popover w-full max-w-4xl max-h-[88vh] rounded-2xl flex flex-col overflow-hidden"
        >
          <div class="flex items-center justify-between px-5 py-3.5 border-b border-[var(--canvas-border)]">
            <div class="min-w-0">
              <div class="text-sm font-semibold text-white truncate">{{ previewEntry.name }}</div>
              <div class="text-[11px] font-mono text-zinc-400 truncate">
                {{ previewEntry.path }} · {{ formatBytes(previewEntry.size) }}
              </div>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <button
                v-if="previewEntry.category === 'text'"
                type="button"
                :disabled="savingText"
                class="btn-primary btn-sm"
                @click="saveEditorText"
              >
                {{ savingText ? t('common.saving') : t('files.saveChanges') }}
              </button>
              <a
                :href="rawUrl(previewEntry.path, true)"
                class="btn-secondary btn-sm"
              >
                {{ t('common.download') }}
              </a>
              <button
                type="button"
                class="btn-ghost btn-icon-sm"
                :aria-label="t('common.close')"
                @click="previewEntry = null"
              >
                <X class="w-4 h-4" />
              </button>
            </div>
          </div>

          <div class="flex-1 overflow-auto p-4 bg-black/35 flex items-center justify-center">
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
            <textarea
              v-else-if="previewEntry.category === 'text'"
              v-model="editorContent"
              spellcheck="false"
              class="w-full h-[65vh] rounded-xl bg-[#0b0d14] border border-white/10 p-4 font-mono text-xs text-zinc-100 leading-relaxed focus:outline-none focus:border-sky-400 resize-none"
            />
            <div v-else class="py-12 text-center space-y-3">
              <FileText class="w-12 h-12 text-zinc-500 mx-auto" />
              <p class="text-sm text-zinc-300">{{ t('files.noPreview') }}</p>
              <a
                :href="rawUrl(previewEntry.path, true)"
                class="btn-primary"
              >
                {{ t('files.downloadNow', { size: formatBytes(previewEntry.size) }) }}
              </a>
            </div>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 内置零依赖 WebDAV 配置弹窗 -->
    <Teleport to="body">
      <div
        v-if="webdavModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="webdavModalOpen = false"
      >
        <form
          class="fluent-popover w-full max-w-md rounded-2xl p-6 space-y-4"
          @submit.prevent="saveWebDAV"
        >
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white flex items-center gap-2">
              <Cloud class="w-4 h-4 ui-accent-text" />
              <span>{{ t('files.webdavTitle') }}</span>
            </h3>
            <button type="button" class="btn-ghost btn-icon-sm" :aria-label="t('common.close')" @click="webdavModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <p class="text-xs text-zinc-400 leading-relaxed">
            {{ t('files.webdavDesc') }}
          </p>

          <label class="flex items-center gap-2.5 text-sm text-zinc-200 cursor-pointer">
            <input v-model="webdavForm.enabled" type="checkbox" class="ui-checkbox" />
            <span>{{ t('files.webdavEnable') }} (<code class="text-sky-300">/dav/</code>)</span>
          </label>

          <div>
            <label class="block text-xs text-zinc-400 mb-1">{{ t('files.webdavRoot') }}</label>
            <input
              v-model="webdavForm.root_dir"
              required
              class="ui-input font-mono"
            />
          </div>

          <div
            v-if="webdavForm.enabled"
            class="app-subpanel rounded-xl p-3 text-xs space-y-1"
          >
            <div class="text-zinc-400">{{ t('files.webdavEndpoint') }}</div>
            <div class="flex items-center justify-between gap-2">
              <code class="text-emerald-300 font-mono truncate">{{ webdavEndpoint }}</code>
              <button
                type="button"
                class="btn-secondary btn-sm shrink-0"
                @click="copyWebDAVUrl"
              >
                {{ t('common.copy') }}
              </button>
            </div>
          </div>

          <div class="flex justify-end gap-2 pt-2 border-t border-white/10">
            <button
              type="button"
              class="btn-ghost"
              @click="webdavModalOpen = false"
            >
              {{ t('common.close') }}
            </button>
            <button
              type="submit"
              :disabled="savingWebDAV"
              class="btn-primary px-5"
            >
              {{ savingWebDAV ? t('common.saving') : t('files.webdavSave') }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <!-- 在线压缩弹窗 -->
    <Teleport to="body">
      <div
        v-if="archiveModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="archiveModalOpen = false"
      >
        <form
          class="fluent-popover w-full max-w-md rounded-2xl p-6 space-y-4"
          @submit.prevent="confirmCreateArchive"
        >
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">{{ t('files.archiveModalTitle') }}</h3>
            <button type="button" class="btn-ghost btn-icon-sm" :aria-label="t('common.close')" @click="archiveModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1">{{ t('files.archiveName') }}</label>
            <input
              v-model="archiveForm.name"
              required
              placeholder="backup"
              class="ui-input ui-input-md font-mono"
            />
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1">{{ t('files.archiveFormat') }}</label>
            <div class="ui-segmented">
              <button
                type="button"
                class="ui-tab !text-xs"
                :class="archiveForm.format === 'zip' ? 'ui-tab-active' : ''"
                @click="archiveForm.format = 'zip'"
              >
                .zip
              </button>
              <button
                type="button"
                class="ui-tab !text-xs"
                :class="archiveForm.format === 'tar.gz' ? 'ui-tab-active' : ''"
                @click="archiveForm.format = 'tar.gz'"
              >
                .tar.gz
              </button>
            </div>
          </div>

          <div class="flex justify-end gap-2 pt-2">
            <button type="button" class="btn-secondary btn-sm" @click="archiveModalOpen = false">
              {{ t('common.cancel') }}
            </button>
            <button type="submit" :disabled="archiving" class="btn-primary btn-sm">
              {{ archiving ? t('files.archiveCreating') : t('files.archiveConfirm') }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <SidebarHoverPill :state="sidebarHover" />
  </div>
</template>

<script setup lang="ts">
import { computed, inject, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArchiveRestore,
  ArrowLeft,
  ArrowUp,
  Cloud,
  Copy,
  Disc,
  Download,
  FileArchive,
  FileCode,
  FileText,
  Film,
  Folder,
  FolderInput,
  FolderOpen,
  FolderPlus,
  FolderRoot,
  HardDrive,
  Home,
  Image as ImageIcon,
  LayoutGrid,
  List,
  Music,
  PackagePlus,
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
import AppHeaderPortal from '@/components/AppHeaderPortal.vue'
import PathInput from '@/components/PathInput.vue'
import SearchInput from '@/components/SearchInput.vue'
import SidebarHoverPill from '@/components/SidebarHoverPill.vue'
import { useAppHeader } from '@/composables/useAppHeader'
import { useCollapsibleSidebar } from '@/composables/useCollapsibleSidebar'
import {
  apiClient,
  extractApiError,
  uploadMultipartWithProgress,
  type FileBookmark,
  type FileEntry,
  type QuickRoot,
  type WebDAVSettings,
} from '@/api/client'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useToastStore } from '@/stores/toast'
import { formatBytes } from '@/utils/format'
import { copyToClipboard } from '@/utils/clipboard'

const { t } = useI18n()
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
          'bg-[var(--canvas-sub)] border-[var(--canvas-border)] shadow-[0_4px_12px_rgba(0,0,0,0.12),inset_0_1px_0_rgba(255,255,255,0.1)]',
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
const webdav = ref<WebDAVSettings>({ enabled: false, root_dir: '' })
const loading = ref(false)
const errorMsg = ref('')
const searchQuery = ref('')

// 视图模式（列表 / 网格），记忆在浏览器本地
const VIEW_MODE_KEY = 'mingyue.files.viewMode'
const viewMode = ref<'list' | 'grid'>(
  localStorage.getItem(VIEW_MODE_KEY) === 'grid' ? 'grid' : 'list',
)
function setViewMode(mode: 'list' | 'grid') {
  viewMode.value = mode
  localStorage.setItem(VIEW_MODE_KEY, mode)
}

// 多选与批量操作状态
const selectedPaths = ref<Set<string>>(new Set())
const lastSelectedIndex = ref<number | null>(null)
const batchBusy = ref(false)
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

const selectedCount = computed(() => selectedPaths.value.size)

const selectedFileBytes = computed(() => {
  let total = 0
  for (const e of entries.value) {
    if (!e.is_dir && selectedPaths.value.has(e.path)) {
      total += e.size
    }
  }
  return total
})

const allVisibleSelected = computed(() => {
  if (filteredEntries.value.length === 0) return false
  return filteredEntries.value.every((e) => selectedPaths.value.has(e.path))
})

const someVisibleSelected = computed(() => {
  return filteredEntries.value.some((e) => selectedPaths.value.has(e.path))
})

const destSuggestions = computed(() => {
  const seen = new Set<string>()
  const list: { label: string; path: string }[] = []
  const push = (label: string, p: string) => {
    if (!p || seen.has(p)) return
    seen.add(p)
    list.push({ label, path: p })
  }
  if (parentPath.value) push('上一级目录', parentPath.value)
  if (currentPath.value && batchModalMode.value === 'copy') {
    push('当前目录 (生成副本)', currentPath.value)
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
  lastSelectedIndex.value = null
}

function toggleSelectAll() {
  const next = new Set(selectedPaths.value)
  if (allVisibleSelected.value) {
    for (const e of filteredEntries.value) next.delete(e.path)
  } else {
    for (const e of filteredEntries.value) next.add(e.path)
  }
  selectedPaths.value = next
}

function toggleRowSelection(item: FileEntry, idx: number, ev: MouseEvent) {
  const next = new Set(selectedPaths.value)
  if (ev.shiftKey && lastSelectedIndex.value !== null) {
    const start = Math.min(lastSelectedIndex.value, idx)
    const end = Math.max(lastSelectedIndex.value, idx)
    const shouldSelect = !next.has(item.path)
    for (let i = start; i <= end; i++) {
      const target = filteredEntries.value[i]
      if (!target) continue
      if (shouldSelect) next.add(target.path)
      else next.delete(target.path)
    }
  } else {
    if (next.has(item.path)) next.delete(item.path)
    else next.add(item.path)
  }
  selectedPaths.value = next
  lastSelectedIndex.value = idx
}

async function triggerBatchZipDownload() {
  const paths = Array.from(selectedPaths.value)
  if (paths.length === 0) return
  zipPathsJSON.value = JSON.stringify(paths)
  await nextTick()
  zipFormRef.value?.submit()
  toast.info(`已开始流式打包下载 ${paths.length} 个选中项`)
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
      toast.error(extractApiError(error, '批量操作失败'))
      return
    }
    const actionLabel = mode === 'move' ? '移动' : '复制'
    const failedCount = (data.failed ?? []).length
    if (failedCount > 0) {
      const firstErr = data.failed?.[0]?.error ?? ''
      toast.error(`已${actionLabel} ${data.succeeded} 项，${failedCount} 项失败：${firstErr}`)
    } else {
      toast.success(`已成功${actionLabel} ${data.succeeded} 项`)
    }
    batchModalMode.value = null
    clearSelection()
    await loadDir(currentPath.value)
  } finally {
    batchBusy.value = false
  }
}

async function runBatchDelete() {
  const paths = Array.from(selectedPaths.value)
  if (paths.length === 0) return
  if (!window.confirm(`确认批量删除已选中的 ${paths.length} 个文件/文件夹吗？此操作不可撤销！`)) {
    return
  }

  batchBusy.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/files/batch/delete', {
      body: { paths },
    })
    if (error || !data) {
      toast.error(extractApiError(error, '批量删除失败'))
      return
    }
    const failedCount = (data.failed ?? []).length
    if (failedCount > 0) {
      toast.error(`已删除 ${data.succeeded} 项，${failedCount} 项失败（${data.failed?.[0]?.error ?? ''}）`)
    } else {
      toast.success(`已批量删除 ${data.succeeded} 项`)
    }
    clearSelection()
    await loadDir(currentPath.value)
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
  if (data) {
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
      errorMsg.value = extractApiError(error, '无法读取目录')
      return
    }
    currentPath.value = data.path
    portal.lastOpenedFilesDir = data.path
    parentPath.value = data.parent
    entries.value = data.entries ?? []
    searchQuery.value = ''
    return { id, entries: entries.value }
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
      toast.error(extractApiError(error, '无法打开文本文件'))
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
      toast.error(extractApiError(error, '保存失败'))
      return
    }
    toast.success('文件内容已原子保存')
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
    toast.success(`已成功上传 ${files.length} 个文件`)
    await loadDir(currentPath.value)
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '上传失败')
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

async function promptMkdir() {
  const name = window.prompt('请输入新文件夹名称：')
  if (!name || !name.trim()) return
  const sep = currentPath.value.includes('\\') ? '\\' : '/'
  const target = currentPath.value.endsWith(sep)
    ? currentPath.value + name.trim()
    : currentPath.value + sep + name.trim()

  const { error } = await apiClient.POST('/api/v1/files/mkdir', {
    body: { path: target },
  })
  if (error) {
    toast.error(extractApiError(error, '创建文件夹失败'))
    return
  }
  toast.success('文件夹已创建')
  await loadDir(currentPath.value)
}

async function promptRename(item: FileEntry) {
  const nextPath = window.prompt('请输入新路径或新名称（支持跨目录移动）：', item.path)
  if (!nextPath || nextPath.trim() === '' || nextPath.trim() === item.path) return
  const { error } = await apiClient.POST('/api/v1/files/rename', {
    body: { src: item.path, dst: nextPath.trim() },
  })
  if (error) {
    toast.error(extractApiError(error, '重命名/移动失败'))
    return
  }
  toast.success('已更新路径')
  await loadDir(currentPath.value)
}

async function removeEntry(item: FileEntry) {
  const warn = item.is_dir
    ? `确认递归删除整个文件夹「${item.name}」吗？此操作不可撤销！`
    : `确认删除文件「${item.name}」吗？此操作不可撤销！`
  if (!window.confirm(warn)) return

  const { error } = await apiClient.DELETE('/api/v1/files', {
    params: { query: { path: item.path } },
  })
  if (error) {
    toast.error(extractApiError(error, '删除失败'))
    return
  }
  toast.success(`已删除 ${item.name}`)
  await loadDir(currentPath.value)
}

async function bookmarkCurrentDir() {
  if (!currentPath.value) return
  const { error } = await apiClient.POST('/api/v1/files/bookmarks', {
    body: { path: currentPath.value },
  })
  if (error) {
    toast.error(extractApiError(error, '收藏失败'))
    return
  }
  toast.success('已添加到左侧目录收藏夹')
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
      toast.error(extractApiError(error, '保存 WebDAV 设置失败'))
      return
    }
    webdav.value = data
    toast.success(data.enabled ? '内置 WebDAV 已启用' : '内置 WebDAV 已关闭')
    webdavModalOpen.value = false
  } finally {
    savingWebDAV.value = false
  }
}

async function copyWebDAVUrl() {
  const ok = await copyToClipboard(webdavEndpoint.value)
  if (ok) {
    toast.success('已复制 WebDAV 挂载地址')
  } else {
    toast.info(`复制受限，请手动复制: ${webdavEndpoint.value}`)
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
      toast.error(extractApiError(error))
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
  if (!window.confirm(t('files.extractConfirm', { name: item.name }))) return
  const { data, error } = await apiClient.POST('/api/v1/files/extract', {
    body: {
      archive_path: item.path,
      dest_dir: currentPath.value,
    },
  })
  if (error || !data) {
    toast.error(extractApiError(error))
    return
  }
  toast.success(t('files.extractSuccess', { count: data.entry_count }))
  await loadDir(currentPath.value)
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

onMounted(() => {
  void loadRoots()
})
</script>
