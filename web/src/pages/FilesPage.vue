<template>
  <div
    :class="
      inAppModal
        ? 'flex-1 h-full min-h-0 flex flex-col relative'
        : 'md:flex-1 md:h-full md:min-h-0 md:flex md:flex-col relative'
    "
    @dragover.prevent="dragActive = true"
    @dragleave.self="dragActive = false"
    @drop.prevent="handleDropFiles"
  >
    <!-- 顶部标题栏居中筛选框（与 Agents / 应用商店保持完全一致） -->
    <AppHeaderPortal position="center">
      <div class="relative w-full max-w-md min-w-0">
        <Search class="w-3.5 h-3.5 text-zinc-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
        <input
          v-model="searchQuery"
          type="text"
          :placeholder="t('files.filterPlaceholder')"
          class="ui-input ui-input-sm !h-8 !pl-8 !pr-7 !rounded-full !text-xs w-full"
        />
        <button
          v-if="searchQuery"
          type="button"
          class="absolute right-2 top-1/2 -translate-y-1/2 p-0.5 rounded-full text-zinc-400 hover:text-white transition-colors cursor-pointer"
          :aria-label="t('common.clear')"
          @click="searchQuery = ''"
        >
          <X class="w-3.5 h-3.5" />
        </button>
      </div>
    </AppHeaderPortal>

    <!-- 拖拽上传高亮遮罩 -->
    <div
      v-if="dragActive"
      class="fixed inset-0 z-50 bg-sky-950/60 backdrop-blur-md flex items-center justify-center pointer-events-none"
    >
      <div class="fluent-popover rounded-3xl px-10 py-8 border-2 border-dashed border-sky-400 text-center space-y-2">
        <Upload class="w-10 h-10 text-sky-300 mx-auto" />
        <p class="text-lg font-semibold text-white">{{ t('files.dropTitle') }}</p>
        <p class="text-xs text-zinc-300 font-mono">{{ currentPath }}</p>
      </div>
    </div>

    <!-- Calm Studio 一体化工作台：左侧轻磨砂导航栏 + 右侧纯实心文件画布 -->
    <AppStudioShell :flush="inAppModal">
      <!-- 左侧导航：常用位置与收藏夹（无多余外框卡片） -->
      <template #sidebar>
        <div class="space-y-3 md:space-y-4">
          <div class="space-y-1.5 md:space-y-1">
            <div class="px-2 text-[10px] font-semibold uppercase tracking-wider text-zinc-500">
              {{ t('files.quickRoots') }}
            </div>
            <div class="flex md:flex-col gap-1 overflow-x-auto no-scrollbar">
              <button
                v-for="r in quickRoots"
                :key="r.path"
                type="button"
                class="studio-nav-item md:w-full flex items-center gap-2 px-2.5 py-1.5 md:py-2 text-xs text-left whitespace-nowrap shrink-0 cursor-pointer"
                :class="currentPath === r.path ? 'studio-nav-item-active' : ''"
                @click="loadDir(r.path)"
              >
                <Folder class="w-3.5 h-3.5 text-amber-400 shrink-0" />
                <span class="truncate">{{ r.name }}</span>
              </button>
            </div>
          </div>

          <div v-if="bookmarks.length > 0" class="space-y-1.5 md:space-y-1 pt-2.5 border-t studio-divider">
            <div class="px-2 text-[10px] font-semibold uppercase tracking-wider text-zinc-500">
              {{ t('files.bookmarks', { count: bookmarks.length }) }}
            </div>
            <div class="flex md:flex-col gap-1 overflow-x-auto no-scrollbar">
              <div
                v-for="bm in bookmarks"
                :key="bm.id"
                class="studio-nav-item group flex items-center justify-between gap-1.5 px-2.5 py-1.5 text-xs whitespace-nowrap shrink-0 cursor-pointer"
                :class="currentPath === bm.path ? 'studio-nav-item-active' : ''"
                @click="loadDir(bm.path)"
              >
                <div class="flex items-center gap-2 min-w-0">
                  <Star class="w-3.5 h-3.5 text-amber-400 shrink-0" />
                  <span class="truncate">{{ bm.name }}</span>
                </div>
                <button
                  type="button"
                  title="移除收藏"
                  class="opacity-70 md:opacity-0 md:group-hover:opacity-100 text-zinc-400 hover:text-rose-400 px-1 cursor-pointer"
                  @click.stop="removeBookmark(bm.id)"
                >
                  ✕
                </button>
              </div>
            </div>
          </div>
          <div v-else class="hidden md:block space-y-1 pt-2.5 border-t studio-divider">
            <div class="px-2 text-[10px] font-semibold uppercase tracking-wider text-zinc-500">
              {{ t('files.bookmarks', { count: 0 }) }}
            </div>
            <div class="px-2 py-1.5 text-[11px] text-zinc-500 leading-relaxed">
              {{ t('files.bookmarksEmpty') }}
            </div>
          </div>
        </div>
      </template>

      <!-- 单条精简工具栏 -->
      <template #toolbar>
        <div class="flex flex-wrap items-center justify-between gap-2.5">
          <div class="flex items-center gap-1.5 min-w-0 flex-1">
            <button
              v-if="returnContext"
              type="button"
              class="btn-soft btn-sm shrink-0"
              @click="handleReturnToSource"
            >
              <ArrowLeft class="w-3.5 h-3.5" />
              <span>{{ returnContext.label }}</span>
            </button>

            <button
              type="button"
              :disabled="!parentPath"
              :title="t('files.parentDir')"
              class="btn-secondary btn-icon-sm shrink-0"
              @click="parentPath && loadDir(parentPath)"
            >
              <ArrowUp class="w-3.5 h-3.5" />
            </button>

            <!-- 可点击面包屑路径栏 -->
            <div
              class="studio-subsurface flex items-center gap-1 overflow-x-auto rounded-lg px-2.5 py-1 text-xs font-mono text-zinc-300 flex-1 min-w-[160px] no-scrollbar"
            >
              <button
                v-for="(crumb, idx) in breadcrumbs"
                :key="crumb.path"
                type="button"
                class="inline-flex items-center gap-1 hover:text-sky-300 shrink-0 transition-colors cursor-pointer"
                @click="loadDir(crumb.path)"
              >
                <span v-if="idx > 0" class="text-zinc-500">/</span>
                <span :class="idx === breadcrumbs.length - 1 ? 'text-white font-semibold' : ''">
                  {{ crumb.label }}
                </span>
              </button>
            </div>
          </div>

          <div class="flex items-center gap-1.5 shrink-0">
            <div class="ui-segmented !p-0.5 !rounded-lg" role="group">
              <button
                type="button"
                :title="t('files.listView')"
                class="ui-tab !p-1.5 !rounded-md"
                :class="viewMode === 'list' ? 'ui-tab-active' : ''"
                @click="setViewMode('list')"
              >
                <List class="w-3.5 h-3.5" />
              </button>
              <button
                type="button"
                :title="t('files.gridView')"
                class="ui-tab !p-1.5 !rounded-md"
                :class="viewMode === 'grid' ? 'ui-tab-active' : ''"
                @click="setViewMode('grid')"
              >
                <LayoutGrid class="w-3.5 h-3.5" />
              </button>
            </div>

            <button
              type="button"
              :title="t('files.bookmark')"
              class="btn-secondary btn-icon-sm"
              @click="bookmarkCurrentDir"
            >
              <Star class="w-3.5 h-3.5 text-amber-400" />
            </button>

            <button
              type="button"
              :title="t('files.newFolder')"
              class="btn-secondary btn-sm"
              @click="promptMkdir"
            >
              <FolderPlus class="w-3.5 h-3.5" />
              <span class="hidden sm:inline">{{ t('files.newFolder') }}</span>
            </button>

            <button
              type="button"
              :class="webdav.enabled ? 'btn-soft btn-sm' : 'btn-secondary btn-sm'"
              @click="webdavModalOpen = true"
            >
              <Cloud class="w-3.5 h-3.5" :class="webdav.enabled ? 'text-emerald-400' : ''" />
              <span class="hidden sm:inline">WebDAV {{ webdav.enabled ? t('files.webdavOn') : '' }}</span>
            </button>

            <button
              type="button"
              class="btn-primary btn-sm"
              @click="fileInputRef?.click()"
            >
              <Upload class="w-3.5 h-3.5" />
              <span>{{ t('files.streamUpload') }}</span>
            </button>
            <input
              ref="fileInputRef"
              type="file"
              multiple
              class="hidden"
              @change="handleInputFiles"
            />
          </div>
        </div>
      </template>

      <!-- 批量操作与上传进度子栏 -->
      <template v-if="selectedCount > 0 || uploading" #subbar>
        <div class="px-3.5 sm:px-4 py-2 border-b studio-divider space-y-2">
          <div
            v-if="selectedCount > 0"
            class="rounded-lg bg-blue-500/10 border border-blue-400/25 px-3 py-2 flex flex-wrap items-center justify-between gap-2.5"
          >
            <div class="flex items-center gap-2 text-xs">
              <span class="keep-light-text px-2 py-0.5 rounded-full bg-blue-600 text-white font-semibold">
                {{ t('files.selectedCount', { count: selectedCount }) }}
              </span>
              <span v-if="selectedFileBytes > 0" class="text-zinc-300">
                {{ t('files.selectedSize', { size: formatBytes(selectedFileBytes) }) }}
              </span>
              <span class="text-zinc-500 hidden lg:inline">{{ t('files.shiftHint') }}</span>
            </div>

            <div class="flex flex-wrap items-center gap-1.5">
              <button
                type="button"
                :disabled="batchBusy"
                class="btn-primary btn-xs"
                @click="triggerBatchZipDownload"
              >
                <FileArchive class="w-3.5 h-3.5" />
                <span>{{ t('files.batchZip') }}</span>
              </button>

              <button
                type="button"
                :disabled="batchBusy"
                class="btn-secondary btn-xs"
                @click="openArchiveModal"
              >
                <PackagePlus class="w-3.5 h-3.5 text-amber-400" />
                <span>{{ t('files.batchArchive') }}</span>
              </button>

              <button
                type="button"
                :disabled="batchBusy"
                class="btn-secondary btn-xs"
                @click="openBatchDestModal('move')"
              >
                <FolderInput class="w-3.5 h-3.5 text-blue-400" />
                <span>{{ t('files.batchMove') }}</span>
              </button>

              <button
                type="button"
                :disabled="batchBusy"
                class="btn-secondary btn-xs"
                @click="openBatchDestModal('copy')"
              >
                <Copy class="w-3.5 h-3.5 text-emerald-400" />
                <span>{{ t('files.batchCopy') }}</span>
              </button>

              <button
                type="button"
                :disabled="batchBusy"
                class="btn-danger btn-xs"
                @click="runBatchDelete"
              >
                <Trash2 class="w-3.5 h-3.5" />
                <span>{{ t('files.batchDelete') }}</span>
              </button>

              <button
                type="button"
                class="btn-ghost btn-xs"
                @click="clearSelection"
              >
                {{ t('files.clearSelect') }}
              </button>
            </div>
          </div>

          <div v-if="uploading" class="space-y-1">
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
      </template>

      <!-- 主体内容区（纯实心静谧画布） -->
      <div v-if="errorMsg" class="p-6 text-sm text-rose-300">{{ errorMsg }}</div>
      <div v-else-if="loading && entries.length === 0" class="p-10 text-center text-sm text-zinc-400">
        {{ t('files.readingDir') }}
      </div>
      <div v-else-if="filteredEntries.length === 0" class="p-16 text-center space-y-2">
        <FolderOpen class="w-10 h-10 text-zinc-500 mx-auto" />
        <p class="text-sm text-zinc-400">{{ t('files.emptyDir') }}</p>
      </div>

      <!-- 网格视图 -->
      <div
        v-else-if="viewMode === 'grid'"
        class="p-4 grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 2xl:grid-cols-6 gap-3"
      >
        <div
          v-for="(item, idx) in filteredEntries"
          :key="item.path"
          class="group relative rounded-xl p-2.5 flex flex-col items-center text-center gap-2 cursor-pointer transition-colors"
          :class="
            selectedPaths.has(item.path)
              ? 'bg-blue-500/12 border border-blue-400/40'
              : 'studio-card hover:border-sky-400/35'
          "
          :title="item.name"
          @click="openEntry(item)"
        >
          <input
            type="checkbox"
            :checked="selectedPaths.has(item.path)"
            :aria-label="`选择 ${item.name}`"
            class="absolute top-2 left-2 rounded accent-sky-400 w-4 h-4 cursor-pointer z-10"
            :class="selectedPaths.has(item.path) ? '' : 'opacity-0 group-hover:opacity-100'"
            @click.stop="toggleRowSelection(item, idx, $event)"
          />
          <div class="absolute top-1.5 right-1.5 flex gap-0.5 opacity-90 sm:opacity-0 sm:group-hover:opacity-100 z-10" @click.stop>
            <a
              v-if="!item.is_dir"
              :href="rawUrl(item.path, true)"
              title="下载原文件"
              class="p-1 rounded-lg bg-black/60 hover:bg-black/80 text-zinc-300 hover:text-sky-300"
            >
              <Download class="w-3 h-3" />
            </a>
            <button
              type="button"
              title="重命名 / 移动"
              class="p-1 rounded-lg bg-black/60 hover:bg-black/80 text-zinc-300 hover:text-white"
              @click="promptRename(item)"
            >
              <Pencil class="w-3 h-3" />
            </button>
            <button
              type="button"
              title="删除"
              class="p-1 rounded-lg bg-black/60 hover:bg-rose-500/60 text-zinc-300 hover:text-rose-200"
              @click="removeEntry(item)"
            >
              <Trash2 class="w-3 h-3" />
            </button>
          </div>

          <div class="w-full aspect-square rounded-lg bg-black/20 flex items-center justify-center overflow-hidden">
            <img
              v-if="!item.is_dir && item.category === 'image'"
              :src="thumbUrl(item.path)"
              :alt="item.name"
              loading="lazy"
              class="w-full h-full object-cover"
            />
            <Folder v-else-if="item.is_dir" class="w-1/2 h-1/2 text-amber-400" />
            <Film v-else-if="item.category === 'video'" class="w-1/2 h-1/2 text-violet-400" />
            <Music v-else-if="item.category === 'audio'" class="w-1/2 h-1/2 text-emerald-400" />
            <FileCode v-else-if="item.category === 'text'" class="w-1/2 h-1/2 text-sky-400" />
            <FileArchive v-else-if="item.category === 'archive'" class="w-1/2 h-1/2 text-orange-400" />
            <FileText v-else class="w-1/2 h-1/2 text-zinc-400" />
          </div>

          <div class="w-full min-w-0 space-y-0.5">
            <div class="text-xs text-zinc-100 font-medium truncate">{{ item.name }}</div>
            <div class="text-[10px] text-zinc-500 truncate">
              {{ item.is_dir ? '文件夹' : formatBytes(item.size) }}
            </div>
          </div>
        </div>
      </div>

      <!-- 列表视图 -->
      <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead class="studio-table-head sticky top-0 z-10 text-zinc-400">
            <tr>
              <th class="py-2.5 pl-4 pr-2 w-10">
                <input
                  type="checkbox"
                  :checked="allVisibleSelected"
                  :indeterminate="someVisibleSelected && !allVisibleSelected"
                  aria-label="全选当前目录"
                  class="rounded accent-sky-400 w-4 h-4 cursor-pointer align-middle"
                  @change="toggleSelectAll"
                />
              </th>
              <th class="py-2.5 px-2 font-medium">{{ t('files.colName') }}</th>
              <th class="py-2.5 px-3 font-medium w-28">{{ t('files.colSize') }}</th>
              <th class="py-2.5 px-3 font-medium w-24 hidden md:table-cell">{{ t('files.colPerms') }}</th>
              <th class="py-2.5 px-3 font-medium w-44 hidden sm:table-cell">{{ t('files.colModTime') }}</th>
              <th class="py-2.5 pl-3 pr-4 font-medium text-right w-36">{{ t('files.colActions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="(item, idx) in filteredEntries"
              :key="item.path"
              class="group border-b studio-divider last:border-b-0 transition-colors cursor-pointer"
              :class="
                selectedPaths.has(item.path)
                  ? 'bg-blue-500/12'
                  : 'hover:bg-[var(--studio-row-hover)]'
              "
              @click="openEntry(item)"
            >
              <td class="py-2.5 pl-4 pr-2" @click.stop>
                <input
                  type="checkbox"
                  :checked="selectedPaths.has(item.path)"
                  :aria-label="`选择 ${item.name}`"
                  class="rounded accent-sky-400 w-4 h-4 cursor-pointer align-middle"
                  @click="toggleRowSelection(item, idx, $event)"
                />
              </td>
              <td class="py-2.5 px-2">
                <div class="flex items-center gap-2.5 min-w-0">
                  <Folder v-if="item.is_dir" class="w-4 h-4 text-amber-400 shrink-0" />
                  <ImageIcon v-else-if="item.category === 'image'" class="w-4 h-4 text-pink-400 shrink-0" />
                  <Film v-else-if="item.category === 'video'" class="w-4 h-4 text-violet-400 shrink-0" />
                  <Music v-else-if="item.category === 'audio'" class="w-4 h-4 text-emerald-400 shrink-0" />
                  <FileCode v-else-if="item.category === 'text'" class="w-4 h-4 text-sky-400 shrink-0" />
                  <FileArchive v-else-if="item.category === 'archive'" class="w-4 h-4 text-orange-400 shrink-0" />
                  <FileText v-else class="w-4 h-4 text-zinc-400 shrink-0" />

                  <span class="text-[13px] text-zinc-100 truncate font-medium">{{ item.name }}</span>
                  <span
                    v-if="item.is_symlink"
                    class="text-[10px] px-1.5 py-0.2 rounded bg-white/8 text-zinc-400"
                  >
                    软链
                  </span>
                </div>
              </td>
              <td class="py-2.5 px-3 text-zinc-400 font-mono whitespace-nowrap">
                {{ item.is_dir ? '—' : formatBytes(item.size) }}
              </td>
              <td class="py-2.5 px-3 font-mono text-zinc-500 hidden md:table-cell">
                {{ item.mode_octal }}
              </td>
              <td class="py-2.5 px-3 font-mono text-zinc-400 whitespace-nowrap hidden sm:table-cell">
                {{ formatTime(item.mod_time) }}
              </td>
              <td class="py-2.5 pl-3 pr-4 text-right whitespace-nowrap" @click.stop>
                <div class="inline-flex items-center gap-0.5 md:opacity-0 md:group-hover:opacity-100 transition-opacity">
                  <button
                    v-if="!item.is_dir && isExtractableArchive(item.name)"
                    type="button"
                    :title="t('files.extract')"
                    class="p-1.5 rounded-lg hover:bg-white/12 text-zinc-400 hover:text-amber-300 cursor-pointer"
                    @click="extractArchiveFile(item)"
                  >
                    <ArchiveRestore class="w-3.5 h-3.5" />
                  </button>
                  <a
                    v-if="!item.is_dir"
                    :href="rawUrl(item.path, true)"
                    title="下载原文件"
                    class="p-1.5 rounded-lg hover:bg-white/12 text-zinc-400 hover:text-sky-300"
                  >
                    <Download class="w-3.5 h-3.5" />
                  </a>
                  <button
                    type="button"
                    title="重命名 / 移动"
                    class="p-1.5 rounded-lg hover:bg-white/12 text-zinc-400 hover:text-white cursor-pointer"
                    @click="promptRename(item)"
                  >
                    <Pencil class="w-3.5 h-3.5" />
                  </button>
                  <button
                    type="button"
                    title="删除"
                    class="p-1.5 rounded-lg hover:bg-rose-500/20 text-zinc-400 hover:text-rose-300 cursor-pointer"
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

      <!-- 底部紧凑状态栏 -->
      <template #footer>
        <span>
          {{ filteredEntries.length }} 项 · {{ filteredEntries.filter((e) => e.is_dir).length }} 文件夹 · {{ filteredEntries.filter((e) => !e.is_dir).length }} 文件
        </span>
        <span class="font-mono truncate max-w-[55%]">{{ currentPath }}</span>
      </template>
    </AppStudioShell>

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
          class="fluent-acrylic w-full max-w-lg rounded-2xl p-6 space-y-4"
          @submit.prevent="confirmBatchTransfer"
        >
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">
              {{ batchModalMode === 'move' ? t('files.batchMoveTitle') : t('files.batchCopyTitle') }}
              <span class="text-xs font-normal ui-accent-text ml-1">({{ selectedCount }})</span>
            </h3>
            <button type="button" class="btn-ghost btn-icon-sm" @click="batchModalMode = null">
              ✕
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
          class="fluent-acrylic w-full max-w-4xl max-h-[88vh] rounded-2xl flex flex-col overflow-hidden"
        >
          <div class="flex items-center justify-between px-5 py-3.5 border-b border-white/10">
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
                @click="previewEntry = null"
              >
                ✕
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
          class="fluent-acrylic w-full max-w-md rounded-2xl p-6 space-y-4"
          @submit.prevent="saveWebDAV"
        >
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white flex items-center gap-2">
              <Cloud class="w-4 h-4 ui-accent-text" />
              <span>{{ t('files.webdavTitle') }}</span>
            </h3>
            <button type="button" class="btn-ghost btn-icon-sm" @click="webdavModalOpen = false">
              ✕
            </button>
          </div>

          <p class="text-xs text-zinc-400 leading-relaxed">
            {{ t('files.webdavDesc') }}
          </p>

          <label class="flex items-center gap-2.5 text-sm text-zinc-200 cursor-pointer">
            <input v-model="webdavForm.enabled" type="checkbox" class="rounded accent-blue-500 w-4 h-4" />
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
            class="rounded-xl bg-black/35 border border-white/8 p-3 text-xs space-y-1"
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
          class="fluent-acrylic w-full max-w-md rounded-2xl p-6 space-y-4"
          @submit.prevent="confirmCreateArchive"
        >
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">{{ t('files.archiveModalTitle') }}</h3>
            <button type="button" class="btn-ghost btn-icon-sm" @click="archiveModalOpen = false">✕</button>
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
  Download,
  FileArchive,
  FileCode,
  FileText,
  Film,
  Folder,
  FolderInput,
  FolderOpen,
  FolderPlus,
  Image as ImageIcon,
  LayoutGrid,
  List,
  Music,
  PackagePlus,
  Pencil,
  Search,
  Star,
  Trash2,
  Upload,
  X,
} from 'lucide-vue-next'
import AppHeaderPortal from '@/components/AppHeaderPortal.vue'
import AppStudioShell from '@/components/AppStudioShell.vue'
import PathInput from '@/components/PathInput.vue'
import { useAppHeader } from '@/composables/useAppHeader'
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

async function openFileTargetIfMatched(filePath?: string) {
  if (!filePath) return
  const normalizedTarget = filePath.replace(/\\/g, '/').replace(/\/+$/, '')
  const baseName = normalizedTarget.split('/').pop() || ''
  const matched =
    entries.value.find((e) => !e.is_dir && e.path.replace(/\\/g, '/') === normalizedTarget) ??
    entries.value.find((e) => !e.is_dir && baseName && e.name === baseName)
  if (matched) {
    await openEntry(matched)
  }
}

async function applyLaunchTarget(dir?: string, filePath?: string): Promise<boolean> {
  const cleanDir = dir?.trim()
  if (!cleanDir) return false
  await loadDir(cleanDir)
  if (filePath) {
    await openFileTargetIfMatched(filePath)
  }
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
  loading.value = true
  errorMsg.value = ''
  clearSelection()
  try {
    const { data, error } = await apiClient.GET('/api/v1/files/list', {
      params: { query: { path: dirPath } },
    })
    if (error || !data) {
      errorMsg.value = extractApiError(error, '无法读取目录')
      return
    }
    currentPath.value = data.path
    portal.lastOpenedFilesDir = data.path
    parentPath.value = data.parent
    entries.value = data.entries ?? []
    searchQuery.value = ''
  } finally {
    loading.value = false
  }
}

async function openEntry(item: FileEntry) {
  if (item.is_dir) {
    await loadDir(item.path)
    return
  }
  if (item.category === 'text') {
    const { data, error } = await apiClient.GET('/api/v1/files/text', {
      params: { query: { path: item.path } },
    })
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

useAppHeader({ refresh: { handler: () => loadDir(currentPath.value), loading } })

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
