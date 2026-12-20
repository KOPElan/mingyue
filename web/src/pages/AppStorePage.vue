<template>
  <div class="space-y-4">
    <!-- 顶部标题栏居中搜索框 + 右侧商店管理按钮 -->
    <AppHeaderPortal position="center">
      <div class="relative w-full max-w-md min-w-0">
        <Search class="w-3.5 h-3.5 text-zinc-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
        <input
          ref="searchInputRef"
          v-model="searchQuery"
          type="text"
          :placeholder="t('store.searchPlaceholder')"
          class="ui-input ui-input-sm !h-8 !pl-8 !pr-7 !rounded-full !text-xs w-full"
          @input="debouncedLoadApps"
        />
        <button
          v-if="searchQuery"
          type="button"
          class="absolute right-1.5 top-1/2 -translate-y-1/2 w-5 h-5 rounded-full flex items-center justify-center text-zinc-400 hover:text-white hover:bg-white/10 transition-colors cursor-pointer"
          :title="t('store.clearSearch')"
          :aria-label="t('store.clearSearch')"
          @click="clearSearch"
        >
          <X class="w-3 h-3" />
        </button>
        <kbd
          v-else
          class="hidden md:inline-flex items-center justify-center absolute right-2 top-1/2 -translate-y-1/2 min-w-[18px] h-4 px-1 rounded text-[10px] font-mono text-zinc-400 bg-white/8 border border-white/10 pointer-events-none"
        >
          /
        </kbd>
      </div>
    </AppHeaderPortal>

    <AppHeaderPortal>
      <button
        type="button"
        class="btn-secondary btn-icon-sm shrink-0"
        :title="t('store.sourcesBtn')"
        :aria-label="t('store.sourcesBtn')"
        @click="router.push('/system/store')"
      >
        <Settings2 class="w-4 h-4" />
      </button>
    </AppHeaderPortal>

    <!-- 来源切换 + 分类筛选模块 -->
    <section
      v-if="enabledSources.length > 0 || orderedCategories.length > 0"
      class="fluent-acrylic rounded-2xl p-3.5 sm:p-4 space-y-2.5"
    >
      <div class="flex flex-col gap-2.5">
        <div
          v-if="enabledSources.length > 0"
          class="flex items-center gap-1.5 overflow-x-auto no-scrollbar py-0.5"
        >
          <span class="text-[11px] text-zinc-400 shrink-0 mr-1">{{ t('store.sourceLabel') }}</span>
          <button
            type="button"
            class="ui-pill !py-1 !px-3 !text-xs whitespace-nowrap shrink-0 gap-1.5"
            :class="sourceFilter === '' ? 'ui-pill-active' : ''"
            @click="selectSource('')"
          >
            <span>{{ t('store.allSources') }}</span>
            <span class="text-[10px] font-mono tabular-nums opacity-70">{{ allSourcesCount }}</span>
          </button>
          <button
            v-for="s in enabledSources"
            :key="s.id"
            type="button"
            class="ui-pill !py-1 !px-3 !text-xs whitespace-nowrap shrink-0 gap-1.5"
            :class="sourceFilter === s.id ? 'ui-pill-active' : ''"
            @click="selectSource(s.id)"
          >
            <span
              class="w-1.5 h-1.5 rounded-full shrink-0"
              :class="sourceFilter === s.id ? 'bg-white/90' : adapterDotClass(s.adapter)"
            />
            <span>{{ s.name }}</span>
            <span class="text-[10px] font-mono tabular-nums opacity-70">{{ s.app_count }}</span>
          </button>
        </div>

        <div
          v-if="orderedCategories.length > 0"
          ref="categoryBarRef"
          class="relative flex items-center gap-1.5 py-0.5 min-w-0"
          :class="enabledSources.length > 0 ? 'border-t border-white/6 pt-2.5' : ''"
        >
          <span ref="categoryLabelRef" class="text-[11px] text-zinc-400 shrink-0 mr-1 whitespace-nowrap">
            {{ t('store.categoryLabel') }}
          </span>
          <button
            ref="allCategoryBtnRef"
            type="button"
            class="ui-pill !py-1 !px-3 !text-xs whitespace-nowrap shrink-0 gap-1"
            :class="activeCategory === 'ALL' ? 'ui-pill-active' : ''"
            @click="selectCategory('ALL')"
          >
            <span>{{ t('store.allLabel') }}</span>
            <span class="text-[10px] font-mono tabular-nums opacity-70">{{ allCategoryCount }}</span>
          </button>
          <button
            v-for="cat in visibleCategories"
            :key="cat"
            type="button"
            class="ui-pill !py-1 !px-3 !text-xs whitespace-nowrap shrink-0 gap-1"
            :class="activeCategory === cat ? 'ui-pill-active' : ''"
            @click="selectCategory(cat)"
          >
            <span>{{ categoryLabel(cat) }}</span>
            <span class="text-[10px] font-mono tabular-nums opacity-70">{{ categoryCounts[cat] ?? 0 }}</span>
          </button>

          <!-- 超出宽度的分类折叠下拉 -->
          <div v-if="overflowCategories.length > 0" ref="moreDropdownRef" class="relative shrink-0">
            <button
              type="button"
              class="ui-pill !py-1 !px-2.5 !text-xs whitespace-nowrap gap-1"
              :class="moreMenuOpen ? 'bg-white/15 border-white/25 text-white' : ''"
              :aria-expanded="moreMenuOpen"
              @click="moreMenuOpen = !moreMenuOpen"
            >
              <span>{{ t('store.moreCategories', { count: overflowCategories.length }) }}</span>
              <ChevronDown
                class="w-3.5 h-3.5 transition-transform duration-150"
                :class="moreMenuOpen ? 'rotate-180' : ''"
              />
            </button>

            <Transition
              enter-active-class="transition duration-150 ease-out"
              enter-from-class="opacity-0 scale-95 -translate-y-1"
              enter-to-class="opacity-100 scale-100 translate-y-0"
              leave-active-class="transition duration-100 ease-in"
              leave-from-class="opacity-100 scale-100 translate-y-0"
              leave-to-class="opacity-0 scale-95 -translate-y-1"
            >
              <div
                v-if="moreMenuOpen"
                class="fluent-popover absolute right-0 top-full mt-2 z-40 min-w-[200px] max-w-[min(280px,calc(100vw-2rem))] max-h-72 overflow-y-auto rounded-xl p-1.5 shadow-xl space-y-0.5"
              >
                <button
                  v-for="cat in overflowCategories"
                  :key="cat"
                  type="button"
                  class="w-full flex items-center justify-between gap-3 px-2.5 py-1.5 rounded-lg text-xs text-left transition-colors cursor-pointer"
                  :class="activeCategory === cat
                    ? 'bg-sky-500/20 text-sky-200 font-medium'
                    : 'text-zinc-200 hover:bg-white/10 hover:text-white'"
                  @click="selectOverflowCategory(cat)"
                >
                  <span class="truncate">{{ categoryLabel(cat) }}</span>
                  <span class="text-[10px] font-mono tabular-nums opacity-70 shrink-0">{{ categoryCounts[cat] ?? 0 }}</span>
                </button>
              </div>
            </Transition>
          </div>

          <!-- 隐藏测量行：用于精确计算每个分类胶囊宽度 -->
          <div
            ref="categoryMeasureRef"
            aria-hidden="true"
            class="absolute left-0 top-0 invisible pointer-events-none flex items-center gap-1.5 whitespace-nowrap overflow-hidden max-w-full"
          >
            <button
              v-for="cat in orderedCategories"
              :key="`m-${cat}`"
              type="button"
              tabindex="-1"
              class="ui-pill !py-1 !px-3 !text-xs whitespace-nowrap shrink-0 gap-1"
            >
              <span>{{ categoryLabel(cat) }}</span>
              <span class="text-[10px] font-mono tabular-nums opacity-70">{{ categoryCounts[cat] ?? 0 }}</span>
            </button>
            <button
              ref="moreBtnMeasureRef"
              type="button"
              tabindex="-1"
              class="ui-pill !py-1 !px-2.5 !text-xs whitespace-nowrap shrink-0 gap-1"
            >
              <span>{{ t('store.moreCategories', { count: orderedCategories.length }) }}</span>
              <ChevronDown class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- 应用网格 -->
    <section v-if="apps.length === 0" class="fluent-acrylic rounded-2xl p-12 text-center space-y-3">
      <ShoppingBag class="w-10 h-10 text-zinc-500 mx-auto" />
      <p class="text-sm text-zinc-400 max-w-md mx-auto leading-relaxed">
        {{ hasAnyCachedApps ? t('store.noMatch') : t('store.emptyHint') }}
      </p>
      <button v-if="!hasAnyCachedApps" type="button" :disabled="syncing" class="btn-primary btn-sm" @click="syncAllSources">
        <RefreshCw class="w-3.5 h-3.5" :class="syncing ? 'animate-spin' : ''" />
        <span>{{ syncing ? t('store.syncing') : t('store.syncBtn') }}</span>
      </button>
    </section>

    <section v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3.5">
      <div
        v-for="item in apps"
        :key="item.id"
        class="fluent-card rounded-2xl p-4 flex flex-col justify-between gap-3 hover:border-sky-400/35 transition-colors cursor-pointer"
        @click="openDetail(item)"
      >
        <div class="flex items-start gap-3.5 min-w-0">
          <div class="w-12 h-12 rounded-[22.5%] bg-white/95 p-1.5 flex items-center justify-center shrink-0 shadow-md overflow-hidden">
            <img
              v-if="item.icon_url && !brokenIcons.has(item.id)"
              :src="item.icon_url"
              :alt="displayTitle(item)"
              class="w-full h-full object-contain"
              loading="lazy"
              @error="markIconBroken(item.id)"
            />
            <Box v-else class="w-6 h-6 text-slate-500" />
          </div>

          <div class="min-w-0 flex-1 space-y-1">
            <div class="flex items-center justify-between gap-2">
              <h3 class="text-sm font-semibold text-white truncate">{{ displayTitle(item) }}</h3>
              <span v-if="item.version" class="text-[10px] font-mono text-zinc-400 shrink-0">{{ item.version }}</span>
            </div>
            <p class="text-xs text-zinc-400 line-clamp-2 leading-relaxed">
              {{ displayTagline(item) || categoryLabel(item.category) }}
            </p>
          </div>
        </div>

        <div class="flex items-center justify-between gap-2 pt-1 border-t border-white/6">
          <div class="flex items-center gap-1.5 min-w-0">
            <span class="px-2 py-0.5 rounded-full text-[10px] bg-white/8 text-zinc-300 truncate">{{ categoryLabel(item.category) }}</span>
            <span
              class="px-1.5 py-0.5 rounded-full text-[10px] font-mono uppercase shrink-0"
              :class="adapterBadgeClass(item.source_adapter)"
            >
              {{ item.source_adapter || 'native' }}
            </span>
          </div>
          <button
            type="button"
            class="btn-soft btn-xs shrink-0"
            @click.stop="openDetail(item, 'install')"
          >
            {{ t('store.installBtn') }}
          </button>
        </div>
      </div>
    </section>

    <!-- 分页栏 -->
    <section
      v-if="totalApps > 0"
      ref="paginationAnchorRef"
      class="flex flex-wrap items-center justify-between gap-3 pt-2 pb-1 px-1 text-xs text-zinc-400"
    >
      <div class="flex items-center gap-3">
        <span class="tabular-nums">{{ t('store.resultCount', { count: totalApps }) }}</span>
        <select
          v-model.number="pageSize"
          class="ui-select !py-1 !px-2.5 !text-xs !w-auto !rounded-lg"
          @change="onPageSizeChange"
        >
          <option v-for="sz in pageSizeOptions" :key="sz" :value="sz">
            {{ t('store.perPage', { count: sz }) }}
          </option>
        </select>
      </div>

      <div v-if="totalPages > 1" class="flex items-center gap-1">
        <button
          type="button"
          class="ui-pill !py-1 !px-2.5 !text-xs disabled:opacity-40 disabled:cursor-not-allowed"
          :disabled="currentPage <= 1"
          @click="goToPage(currentPage - 1)"
        >
          <ChevronLeft class="w-3.5 h-3.5" />
          <span class="hidden sm:inline">{{ t('store.prevPage') }}</span>
        </button>

        <template v-for="(p, idx) in paginationItems" :key="`${p}-${idx}`">
          <span v-if="p === '...'" class="px-1.5 text-zinc-500 select-none">…</span>
          <button
            v-else
            type="button"
            class="ui-pill !py-1 !min-w-[28px] !px-2 !text-xs tabular-nums"
            :class="currentPage === p ? 'ui-pill-active' : ''"
            @click="goToPage(p)"
          >
            {{ p }}
          </button>
        </template>

        <button
          type="button"
          class="ui-pill !py-1 !px-2.5 !text-xs disabled:opacity-40 disabled:cursor-not-allowed"
          :disabled="currentPage >= totalPages"
          @click="goToPage(currentPage + 1)"
        >
          <span class="hidden sm:inline">{{ t('store.nextPage') }}</span>
          <ChevronRight class="w-3.5 h-3.5" />
        </button>
      </div>
    </section>

    <!-- 应用详情与安装向导弹窗 -->
    <Teleport to="body">
      <div
        v-if="detailOpen && selectedDetail"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="detailOpen = false"
      >
        <div
          class="fluent-popover w-full max-h-[90dvh] flex flex-col overflow-hidden rounded-2xl transition-[max-width] duration-200"
          :class="detailStep === 'info' ? 'max-w-4xl' : 'max-w-2xl'"
        >
          <!-- 固定顶部：应用信息 + 操作按钮（不随内容滚动） -->
          <div class="relative shrink-0 flex items-center justify-between gap-4 pl-6 sm:pl-7 pr-14 sm:pr-16 pt-5 sm:pt-6 pb-4 border-b border-white/10">
            <button
              type="button"
              class="btn-ghost btn-icon-sm absolute top-3 right-3"
              :aria-label="t('common.close')"
              @click="detailOpen = false"
            >
              <X class="w-4 h-4" />
            </button>

            <div class="flex items-center gap-4 min-w-0">
              <div
                class="rounded-[22.5%] bg-white/95 p-2 flex items-center justify-center shrink-0 shadow-md"
                :class="detailStep === 'info' ? 'w-16 h-16' : 'w-12 h-12'"
              >
                <img
                  v-if="selectedDetail.icon_url && !brokenIcons.has(selectedDetail.id)"
                  :src="selectedDetail.icon_url"
                  class="w-full h-full object-contain"
                />
                <Box v-else class="w-7 h-7 text-slate-500" />
              </div>
              <div class="min-w-0">
                <h3
                  class="font-semibold text-white truncate"
                  :class="detailStep === 'info' ? 'text-xl' : 'text-lg'"
                >
                  {{ displayTitle(selectedDetail) }}
                </h3>
                <p class="text-xs sm:text-sm text-zinc-400 mt-0.5 line-clamp-2">
                  {{ displayTagline(selectedDetail) }}
                </p>
              </div>
            </div>

            <button
              v-if="detailStep === 'info'"
              type="button"
              class="btn-primary btn-sm !rounded-full px-5 shrink-0"
              @click="detailStep = 'install'"
            >
              {{ t('store.installBtn') }}
            </button>
          </div>

          <!-- 第一步：可滚动应用详情（元数据、截屏、简介） -->
          <div v-if="detailStep === 'info'" class="flex-1 min-h-0 overflow-y-auto px-6 sm:px-7 py-5 space-y-5">
            <div class="flex flex-wrap items-center gap-2 text-xs text-zinc-300">
              <span v-if="selectedDetail.category" class="px-2.5 py-0.5 rounded-full bg-white/8">
                {{ categoryLabel(selectedDetail.category) }}
              </span>
              <span v-if="selectedDetail.version" class="px-2.5 py-0.5 rounded-full bg-white/8 font-mono">
                {{ t('store.detailVersion') }}: {{ selectedDetail.version }}
              </span>
              <span v-if="selectedDetail.developer" class="px-2.5 py-0.5 rounded-full bg-white/8">
                {{ t('store.detailDeveloper') }}: {{ selectedDetail.developer }}
              </span>
              <span v-if="(selectedDetail.architectures ?? []).length > 0" class="px-2.5 py-0.5 rounded-full bg-white/8 font-mono">
                {{ t('store.detailArch') }}: {{ (selectedDetail.architectures ?? []).join(', ') }}
              </span>
              <span
                class="px-2.5 py-0.5 rounded-full font-mono uppercase text-[11px]"
                :class="adapterBadgeClass(selectedDetail.source_adapter)"
              >
                {{ selectedDetail.source_name || selectedDetail.source_adapter || 'native' }}
              </span>
            </div>

            <!-- 截图预览 -->
            <div v-if="(selectedDetail.screenshots ?? []).length > 0" class="flex gap-3 overflow-x-auto pb-1">
              <img
                v-for="(shot, i) in selectedDetail.screenshots"
                :key="i"
                :src="shot"
                class="h-56 sm:h-64 rounded-xl border border-white/10 hover:border-sky-400/50 object-cover shrink-0 bg-black/20 cursor-zoom-in transition-colors"
                loading="lazy"
                @click="openLightbox(i)"
              />
            </div>

            <!-- 应用简介 -->
            <div v-if="displayDescription(selectedDetail)" class="rounded-xl bg-white/5 border border-white/8 p-4">
              <p class="text-sm text-zinc-200 leading-relaxed whitespace-pre-line">
                {{ displayDescription(selectedDetail) }}
              </p>
            </div>
          </div>

          <!-- 第二步：安装向导（可滚动部署参数 + 固定底部操作栏） -->
          <template v-else>
            <div class="flex-1 min-h-0 overflow-y-auto px-6 sm:px-7 py-5 space-y-5">
              <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
                <div>
                  <label class="block text-[11px] text-zinc-400 mb-1">{{ t('store.detailStackName') }}</label>
                  <input v-model="installForm.app_id" class="ui-input ui-input-sm font-mono" />
                </div>
                <div>
                  <label class="block text-[11px] text-zinc-400 mb-1">{{ t('store.detailHostPort') }}</label>
                  <input v-model="installForm.host_port" class="ui-input ui-input-sm font-mono" placeholder="auto" />
                </div>
                <div>
                  <label class="flex items-center justify-between text-[11px] text-zinc-400 mb-1">
                    <span>{{ t('store.detailDataRoot') }}</span>
                    <button
                      type="button"
                      class="text-[11px] text-sky-300 hover:underline cursor-pointer"
                      @click="goToAppSettings"
                    >
                      去设置修改
                    </button>
                  </label>
                  <input
                    :value="installForm.data_root"
                    readonly
                    disabled
                    class="ui-input ui-input-sm font-mono opacity-75 cursor-not-allowed"
                  />
                </div>
              </div>

              <!-- 应用自定义配置项（来自 app.json fields） -->
              <div
                v-if="(selectedDetail.fields ?? []).length > 0"
                class="rounded-xl bg-white/5 border border-white/8 p-4 space-y-3"
              >
                <div class="text-xs font-medium text-white">应用配置项</div>
                <div class="grid grid-cols-1 gap-3">
                  <div v-for="field in selectedDetail.fields" :key="field.key">
                    <label class="block text-[11px] text-zinc-300 mb-1">
                      <span>{{ pickLocalizedText(field.label, field.key) }}</span>
                      <span v-if="field.required" class="text-rose-400 ml-0.5">*</span>
                      <span class="ml-1.5 font-mono text-[10px] text-zinc-500">{{ field.key }}</span>
                    </label>
                    <input
                      v-model="fieldValues[field.key]"
                      :type="field.type === 'password' ? 'password' : field.type === 'number' ? 'number' : 'text'"
                      :placeholder="field.placeholder || field.default || ''"
                      :required="field.required"
                      class="ui-input ui-input-sm"
                      :class="field.type === 'path' ? 'font-mono' : ''"
                    />
                    <p
                      v-if="field.description && pickLocalizedText(field.description, '')"
                      class="text-[11px] text-zinc-400 mt-1"
                    >
                      {{ pickLocalizedText(field.description, '') }}
                    </p>
                  </div>
                </div>
              </div>

              <div class="flex flex-wrap items-center gap-5 text-xs text-zinc-300">
                <label class="inline-flex items-center gap-2 cursor-pointer">
                  <input v-model="installForm.add_to_home" type="checkbox" class="rounded accent-sky-400 w-4 h-4" />
                  <span>{{ t('store.detailAddHome') }}</span>
                </label>
                <label class="inline-flex items-center gap-2 cursor-pointer">
                  <input v-model="installForm.add_to_dock" type="checkbox" class="rounded accent-sky-400 w-4 h-4" />
                  <span>{{ t('store.detailAddDock') }}</span>
                </label>
              </div>

              <!-- 可折叠 Compose YAML 微调 -->
              <div>
                <button
                  type="button"
                  class="text-xs text-sky-300 hover:underline cursor-pointer"
                  @click="showComposeEditor = !showComposeEditor"
                >
                  {{ t('store.detailComposePreview') }}
                </button>
                <textarea
                  v-if="showComposeEditor"
                  v-model="installForm.compose_yaml"
                  rows="12"
                  class="mt-2 w-full rounded-xl bg-[#090c14] border border-white/10 p-3 font-mono text-[11px] text-sky-200 focus:outline-none focus:border-sky-400/50"
                />
              </div>

              <div
                v-if="!dockerEnabled"
                class="rounded-xl bg-amber-500/12 border border-amber-400/25 px-3.5 py-2.5 text-xs text-amber-200"
              >
                {{ t('store.dockerLockedHint') }}
                <code class="font-mono text-amber-100 ml-1">sudo mingyue feature enable docker</code>
              </div>
            </div>

            <div class="shrink-0 flex items-center justify-between gap-2.5 px-6 sm:px-7 py-4 border-t border-white/10">
              <button type="button" class="btn-secondary btn-sm" @click="detailStep = 'info'">
                <ArrowLeft class="w-3.5 h-3.5" />
                <span>{{ t('common.back') }}</span>
              </button>
              <div class="flex items-center gap-2.5">
                <button type="button" class="btn-ghost btn-sm" @click="detailOpen = false">
                  {{ t('common.cancel') }}
                </button>
                <button
                  type="button"
                  :disabled="deploying || !dockerEnabled || missingRequiredFields"
                  class="btn-primary btn-sm px-5"
                  @click="deploySelectedApp"
                >
                  {{ deploying ? t('store.deploying') : t('store.deployBtn') }}
                </button>
              </div>
            </div>
          </template>
        </div>
      </div>
    </Teleport>

    <!-- 截图大图预览灯箱 -->
    <Teleport to="body">
      <Transition
        enter-active-class="transition duration-150 ease-out"
        enter-from-class="opacity-0"
        enter-to-class="opacity-100"
        leave-active-class="transition duration-100 ease-in"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0"
      >
        <div
          v-if="lightboxIndex !== null && lightboxScreenshots.length > 0"
          class="fixed inset-0 z-[60] flex items-center justify-center bg-black/85 backdrop-blur-sm p-4 sm:p-8"
          @click.self="closeLightbox"
        >
          <button
            type="button"
            class="fixed top-4 right-4 w-10 h-10 rounded-full bg-white/10 hover:bg-white/20 text-white flex items-center justify-center transition-colors cursor-pointer"
            :aria-label="t('common.close')"
            @click="closeLightbox"
          >
            <X class="w-5 h-5" />
          </button>

          <button
            v-if="lightboxScreenshots.length > 1"
            type="button"
            class="fixed left-4 top-1/2 -translate-y-1/2 w-10 h-10 rounded-full bg-white/10 hover:bg-white/20 text-white flex items-center justify-center transition-colors cursor-pointer"
            @click="stepLightbox(-1)"
          >
            <ChevronLeft class="w-5 h-5" />
          </button>

          <img
            :src="lightboxScreenshots[lightboxIndex]"
            class="max-w-[92vw] max-h-[86dvh] object-contain rounded-xl shadow-2xl select-none"
          />

          <button
            v-if="lightboxScreenshots.length > 1"
            type="button"
            class="fixed right-4 top-1/2 -translate-y-1/2 w-10 h-10 rounded-full bg-white/10 hover:bg-white/20 text-white flex items-center justify-center transition-colors cursor-pointer"
            @click="stepLightbox(1)"
          >
            <ChevronRight class="w-5 h-5" />
          </button>

          <div
            v-if="lightboxScreenshots.length > 1"
            class="fixed bottom-4 left-1/2 -translate-x-1/2 px-3 py-1 rounded-full bg-black/60 border border-white/10 text-xs font-mono tabular-nums text-white/90"
          >
            {{ lightboxIndex + 1 }} / {{ lightboxScreenshots.length }}
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { ArrowLeft, Box, ChevronDown, ChevronLeft, ChevronRight, RefreshCw, Search, Settings2, ShoppingBag, X } from 'lucide-vue-next'
import { useRoute, useRouter } from 'vue-router'
import { apiClient, extractApiError } from '@/api/client'
import AppHeaderPortal from '@/components/AppHeaderPortal.vue'
import { useAppHeader } from '@/composables/useAppHeader'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const portal = usePortalStore()
const telemetry = useTelemetryStore()
const toast = useToastStore()

interface StoreSource {
  id: string
  name: string
  adapter?: string
  repo_url?: string
  branch?: string
  enabled: boolean
  built_in: boolean
  app_count: number
  last_synced_at?: string
  syncing: boolean
  last_error?: string
}

interface CategoryDef {
  id: string
  label?: Record<string, string>
}

interface ConfigField {
  key: string
  type: string
  label?: Record<string, string>
  description?: Record<string, string>
  default?: string
  placeholder?: string
  required?: boolean
}

interface StoreApp {
  id: string
  source_id: string
  source_name: string
  source_adapter?: string
  slug: string
  app_id: string
  title: string
  title_zh?: string
  tagline: string
  tagline_zh?: string
  description?: string
  description_zh?: string
  category: string
  icon_url?: string
  thumbnail_url?: string
  screenshots?: string[]
  architectures?: string[]
  developer?: string
  author?: string
  version?: string
  scheme: string
  port_map?: string
  index_path: string
  fields?: ConfigField[]
}

interface StoreAppDetail extends StoreApp {
  compose_yaml: string
}

const sources = ref<StoreSource[]>([])
const apps = ref<StoreApp[]>([])
const categories = ref<string[]>([])
const categoriesMeta = ref<CategoryDef[]>([])
const orderedCategories = ref<string[]>([])
const categoryCounts = ref<Record<string, number>>({})
const allCategoryCount = ref(0)
const visibleCatCount = ref(999)
const moreMenuOpen = ref(false)
const categoryBarRef = ref<HTMLElement | null>(null)
const categoryLabelRef = ref<HTMLElement | null>(null)
const allCategoryBtnRef = ref<HTMLElement | null>(null)
const categoryMeasureRef = ref<HTMLElement | null>(null)
const moreBtnMeasureRef = ref<HTMLElement | null>(null)
const moreDropdownRef = ref<HTMLElement | null>(null)
const totalApps = ref(0)
const pageSizeOptions = [12, 24, 48] as const
const pageSize = ref(24)
const currentPage = ref(1)
const paginationAnchorRef = ref<HTMLElement | null>(null)
const syncing = ref(false)
useAppHeader({
  refresh: {
    handler: () => syncAllSources(),
    label: computed(() => (syncing.value ? t('store.syncing') : t('store.syncBtn'))),
    loading: syncing,
  },
})
const searchQuery = ref('')
const activeCategory = ref('ALL')
const sourceFilter = ref('')
const brokenIcons = ref<Set<string>>(new Set())
const searchInputRef = ref<HTMLInputElement | null>(null)

const detailOpen = ref(false)
const detailStep = ref<'info' | 'install'>('info')
const selectedDetail = ref<StoreAppDetail | null>(null)
const lightboxIndex = ref<number | null>(null)
const lightboxScreenshots = computed(() => selectedDetail.value?.screenshots ?? [])
const showComposeEditor = ref(false)
const deploying = ref(false)
const installForm = reactive({
  app_id: '',
  host_port: '',
  data_root: '/srv/mingyue/apps',
  compose_yaml: '',
  add_to_home: true,
  add_to_dock: false,
})
const fieldValues = reactive<Record<string, string>>({})

const missingRequiredFields = computed(() => {
  const fields = selectedDetail.value?.fields ?? []
  return fields.some((f) => f.required && !(fieldValues[f.key] ?? '').trim())
})

let debounceTimer: ReturnType<typeof setTimeout> | null = null
let pollTimer: ReturnType<typeof setInterval> | null = null
let categoryResizeObserver: ResizeObserver | null = null

const visibleCategories = computed(() => orderedCategories.value.slice(0, visibleCatCount.value))
const overflowCategories = computed(() => orderedCategories.value.slice(visibleCatCount.value))

const dockerEnabled = computed(() =>
  telemetry.features.some((f) => f.id === 'docker' && f.enabled),
)

const enabledSources = computed(() => sources.value.filter((s) => s.enabled))
const hasAnyCachedApps = computed(() => enabledSources.value.some((s) => s.app_count > 0))
const allSourcesCount = computed(() =>
  enabledSources.value.reduce((sum, s) => sum + (s.app_count || 0), 0),
)
const totalPages = computed(() => Math.max(1, Math.ceil(totalApps.value / pageSize.value)))
const paginationItems = computed<(number | '...')[]>(() => {
  const total = totalPages.value
  const cur = currentPage.value
  if (total <= 7) {
    return Array.from({ length: total }, (_, i) => i + 1)
  }
  const items: (number | '...')[] = [1]
  if (cur > 3) items.push('...')
  const start = Math.max(2, cur - 1)
  const end = Math.min(total - 1, cur + 1)
  for (let i = start; i <= end; i++) {
    items.push(i)
  }
  if (cur < total - 2) items.push('...')
  items.push(total)
  return items
})

function pickLocalizedText(map: Record<string, string> | undefined, fallback: string): string {
  if (!map) return fallback
  const loc = locale.value.toLowerCase()
  if (loc === 'zh-cn' && map.zh_cn) return map.zh_cn
  if (loc === 'zh-tw' && map.zh_tw) return map.zh_tw
  if (loc.startsWith('zh') && map.zh_cn) return map.zh_cn
  return map.en_us || map.zh_cn || map.zh_tw || fallback
}

function categoryLabel(id: string): string {
  const meta = categoriesMeta.value.find((c) => c.id === id)
  return pickLocalizedText(meta?.label, id)
}

function initFieldValues(fields?: ConfigField[]) {
  for (const k of Object.keys(fieldValues)) {
    delete fieldValues[k]
  }
  for (const f of fields ?? []) {
    fieldValues[f.key] = f.default ?? ''
  }
}

function displayTitle(item: StoreApp): string {
  if (locale.value.startsWith('zh') && item.title_zh) return item.title_zh
  return item.title
}

function displayTagline(item: StoreApp): string {
  if (locale.value.startsWith('zh') && item.tagline_zh) return item.tagline_zh
  return item.tagline
}

function displayDescription(item: StoreApp): string {
  if (locale.value.startsWith('zh') && item.description_zh) return item.description_zh
  return item.description ?? ''
}

function markIconBroken(id: string) {
  const next = new Set(brokenIcons.value)
  next.add(id)
  brokenIcons.value = next
}

async function loadSources() {
  const { data } = await apiClient.GET('/api/v1/appstore/sources')
  if (!data) return
  const wasSyncing = syncing.value
  sources.value = (data.sources ?? []) as StoreSource[]
  if (sourceFilter.value && !sources.value.some((s) => s.id === sourceFilter.value && s.enabled)) {
    sourceFilter.value = ''
    currentPage.value = 1
  }
  syncing.value = Boolean(data.syncing)
  if (syncing.value) {
    startPolling()
  } else {
    stopPolling()
    if (wasSyncing) {
      await loadApps()
      toast.success(t('store.syncDone'))
    }
  }
}

function syncOrderedCategories(nextCats: string[], resetOrder = false) {
  if (resetOrder || orderedCategories.value.length === 0) {
    orderedCategories.value = [...nextCats]
    return
  }
  const nextSet = new Set(nextCats)
  const kept = orderedCategories.value.filter((c) => nextSet.has(c))
  const keptSet = new Set(kept)
  const added = nextCats.filter((c) => !keptSet.has(c))
  orderedCategories.value = [...kept, ...added]
}

function recomputeCategoryOverflow() {
  const bar = categoryBarRef.value
  const measure = categoryMeasureRef.value
  const cats = orderedCategories.value
  if (!bar || !measure || cats.length === 0) {
    visibleCatCount.value = cats.length
    return
  }
  const gap = 6 // gap-1.5
  const barWidth = bar.clientWidth
  if (barWidth <= 0) {
    visibleCatCount.value = cats.length
    return
  }
  const labelW = (categoryLabelRef.value?.offsetWidth ?? 0) + 4 // mr-1
  const allBtnW = allCategoryBtnRef.value?.offsetWidth ?? 0
  const reservedBase = labelW + gap + allBtnW
  const available = barWidth - reservedBase
  const moreW = (moreBtnMeasureRef.value?.offsetWidth ?? 80) + gap

  const measureButtons = Array.from(measure.querySelectorAll('button')).slice(0, cats.length)
  const widths = measureButtons.map((el) => (el as HTMLElement).offsetWidth)
  if (widths.length !== cats.length) {
    visibleCatCount.value = cats.length
    return
  }

  let totalW = 0
  for (const w of widths) {
    totalW += gap + w
  }
  if (totalW <= available) {
    visibleCatCount.value = cats.length
    moreMenuOpen.value = false
    return
  }

  let used = 0
  let count = 0
  for (const w of widths) {
    const nextUsed = used + gap + w
    if (nextUsed + moreW <= available) {
      used = nextUsed
      count++
    } else {
      break
    }
  }
  visibleCatCount.value = Math.max(0, count)
}

async function loadApps(resetOrder = false) {
  const offset = (currentPage.value - 1) * pageSize.value
  const { data } = await apiClient.GET('/api/v1/appstore/apps', {
    params: {
      query: {
        q: searchQuery.value.trim() || undefined,
        category: activeCategory.value !== 'ALL' ? activeCategory.value : undefined,
        source_id: sourceFilter.value || undefined,
        limit: pageSize.value,
        offset,
      },
    },
  })
  if (data) {
    apps.value = (data.items ?? []) as StoreApp[]
    const nextCats = data.categories ?? []
    categories.value = nextCats
    categoriesMeta.value = (data.categories_meta ?? []) as CategoryDef[]
    categoryCounts.value = (data.category_counts ?? {}) as Record<string, number>
    allCategoryCount.value = data.all_count ?? data.total ?? 0
    totalApps.value = data.total ?? 0
    syncing.value = Boolean(data.syncing)
    syncOrderedCategories(nextCats, resetOrder)
    if (activeCategory.value !== 'ALL' && !nextCats.includes(activeCategory.value)) {
      activeCategory.value = 'ALL'
    }
    const maxPage = Math.max(1, Math.ceil(totalApps.value / pageSize.value))
    if (currentPage.value > maxPage) {
      currentPage.value = maxPage
      await loadApps(resetOrder)
      return
    }
    await nextTick()
    recomputeCategoryOverflow()
  }
}

function debouncedLoadApps() {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    currentPage.value = 1
    void loadApps()
  }, 180)
}

function selectCategory(cat: string) {
  activeCategory.value = cat
  currentPage.value = 1
  moreMenuOpen.value = false
  void loadApps()
}

async function selectOverflowCategory(cat: string) {
  const list = [...orderedCategories.value]
  const fromIdx = list.indexOf(cat)
  if (fromIdx >= 0 && visibleCatCount.value > 0 && fromIdx >= visibleCatCount.value) {
    const swapIdx = visibleCatCount.value - 1
    const temp = list[swapIdx]
    const chosen = list[fromIdx]
    if (temp !== undefined && chosen !== undefined) {
      list[swapIdx] = chosen
      list[fromIdx] = temp
      orderedCategories.value = list
    }
  } else if (fromIdx > 0 && visibleCatCount.value === 0) {
    const [picked] = list.splice(fromIdx, 1)
    if (picked !== undefined) {
      list.unshift(picked)
      orderedCategories.value = list
    }
  }
  moreMenuOpen.value = false
  activeCategory.value = cat
  currentPage.value = 1
  await loadApps()
  await nextTick()
  recomputeCategoryOverflow()
  const curIdx = orderedCategories.value.indexOf(cat)
  if (curIdx >= 0 && curIdx >= visibleCatCount.value && visibleCatCount.value > 0) {
    const arr = [...orderedCategories.value]
    const [picked] = arr.splice(curIdx, 1)
    if (picked !== undefined) {
      arr.splice(Math.max(0, visibleCatCount.value - 1), 0, picked)
      orderedCategories.value = arr
    }
  }
}

function selectSource(id: string) {
  sourceFilter.value = id
  currentPage.value = 1
  moreMenuOpen.value = false
  void loadApps(true)
}

function clearSearch() {
  searchQuery.value = ''
  currentPage.value = 1
  if (debounceTimer) clearTimeout(debounceTimer)
  void loadApps()
  searchInputRef.value?.focus()
}

function scrollToStoreTop() {
  const modalBody = paginationAnchorRef.value?.closest('.overflow-y-auto')
  if (modalBody) {
    modalBody.scrollTo({ top: 0, behavior: 'smooth' })
  } else {
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
}

function goToPage(page: number) {
  const target = Math.min(Math.max(1, page), totalPages.value)
  if (target === currentPage.value) return
  currentPage.value = target
  void loadApps()
  scrollToStoreTop()
}

function onPageSizeChange() {
  currentPage.value = 1
  void loadApps()
  scrollToStoreTop()
}

function handleDocumentClick(e: MouseEvent) {
  if (!moreMenuOpen.value) return
  const target = e.target as Node | null
  if (target && moreDropdownRef.value && !moreDropdownRef.value.contains(target)) {
    moreMenuOpen.value = false
  }
}

function openLightbox(idx: number) {
  if (lightboxScreenshots.value.length === 0) return
  lightboxIndex.value = Math.min(Math.max(0, idx), lightboxScreenshots.value.length - 1)
}

function closeLightbox() {
  lightboxIndex.value = null
}

function stepLightbox(delta: number) {
  const len = lightboxScreenshots.value.length
  if (len <= 1 || lightboxIndex.value === null) return
  lightboxIndex.value = (lightboxIndex.value + delta + len) % len
}

function handleGlobalKeydown(e: KeyboardEvent) {
  if (lightboxIndex.value !== null) {
    if (e.key === 'Escape') {
      e.preventDefault()
      closeLightbox()
    } else if (e.key === 'ArrowLeft') {
      e.preventDefault()
      stepLightbox(-1)
    } else if (e.key === 'ArrowRight') {
      e.preventDefault()
      stepLightbox(1)
    }
    return
  }
  if (detailOpen.value) {
    if (e.key === 'Escape') {
      detailOpen.value = false
    }
    return
  }
  if (e.key === 'Escape' && moreMenuOpen.value) {
    moreMenuOpen.value = false
    return
  }
  const target = e.target as HTMLElement | null
  const isTyping =
    target?.tagName === 'INPUT' ||
    target?.tagName === 'TEXTAREA' ||
    target?.tagName === 'SELECT' ||
    target?.isContentEditable
  if (e.key === '/' && !isTyping && !e.metaKey && !e.ctrlKey && !e.altKey) {
    e.preventDefault()
    searchInputRef.value?.focus()
  } else if (e.key === 'Escape' && document.activeElement === searchInputRef.value && searchQuery.value) {
    clearSearch()
  }
}

function startPolling() {
  if (pollTimer) return
  pollTimer = setInterval(() => {
    void loadSources()
  }, 2000)
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

async function syncAllSources() {
  const { error } = await apiClient.POST('/api/v1/appstore/sync', { body: {} })
  if (error) {
    toast.error(extractApiError(error, 'Sync failed'))
    return
  }
  syncing.value = true
  startPolling()
  toast.info(t('store.syncStarted'))
}

function adapterBadgeClass(adapter?: string): string {
  if (adapter === 'casaos') return 'bg-amber-500/15 text-amber-300'
  if (adapter === 'local') return 'bg-emerald-500/15 text-emerald-300'
  return 'bg-sky-500/15 text-sky-300'
}

function adapterDotClass(adapter?: string): string {
  if (adapter === 'casaos') return 'bg-amber-400'
  if (adapter === 'local') return 'bg-emerald-400'
  return 'bg-sky-400'
}

async function openDetail(item: StoreApp, step: 'info' | 'install' = 'info') {
  const { data, error } = await apiClient.GET('/api/v1/appstore/apps/{id}', {
    params: { path: { id: item.id } },
  })
  if (error || !data) {
    toast.error(extractApiError(error, 'Failed to load app detail'))
    return
  }
  selectedDetail.value = data as StoreAppDetail
  installForm.app_id = data.app_id || data.slug.toLowerCase()
  installForm.host_port = data.port_map || ''
  installForm.compose_yaml = data.compose_yaml
  installForm.add_to_home = true
  installForm.add_to_dock = false
  showComposeEditor.value = false
  initFieldValues((data as StoreAppDetail).fields)
  detailStep.value = step
  detailOpen.value = true
}

function goToAppSettings() {
  detailOpen.value = false
  void router.push('/system/apps')
}

async function deploySelectedApp() {
  if (!selectedDetail.value) return
  deploying.value = true
  try {
    const { error } = await apiClient.POST('/api/v1/appstore/install', {
      body: {
        id: selectedDetail.value.id,
        app_id: installForm.app_id.trim(),
        host_port: installForm.host_port.trim() || undefined,
        data_root: undefined,
        compose_yaml: showComposeEditor.value ? installForm.compose_yaml : undefined,
        add_to_home: installForm.add_to_home,
        add_to_dock: installForm.add_to_dock,
        portal_host: window.location.hostname || '127.0.0.1',
        vars: (selectedDetail.value.fields ?? []).length > 0 ? { ...fieldValues } : undefined,
      },
    })
    if (error) {
      toast.error(extractApiError(error, 'Deploy failed'))
      return
    }
    toast.success(t('store.deployed', { name: displayTitle(selectedDetail.value) }))
    detailOpen.value = false
    if (installForm.add_to_home || installForm.add_to_dock) {
      await portal.fetchHome()
    }
  } finally {
    deploying.value = false
  }
}

watch(categoryBarRef, (el) => {
  categoryResizeObserver?.disconnect()
  if (el && typeof ResizeObserver !== 'undefined') {
    categoryResizeObserver = new ResizeObserver(() => {
      recomputeCategoryOverflow()
    })
    categoryResizeObserver.observe(el)
    recomputeCategoryOverflow()
  }
})

onMounted(async () => {
  window.addEventListener('keydown', handleGlobalKeydown)
  document.addEventListener('mousedown', handleDocumentClick)
  if (telemetry.features.length === 0) {
    void telemetry.fetchFeatures()
  }
  const { data: appSet } = await apiClient.GET('/api/v1/settings/apps')
  if (appSet?.apps_data_root) {
    installForm.data_root = appSet.apps_data_root
  }
  await loadSources()
  await loadApps()
  const reinstallId = typeof route.query.reinstall === 'string' ? route.query.reinstall.trim() : ''
  if (reinstallId) {
    const { data } = await apiClient.GET('/api/v1/appstore/apps/{id}', {
      params: { path: { id: reinstallId } },
    })
    if (data) {
      selectedDetail.value = data as StoreAppDetail
      installForm.app_id = data.app_id || data.slug.toLowerCase()
      installForm.host_port = data.port_map || ''
      installForm.compose_yaml = data.compose_yaml
      installForm.add_to_home = false
      installForm.add_to_dock = false
      showComposeEditor.value = false
      initFieldValues((data as StoreAppDetail).fields)
      detailStep.value = 'install'
      detailOpen.value = true
    }
  }
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleGlobalKeydown)
  document.removeEventListener('mousedown', handleDocumentClick)
  categoryResizeObserver?.disconnect()
  stopPolling()
  if (debounceTimer) clearTimeout(debounceTimer)
})
</script>
