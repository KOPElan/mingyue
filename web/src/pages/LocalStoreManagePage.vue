<template>
  <div class="space-y-5">
    <!-- 顶部商店管理栏 -->
    <section class="fluent-acrylic rounded-2xl p-4 sm:p-5 space-y-3">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0 space-y-1">
          <button
            type="button"
            class="inline-flex items-center gap-1.5 text-xs ui-accent-text hover:opacity-85 transition-opacity"
            @click="router.push('/system/store')"
          >
            <ArrowLeft class="w-3.5 h-3.5" />
            <span>{{ t('storeSettings.backToStores') }}</span>
          </button>
          <div class="flex flex-wrap items-center gap-2 pt-0.5">
            <h1 class="text-lg font-semibold text-white truncate">{{ storeName || storeId }}</h1>
            <button
              type="button"
              class="btn-ghost btn-icon-sm !w-6 !h-6"
              title="编辑商店信息"
              aria-label="编辑商店信息"
              @click="openEditStoreModal"
            >
              <Pencil class="w-3.5 h-3.5" />
            </button>
            <span class="px-1.5 py-0.5 rounded text-[10px] font-mono uppercase bg-emerald-500/15 text-emerald-300">
              local
            </span>
            <span
              class="px-1.5 py-0.5 rounded text-[10px] font-medium"
              :class="storeEnabled ? 'bg-emerald-500/15 text-emerald-300' : 'bg-zinc-700/60 text-zinc-400'"
            >
              {{ storeEnabled ? '已启用' : '已停用' }}
            </span>
            <span v-if="gitStatus.initialized" class="px-2 py-0.5 rounded text-[10px] font-mono bg-white/8 text-zinc-300">
              {{ gitStatus.branch || 'main' }}
              <template v-if="gitStatus.dirty_count > 0"> · {{ gitStatus.dirty_count }} {{ t('storeSettings.gitDirty') }}</template>
            </span>
          </div>
          <div class="text-[11px] font-mono text-zinc-400 break-all">{{ localPath }}</div>
          <div v-if="gitRemote" class="text-[11px] font-mono text-sky-300/90 break-all">Git: {{ gitRemote }} ({{ gitBranch }})</div>
          <div class="flex flex-wrap items-center gap-x-4 gap-y-1 pt-1 text-[11px] text-zinc-400">
            <span>最后索引：<span class="font-mono text-zinc-300">{{ formatTimestamp(lastIndexedAt) }}</span></span>
            <span>最后拉取：<span class="font-mono text-zinc-300">{{ formatTimestamp(lastPulledAt) }}</span></span>
            <span>最后推送：<span class="font-mono text-zinc-300">{{ formatTimestamp(lastPushedAt) }}</span></span>
            <span>最后发布：<span class="font-mono text-zinc-300">{{ formatTimestamp(lastPublishedAt) }}</span></span>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-2 shrink-0">
          <button type="button" :disabled="reindexing" class="btn-secondary btn-sm" @click="reindexStore">
            <RefreshCw class="w-3.5 h-3.5" :class="reindexing ? 'animate-spin' : ''" />
            <span>{{ t('storeSettings.reindexBtn') }}</span>
          </button>
          <button v-if="gitStatus.initialized && gitRemote" type="button" :disabled="pulling" class="btn-secondary btn-sm" @click="pullFromGit">
            <GitPullRequestArrow class="w-3.5 h-3.5" :class="pulling ? 'animate-spin' : ''" />
            <span>{{ t('storeSettings.pullBtn') }}</span>
          </button>
          <button type="button" class="btn-secondary btn-sm" @click="openPublishModal">
            <UploadCloud class="w-3.5 h-3.5" />
            <span>{{ t('storeSettings.publishBtn') }}</span>
          </button>
          <a
            :href="`/api/v1/appstore/local/${encodeURIComponent(storeId)}/export`"
            class="btn-secondary btn-sm"
          >
            <Download class="w-3.5 h-3.5" />
            <span>{{ t('storeSettings.exportZip') }}</span>
          </a>
        </div>
      </div>
    </section>

    <!-- 应用列表 -->
    <section class="fluent-acrylic rounded-2xl p-4 sm:p-5 space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-2.5">
        <h2 class="text-sm font-semibold text-white shrink-0">
          {{ t('storeSettings.localAppsList', { count: filteredApps.length }) }}
        </h2>
        <div class="flex items-center gap-2 w-full sm:w-auto">
          <div class="relative flex-1 sm:w-64">
            <Search class="w-3.5 h-3.5 text-zinc-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
            <input
              v-model="appSearchQuery"
              type="text"
              placeholder="搜索名称、Slug 或分类..."
              class="ui-input ui-input-sm !h-8 !pl-8 !pr-7 !rounded-full !text-xs w-full"
            />
            <button
              v-if="appSearchQuery"
              type="button"
              class="absolute right-1.5 top-1/2 -translate-y-1/2 w-5 h-5 rounded-full flex items-center justify-center text-zinc-400 hover:text-white hover:bg-white/10 cursor-pointer"
              @click="appSearchQuery = ''"
            >
              <X class="w-3 h-3" />
            </button>
          </div>
          <button type="button" class="btn-primary btn-sm shrink-0" @click="openNewLocalApp">
            <Plus class="w-3.5 h-3.5" />
            <span>{{ t('storeSettings.addAppBtn') }}</span>
          </button>
        </div>
      </div>

      <div v-if="loading" class="text-xs text-zinc-400 py-6 text-center">{{ t('common.loading') }}</div>

      <div v-else-if="localApps.length === 0" class="rounded-xl bg-black/20 border border-white/6 p-10 text-center space-y-3">
        <p class="text-xs text-zinc-400">{{ t('storeSettings.noLocalApps') }}</p>
        <button type="button" class="btn-primary btn-sm" @click="openNewLocalApp">
          <Plus class="w-3.5 h-3.5" />
          <span>{{ t('storeSettings.addAppBtn') }}</span>
        </button>
      </div>

      <div v-else-if="filteredApps.length === 0" class="rounded-xl bg-black/20 border border-white/6 p-8 text-center text-xs text-zinc-400">
        没有找到匹配的应用
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
        <div
          v-for="app in filteredApps"
          :key="app.slug"
          class="rounded-xl bg-black/25 border border-white/8 p-4 flex flex-col justify-between gap-3"
        >
          <div class="flex items-start gap-3 min-w-0">
            <div class="w-10 h-10 rounded-[22.5%] bg-white/95 p-1.5 flex items-center justify-center shrink-0 shadow-sm overflow-hidden">
              <img
                v-if="app.icon_url && !brokenIcons.has(app.slug)"
                :src="app.icon_url"
                :alt="app.title_zh || app.title"
                class="w-full h-full object-contain"
                loading="lazy"
                @error="markIconBroken(app.slug)"
              />
              <Box v-else class="w-5 h-5 text-slate-500" />
            </div>
            <div class="space-y-1 min-w-0 flex-1">
              <div class="flex items-center justify-between gap-2">
                <div class="text-sm font-semibold text-white truncate">{{ app.title_zh || app.title }}</div>
                <span v-if="app.version" class="text-[10px] font-mono text-zinc-400 shrink-0">{{ app.version }}</span>
              </div>
              <div class="text-[11px] font-mono text-zinc-500 truncate">{{ app.slug }}</div>
              <p class="text-xs text-zinc-400 line-clamp-2">{{ app.tagline_zh || app.tagline || app.category }}</p>
            </div>
          </div>

          <div class="flex items-center justify-between gap-2 pt-2 border-t border-white/6">
            <div class="text-[11px] text-zinc-400 truncate">
              {{ app.category }} · {{ app.port_map ? `:${app.port_map}` : 'no port' }}
            </div>
            <div class="flex items-center gap-1 shrink-0">
              <button type="button" class="btn-ghost btn-icon-sm" @click="openEditLocalApp(app)">
                <Pencil class="w-3.5 h-3.5" />
              </button>
              <button type="button" class="btn-ghost btn-icon-sm hover:!text-rose-400" @click="deleteLocalApp(app.slug)">
                <Trash2 class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- 添加 / 编辑私有商店应用弹窗 -->
    <Teleport to="body">
      <div
        v-if="appModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
      >
        <div class="fluent-popover w-full max-w-3xl max-h-[90dvh] flex flex-col overflow-hidden rounded-2xl">
          <div class="shrink-0 flex items-start justify-between gap-3 px-5 sm:px-6 pt-5 pb-3.5 border-b border-white/10">
            <div>
              <h3 class="text-base font-semibold text-white">
                {{ editingSlug ? t('storeSettings.editAppTitle') : t('storeSettings.addAppTitle') }}
              </h3>
              <p class="text-xs text-zinc-400 mt-0.5">{{ t('storeSettings.appModalSub') }}</p>
            </div>
            <button type="button" class="btn-ghost btn-icon-sm" @click="appModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <form class="flex flex-col flex-1 min-h-0" @submit.prevent="saveLocalApp">
            <div class="flex-1 min-h-0 overflow-y-auto px-5 sm:px-6 py-4 space-y-5">
              <!-- 基础信息 -->
              <div class="space-y-3">
                <div class="text-xs font-semibold text-zinc-200">基础信息</div>
                <div>
                  <label class="block text-[11px] text-zinc-400 mb-1">
                    应用标识 (Slug) *
                    <span class="text-zinc-500 ml-1">英文/数字/短横线，用于目录名 apps/&lt;slug&gt;/ 与默认容器栈名，创建后不可修改</span>
                  </label>
                  <input
                    v-model="appForm.slug"
                    required
                    :disabled="Boolean(editingSlug)"
                    placeholder="my-app"
                    class="ui-input ui-input-sm font-mono disabled:opacity-65 disabled:cursor-not-allowed"
                  />
                </div>

                <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                  <div>
                    <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.fieldTitleEN') }} *</label>
                    <input v-model="appForm.title" required placeholder="My App" class="ui-input ui-input-sm" />
                  </div>
                  <div>
                    <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.fieldTitleZH') }}</label>
                    <input v-model="appForm.title_zh" placeholder="我的应用" class="ui-input ui-input-sm" />
                  </div>
                </div>

                <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                  <div>
                    <label class="block text-[11px] text-zinc-400 mb-1">一句话简介 (English)</label>
                    <input v-model="appForm.tagline" placeholder="Short summary" class="ui-input ui-input-sm" />
                  </div>
                  <div>
                    <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.fieldTaglineZH') }}</label>
                    <input v-model="appForm.tagline_zh" placeholder="一句话介绍" class="ui-input ui-input-sm" />
                  </div>
                </div>

                <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                  <div>
                    <label class="block text-[11px] text-zinc-400 mb-1">详细描述 (English)</label>
                    <textarea v-model="appForm.description" rows="3" placeholder="Detailed description..." class="ui-input ui-input-sm resize-y" />
                  </div>
                  <div>
                    <label class="block text-[11px] text-zinc-400 mb-1">详细描述 (中文)</label>
                    <textarea v-model="appForm.description_zh" rows="3" placeholder="应用的详细功能与说明..." class="ui-input ui-input-sm resize-y" />
                  </div>
                </div>
              </div>

              <!-- 分类与元信息 -->
              <div class="space-y-3 pt-3 border-t border-white/8">
                <div class="text-xs font-semibold text-zinc-200">分类与访问信息</div>
                <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
                  <div>
                    <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.fieldCategory') }} *</label>
                    <select v-model="appForm.category" class="ui-select !py-1.5 !text-xs">
                      <option v-for="c in officialCategories" :key="c.id" :value="c.id">
                        {{ categoryOptionLabel(c) }} ({{ c.id }})
                      </option>
                    </select>
                  </div>
                  <div>
                    <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.fieldVersion') }}</label>
                    <input v-model="appForm.version" placeholder="latest" class="ui-input ui-input-sm font-mono" />
                  </div>
                  <div>
                    <label class="block text-[11px] text-zinc-400 mb-1">开发者 (Developer)</label>
                    <input v-model="appForm.developer" placeholder="Upstream project" class="ui-input ui-input-sm" />
                  </div>
                </div>

                <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
                  <div>
                    <label class="block text-[11px] text-zinc-400 mb-1">作者 (Author)</label>
                    <input v-model="appForm.author" :placeholder="storeName || 'Maintainer'" class="ui-input ui-input-sm" />
                  </div>
                  <div>
                    <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.fieldScheme') }}</label>
                    <select v-model="appForm.scheme" class="ui-select !py-1.5 !text-xs">
                      <option value="http">http</option>
                      <option value="https">https</option>
                    </select>
                  </div>
                  <div>
                    <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.fieldPort') }}</label>
                    <input v-model="appForm.port" placeholder="8080" class="ui-input ui-input-sm font-mono" />
                  </div>
                  <div>
                    <label class="block text-[11px] text-zinc-400 mb-1">Index Path</label>
                    <input v-model="appForm.index_path" placeholder="/" class="ui-input ui-input-sm font-mono" />
                  </div>
                </div>
                <p class="text-[11px] text-zinc-500">
                  协议 + 端口 + Index Path 用于拼接首页/Dock 快捷方式访问地址（<code class="font-mono">{{ appForm.scheme }}://&lt;IP&gt;:{{ appForm.port || '端口' }}{{ appForm.index_path || '/' }}</code>）；多 service 时仅填主 Web 入口服务端口，不会改动原 Compose 模板。
                </p>

                <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                  <div>
                    <label class="block text-[11px] text-zinc-400 mb-1.5">支持架构 (Architectures)</label>
                    <div class="flex flex-wrap items-center gap-3 text-xs text-zinc-300">
                      <label v-for="arch in archOptions" :key="arch" class="inline-flex items-center gap-1.5 cursor-pointer">
                        <input
                          type="checkbox"
                          :value="arch"
                          v-model="appForm.architectures"
                          class="rounded accent-sky-400 w-3.5 h-3.5"
                        />
                        <span class="font-mono">{{ arch }}</span>
                      </label>
                    </div>
                  </div>
                  <div>
                    <label class="block text-[11px] text-zinc-400 mb-1">安装提示 (Tips)</label>
                    <input v-model="appForm.tips" placeholder="可选：默认账号密码或注意事项" class="ui-input ui-input-sm" />
                  </div>
                </div>
              </div>

              <!-- 图标配置 -->
              <div class="space-y-2.5 pt-3 border-t border-white/8">
                <div class="flex items-center justify-between gap-2">
                  <div class="text-xs font-semibold text-zinc-200">应用图标</div>
                  <div class="flex items-center gap-2">
                    <input
                      ref="iconFileInputRef"
                      type="file"
                      accept=".png,.svg,.webp,.jpg,.jpeg,image/*"
                      class="hidden"
                      @change="onIconFileSelected"
                    />
                    <button
                      type="button"
                      class="btn-secondary btn-xs"
                      :disabled="!editingSlug || uploadingIcon"
                      :title="editingSlug ? '上传本地图标文件' : '请先保存应用后再上传本地图标'"
                      @click="iconFileInputRef?.click()"
                    >
                      <Upload class="w-3 h-3" />
                      <span>{{ uploadingIcon ? '上传中...' : '上传图标' }}</span>
                    </button>
                  </div>
                </div>

                <div class="flex items-start gap-3">
                  <div class="w-12 h-12 rounded-[22.5%] bg-white/95 p-1.5 flex items-center justify-center shrink-0 shadow-sm overflow-hidden">
                    <img v-if="appForm.icon" :src="appForm.icon" class="w-full h-full object-contain" />
                    <Box v-else class="w-6 h-6 text-slate-500" />
                  </div>
                  <div class="flex-1 min-w-0 space-y-2">
                    <input
                      v-model="appForm.icon"
                      placeholder="https://... 或上传本地图标"
                      class="ui-input ui-input-sm font-mono w-full"
                    />
                    <div class="relative space-y-2">
                      <div class="flex flex-wrap items-center gap-2">
                        <div class="relative flex-1 min-w-[180px]">
                          <Search class="w-3.5 h-3.5 text-zinc-400 absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                          <input
                            v-model="dashboardIconQuery"
                            placeholder="搜索 homarr-labs/dashboard-icons 图标..."
                            class="ui-input ui-input-sm !pl-8 font-mono w-full"
                            @focus="openDashboardIconPicker"
                            @input="debouncedSearchDashboardIcons"
                          />
                        </div>
                        <button
                          type="button"
                          class="btn-secondary btn-xs shrink-0"
                          @click="toggleDashboardIconPicker"
                        >
                          {{ iconPickerOpen ? '收起图标库' : '浏览图标库' }}
                        </button>
                      </div>

                      <div
                        v-if="iconPickerOpen"
                        class="rounded-xl bg-black/45 border border-white/10 p-2.5 max-h-56 overflow-y-auto space-y-2"
                      >
                        <div v-if="loadingDashboardIcons" class="text-[11px] text-zinc-400 py-4 text-center">
                          正在检索图标库...
                        </div>
                        <div v-else-if="dashboardIconResults.length === 0" class="text-[11px] text-zinc-500 py-4 text-center">
                          {{ dashboardIconSynced ? '未找到匹配的图标' : '本地图标库尚未同步，请先在「系统设置 → 图标库」拉取' }}
                        </div>
                        <div v-else class="grid grid-cols-4 sm:grid-cols-6 gap-1.5">
                          <button
                            v-for="slug in dashboardIconResults"
                            :key="slug"
                            type="button"
                            class="flex flex-col items-center gap-1 p-1.5 rounded-lg border border-transparent bg-white/[0.03] hover:bg-white/10 hover:border-sky-400/40 transition-colors cursor-pointer"
                            :title="slug"
                            @click="selectDashboardIcon(slug)"
                          >
                            <div class="w-8 h-8 rounded-lg bg-white/95 p-1 flex items-center justify-center">
                              <img
                                :src="`/api/v1/icons/dashboard/${encodeURIComponent(slug)}.svg`"
                                :alt="slug"
                                class="w-full h-full object-contain"
                                loading="lazy"
                              />
                            </div>
                            <span class="text-[10px] font-mono text-zinc-300 truncate w-full text-center">{{ slug }}</span>
                          </button>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- 截屏管理 -->
              <div class="space-y-2.5 pt-3 border-t border-white/8">
                <div class="flex items-center justify-between gap-2">
                  <div class="text-xs font-semibold text-zinc-200">预览截图</div>
                  <div class="flex items-center gap-2">
                    <input
                      ref="screenshotFileInputRef"
                      type="file"
                      accept=".png,.svg,.webp,.jpg,.jpeg,image/*"
                      class="hidden"
                      @change="onScreenshotFileSelected"
                    />
                    <button
                      type="button"
                      class="btn-secondary btn-xs"
                      :disabled="!editingSlug || uploadingScreenshot"
                      :title="editingSlug ? '上传本地截图' : '请先保存应用后再上传本地截图'"
                      @click="screenshotFileInputRef?.click()"
                    >
                      <Upload class="w-3 h-3" />
                      <span>{{ uploadingScreenshot ? '上传中...' : '上传截图' }}</span>
                    </button>
                  </div>
                </div>

                <div class="flex items-center gap-2">
                  <input
                    v-model="newScreenshotURL"
                    placeholder="或粘贴远程截图 URL（https://...）"
                    class="ui-input ui-input-sm font-mono flex-1"
                    @keydown.enter.prevent="addScreenshotURL"
                  />
                  <button type="button" class="btn-secondary btn-xs shrink-0" @click="addScreenshotURL">
                    添加 URL
                  </button>
                </div>

                <div v-if="appForm.screenshots.length > 0" class="flex flex-wrap gap-2.5">
                  <div
                    v-for="(shot, idx) in appForm.screenshots"
                    :key="`${shot}-${idx}`"
                    class="relative group rounded-lg overflow-hidden border border-white/10 bg-black/30"
                  >
                    <img :src="shot" class="h-20 w-32 object-cover" loading="lazy" />
                    <button
                      type="button"
                      class="absolute top-1 right-1 w-5 h-5 rounded-full bg-black/70 text-white flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity cursor-pointer"
                      @click="removeScreenshot(idx)"
                    >
                      <X class="w-3 h-3" />
                    </button>
                  </div>
                </div>
                <p v-else-if="!editingSlug" class="text-[11px] text-zinc-500">
                  保存应用后可点击右上角「上传截图」直接上传本地图片到 screenshots/ 目录。
                </p>
              </div>

              <!-- 可配置变量 fields -->
              <div class="space-y-2.5 pt-3 border-t border-white/8">
                <div class="flex items-center justify-between gap-2">
                  <div>
                    <div class="text-xs font-semibold text-zinc-200">可配置变量 (fields)</div>
                    <p class="text-[11px] text-zinc-400">
                      对应 docker-compose.yml 中的 <code class="font-mono">${KEY}</code> 占位符，安装向导会自动渲染输入项
                    </p>
                  </div>
                  <button type="button" class="btn-secondary btn-xs shrink-0" @click="addConfigField">
                    <Plus class="w-3 h-3" />
                    <span>添加变量</span>
                  </button>
                </div>

                <div v-if="appForm.fields.length === 0" class="text-[11px] text-zinc-500">
                  暂无自定义配置变量（PUID / PGID / TZ / UMASK / AppID 为系统内置变量，无需添加）。
                </div>

                <div
                  v-for="(field, idx) in appForm.fields"
                  :key="idx"
                  class="rounded-xl bg-black/25 border border-white/8 p-3 space-y-2"
                >
                  <div class="grid grid-cols-1 sm:grid-cols-12 gap-2 items-end">
                    <div class="sm:col-span-4">
                      <label class="block text-[10px] text-zinc-400 mb-0.5">变量名 (KEY) *</label>
                      <input v-model="field.key" placeholder="MEDIA_DIR" class="ui-input ui-input-sm font-mono" />
                    </div>
                    <div class="sm:col-span-3">
                      <label class="block text-[10px] text-zinc-400 mb-0.5">类型</label>
                      <select v-model="field.type" class="ui-select !py-1.5 !text-xs">
                        <option value="path">目录路径 (path)</option>
                        <option value="text">文本 (text)</option>
                        <option value="password">密码 (password)</option>
                        <option value="number">数字 (number)</option>
                      </select>
                    </div>
                    <div class="sm:col-span-3">
                      <label class="block text-[10px] text-zinc-400 mb-0.5">默认值</label>
                      <input v-model="field.default" placeholder="/srv/media" class="ui-input ui-input-sm font-mono" />
                    </div>
                    <div class="sm:col-span-2 flex items-center justify-end gap-2">
                      <label class="inline-flex items-center gap-1 text-[11px] text-zinc-300 cursor-pointer">
                        <input v-model="field.required" type="checkbox" class="rounded accent-sky-400 w-3.5 h-3.5" />
                        <span>必填</span>
                      </label>
                      <button
                        type="button"
                        class="btn-ghost btn-icon-sm !w-7 !h-7 hover:!text-rose-400"
                        @click="removeConfigField(idx)"
                      >
                        <Trash2 class="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </div>
                  <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
                    <input v-model="field.label_zh" placeholder="中文标签（如 媒体目录）" class="ui-input ui-input-sm" />
                    <input v-model="field.label_en" placeholder="English Label" class="ui-input ui-input-sm" />
                    <input v-model="field.desc_zh" placeholder="说明（可选）" class="ui-input ui-input-sm" />
                  </div>
                </div>
              </div>

              <!-- Docker Compose -->
              <div class="space-y-2 pt-3 border-t border-white/8">
                <label class="block text-xs font-semibold text-zinc-200">docker-compose.yml *</label>
                <textarea
                  v-model="appForm.compose_yaml"
                  required
                  rows="10"
                  class="w-full rounded-xl bg-[#090c14] border border-white/10 p-3 font-mono text-[11px] text-sky-200 focus:outline-none focus:border-sky-400/50"
                />
              </div>
            </div>

            <div class="shrink-0 flex items-center justify-end gap-2 px-5 sm:px-6 py-3.5 border-t border-white/10">
              <button type="button" class="btn-ghost btn-sm" @click="appModalOpen = false">{{ t('common.cancel') }}</button>
              <button type="submit" :disabled="savingApp" class="btn-primary btn-sm px-5">
                {{ savingApp ? t('common.saving') : t('common.save') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>

    <!-- 发布到 Git 弹窗 -->
    <Teleport to="body">
      <div
        v-if="publishModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
      >
        <div class="fluent-popover w-full max-w-lg rounded-2xl p-5 sm:p-6 space-y-4">
          <div class="flex items-start justify-between gap-3">
            <div>
              <h3 class="text-base font-semibold text-white">{{ t('storeSettings.publishTitle') }}</h3>
              <p class="text-xs text-zinc-400 mt-0.5">{{ t('storeSettings.publishSub') }}</p>
            </div>
            <button type="button" class="btn-ghost btn-icon-sm" @click="publishModalOpen = false">✕</button>
          </div>

          <form class="space-y-3" @submit.prevent="publishToGit">
            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.gitRemoteLabel') }} *</label>
              <input
                v-model="publishForm.git_remote"
                required
                placeholder="git@github.com:user/my-mingyue-store.git"
                class="ui-input ui-input-sm font-mono"
              />
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
              <div>
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.gitBranchLabel') }}</label>
                <input v-model="publishForm.git_branch" placeholder="main" class="ui-input ui-input-sm font-mono" />
              </div>
              <div class="sm:col-span-2">
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.commitMsgLabel') }}</label>
                <input v-model="publishForm.message" placeholder="chore: update store index" class="ui-input ui-input-sm" />
              </div>
            </div>

            <pre
              v-if="publishOutput"
              class="rounded-xl bg-[#090c14] border border-white/10 p-3 text-[11px] font-mono text-zinc-300 max-h-40 overflow-auto whitespace-pre-wrap"
            >{{ publishOutput }}</pre>

            <div class="flex items-center justify-end gap-2 pt-2 border-t border-white/10">
              <button type="button" class="btn-ghost btn-sm" @click="publishModalOpen = false">{{ t('common.close') }}</button>
              <button type="submit" :disabled="publishing" class="btn-primary btn-sm px-5">
                {{ publishing ? t('storeSettings.publishing') : t('storeSettings.publishConfirmBtn') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>

    <!-- 编辑商店信息弹窗 -->
    <Teleport to="body">
      <div
        v-if="editStoreModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="editStoreModalOpen = false"
      >
        <div class="fluent-popover w-full max-w-md rounded-2xl p-5 sm:p-6 space-y-4">
          <div class="flex items-start justify-between gap-3">
            <h3 class="text-base font-semibold text-white">编辑商店信息</h3>
            <button type="button" class="btn-ghost btn-icon-sm" @click="editStoreModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>
          <form class="space-y-3" @submit.prevent="saveStoreInfo">
            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">商店名称 *</label>
              <input v-model="editStoreName" required class="ui-input ui-input-sm" />
            </div>
            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">商店标识（只读）</label>
              <input :value="storeId" disabled class="ui-input ui-input-sm font-mono opacity-65 cursor-not-allowed" />
            </div>
            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">本地目录（只读）</label>
              <input :value="localPath" disabled class="ui-input ui-input-sm font-mono opacity-65 cursor-not-allowed" />
            </div>
            <div class="flex items-center justify-end gap-2 pt-2 border-t border-white/10">
              <button type="button" class="btn-ghost btn-sm" @click="editStoreModalOpen = false">{{ t('common.cancel') }}</button>
              <button type="submit" :disabled="savingStoreInfo || !editStoreName.trim()" class="btn-primary btn-sm px-5">
                {{ t('common.save') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ArrowLeft, Box, Download, GitPullRequestArrow, Pencil, Plus, RefreshCw, Search, Trash2, Upload, UploadCloud, X } from 'lucide-vue-next'
import { useRoute, useRouter } from 'vue-router'
import { apiClient, extractApiError } from '@/api/client'
import { useI18n } from '@/i18n'
import { useToastStore } from '@/stores/toast'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const toast = useToastStore()

const storeId = computed(() => String(route.params.storeId || ''))

interface CategoryDef {
  id: string
  label?: Record<string, string>
}

interface ConfigFieldDTO {
  key: string
  type: string
  label?: Record<string, string>
  description?: Record<string, string>
  default?: string
  placeholder?: string
  required?: boolean
}

interface ConfigFieldForm {
  key: string
  type: string
  label_zh: string
  label_en: string
  desc_zh: string
  default: string
  placeholder: string
  required: boolean
}

interface LocalAppDetail {
  slug: string
  title: string
  title_zh?: string
  tagline?: string
  tagline_zh?: string
  description?: string
  description_zh?: string
  category: string
  version?: string
  developer?: string
  author?: string
  icon_url?: string
  thumbnail_url?: string
  screenshots?: string[]
  architectures?: string[]
  tips?: string
  fields?: ConfigFieldDTO[]
  port_map?: string
  scheme: string
  index_path: string
  compose_yaml: string
}

interface GitStatus {
  initialized: boolean
  remote_url?: string
  branch?: string
  dirty_count: number
}

const loading = ref(true)
const storeName = ref('')
const storeEnabled = ref(true)
const localPath = ref('')
const gitRemote = ref('')
const gitBranch = ref('main')
const lastIndexedAt = ref('')
const lastPulledAt = ref('')
const lastPushedAt = ref('')
const lastPublishedAt = ref('')
const gitStatus = ref<GitStatus>({ initialized: false, dirty_count: 0 })
const localApps = ref<LocalAppDetail[]>([])
const officialCategories = ref<CategoryDef[]>([])
const archOptions = ['amd64', 'arm64', 'arm/v7'] as const
const appSearchQuery = ref('')
const brokenIcons = ref<Set<string>>(new Set())
const dashboardIconQuery = ref('')
const dashboardIconResults = ref<string[]>([])
const loadingDashboardIcons = ref(false)
const iconPickerOpen = ref(false)
const dashboardIconSynced = ref(true)
let iconSearchTimer: ReturnType<typeof setTimeout> | null = null
const newScreenshotURL = ref('')
const iconFileInputRef = ref<HTMLInputElement | null>(null)
const screenshotFileInputRef = ref<HTMLInputElement | null>(null)
const uploadingIcon = ref(false)
const uploadingScreenshot = ref(false)

function categoryOptionLabel(c: CategoryDef): string {
  const loc = locale.value.toLowerCase()
  if (loc === 'zh-cn' && c.label?.zh_cn) return c.label.zh_cn
  if (loc === 'zh-tw' && c.label?.zh_tw) return c.label.zh_tw
  if (loc.startsWith('zh') && c.label?.zh_cn) return c.label.zh_cn
  return c.label?.en_us || c.id
}

async function loadCategories() {
  const { data } = await apiClient.GET('/api/v1/appstore/categories')
  if (data?.categories) {
    officialCategories.value = data.categories as CategoryDef[]
  }
}

async function searchDashboardIcons(q: string) {
  loadingDashboardIcons.value = true
  try {
    const { data } = await apiClient.GET('/api/v1/icons/list', {
      params: { query: { q: q.trim(), limit: 36 } },
    })
    if (data) {
      dashboardIconResults.value = data.items ?? []
      dashboardIconSynced.value = (data.total ?? 0) > 0 || q.trim() !== ''
    }
  } finally {
    loadingDashboardIcons.value = false
  }
}

function openDashboardIconPicker() {
  if (!iconPickerOpen.value) {
    iconPickerOpen.value = true
    void searchDashboardIcons(dashboardIconQuery.value)
  }
}

function toggleDashboardIconPicker() {
  iconPickerOpen.value = !iconPickerOpen.value
  if (iconPickerOpen.value && dashboardIconResults.value.length === 0) {
    void searchDashboardIcons(dashboardIconQuery.value)
  }
}

function debouncedSearchDashboardIcons() {
  iconPickerOpen.value = true
  if (iconSearchTimer) clearTimeout(iconSearchTimer)
  iconSearchTimer = setTimeout(() => {
    void searchDashboardIcons(dashboardIconQuery.value)
  }, 180)
}

function selectDashboardIcon(slug: string) {
  appForm.icon = `https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons/svg/${encodeURIComponent(slug)}.svg`
  dashboardIconQuery.value = slug
  iconPickerOpen.value = false
}

async function onIconFileSelected(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || !editingSlug.value) return
  uploadingIcon.value = true
  try {
    const fd = new FormData()
    fd.append('file', file)
    const res = await fetch(
      `/api/v1/appstore/local/${encodeURIComponent(storeId.value)}/apps/${encodeURIComponent(editingSlug.value)}/icon`,
      { method: 'POST', credentials: 'same-origin', body: fd },
    )
    const data = (await res.json()) as { url?: string; detail?: string }
    if (!res.ok || !data.url) {
      toast.error(data.detail || '上传图标失败')
      return
    }
    appForm.icon = `${data.url}?t=${Date.now()}`
    await loadApps()
    toast.success('图标已上传')
  } finally {
    uploadingIcon.value = false
  }
}

async function onScreenshotFileSelected(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || !editingSlug.value) return
  uploadingScreenshot.value = true
  try {
    const fd = new FormData()
    fd.append('file', file)
    const res = await fetch(
      `/api/v1/appstore/local/${encodeURIComponent(storeId.value)}/apps/${encodeURIComponent(editingSlug.value)}/screenshots`,
      { method: 'POST', credentials: 'same-origin', body: fd },
    )
    const data = (await res.json()) as { url?: string; detail?: string }
    if (!res.ok || !data.url) {
      toast.error(data.detail || '上传截图失败')
      return
    }
    appForm.screenshots.push(data.url)
    await loadApps()
    toast.success('截图已上传')
  } finally {
    uploadingScreenshot.value = false
  }
}

function addScreenshotURL() {
  const u = newScreenshotURL.value.trim()
  if (!u) return
  appForm.screenshots.push(u)
  newScreenshotURL.value = ''
}

async function removeScreenshot(idx: number) {
  const url = appForm.screenshots[idx]
  if (!url) return
  const prefix = `/api/v1/appstore/assets/${storeId.value}/${editingSlug.value}/`
  if (editingSlug.value && url.startsWith(prefix)) {
    const filename = url.slice(prefix.length).split('?')[0] ?? ''
    if (filename) {
      await fetch(
        `/api/v1/appstore/local/${encodeURIComponent(storeId.value)}/apps/${encodeURIComponent(editingSlug.value)}/screenshots/${encodeURIComponent(filename)}`,
        { method: 'DELETE', credentials: 'same-origin' },
      )
    }
  }
  appForm.screenshots.splice(idx, 1)
}

function addConfigField() {
  appForm.fields.push({
    key: '',
    type: 'path',
    label_zh: '',
    label_en: '',
    desc_zh: '',
    default: '',
    placeholder: '',
    required: true,
  })
}

function removeConfigField(idx: number) {
  appForm.fields.splice(idx, 1)
}

const filteredApps = computed(() => {
  const q = appSearchQuery.value.trim().toLowerCase()
  if (!q) return localApps.value
  return localApps.value.filter((a) => {
    const hay = `${a.title} ${a.title_zh ?? ''} ${a.slug} ${a.tagline ?? ''} ${a.tagline_zh ?? ''} ${a.category}`.toLowerCase()
    return hay.includes(q)
  })
})

function markIconBroken(slug: string) {
  const next = new Set(brokenIcons.value)
  next.add(slug)
  brokenIcons.value = next
}

function formatTimestamp(ts?: string): string {
  if (!ts) return '-'
  const d = new Date(ts)
  if (Number.isNaN(d.getTime())) return ts
  return d.toLocaleString()
}

const editStoreModalOpen = ref(false)
const editStoreName = ref('')
const savingStoreInfo = ref(false)

function openEditStoreModal() {
  editStoreName.value = storeName.value
  editStoreModalOpen.value = true
}

async function saveStoreInfo() {
  if (!editStoreName.value.trim()) return
  savingStoreInfo.value = true
  try {
    const { data, error } = await apiClient.PUT('/api/v1/appstore/local/{storeId}/config', {
      params: { path: { storeId: storeId.value } },
      body: { name: editStoreName.value.trim() },
    })
    if (error || !data) {
      toast.error(extractApiError(error, '保存商店信息失败'))
      return
    }
    storeName.value = data.source.name
    editStoreModalOpen.value = false
    toast.success('商店信息已更新')
  } finally {
    savingStoreInfo.value = false
  }
}

const reindexing = ref(false)
const pulling = ref(false)

const appModalOpen = ref(false)
const editingSlug = ref('')
const savingApp = ref(false)
const appForm = reactive({
  slug: '',
  title: '',
  title_zh: '',
  tagline: '',
  tagline_zh: '',
  description: '',
  description_zh: '',
  category: 'utilities',
  version: 'latest',
  developer: '',
  author: '',
  icon: '',
  thumbnail: '',
  screenshots: [] as string[],
  architectures: ['amd64', 'arm64'] as string[],
  tips: '',
  fields: [] as ConfigFieldForm[],
  port: '',
  scheme: 'http',
  index_path: '/',
  compose_yaml: '',
})

const publishModalOpen = ref(false)
const publishing = ref(false)
const publishOutput = ref('')
const publishForm = reactive({
  git_remote: '',
  git_branch: 'main',
  message: 'chore: update store index',
})

async function loadInfo() {
  const { data, error } = await apiClient.GET('/api/v1/appstore/local/{storeId}/info', {
    params: { path: { storeId: storeId.value } },
  })
  if (error || !data) {
    toast.error(extractApiError(error, 'Load store info failed'))
    return
  }
  storeName.value = data.source.name
  storeEnabled.value = data.source.enabled
  localPath.value = data.local_path
  gitRemote.value = data.source.git_remote || data.git.remote_url || ''
  gitBranch.value = data.source.git_branch || data.git.branch || 'main'
  lastIndexedAt.value = data.source.last_indexed_at || ''
  lastPulledAt.value = data.source.last_pulled_at || ''
  lastPushedAt.value = data.source.last_pushed_at || ''
  lastPublishedAt.value = data.source.last_published_at || ''
  gitStatus.value = data.git
}

async function loadApps() {
  const { data, error } = await apiClient.GET('/api/v1/appstore/local/{storeId}/apps', {
    params: { path: { storeId: storeId.value } },
  })
  if (error || !data) {
    toast.error(extractApiError(error, 'Load apps failed'))
    return
  }
  localApps.value = (data.items ?? []) as LocalAppDetail[]
}

async function reindexStore() {
  reindexing.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/appstore/local/{storeId}/reindex', {
      params: { path: { storeId: storeId.value } },
    })
    if (error || !data) {
      toast.error(extractApiError(error, 'Reindex failed'))
      return
    }
    localApps.value = (data.items ?? []) as LocalAppDetail[]
    await loadInfo()
    toast.success(t('storeSettings.reindexed'))
  } finally {
    reindexing.value = false
  }
}

async function pullFromGit() {
  pulling.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/appstore/local/{storeId}/pull', {
      params: { path: { storeId: storeId.value } },
    })
    if (error || !data) {
      toast.error(extractApiError(error, 'Pull failed'))
      return
    }
    gitStatus.value = data.git
    await Promise.all([loadApps(), loadInfo()])
    toast.success(t('storeSettings.pulled'))
  } finally {
    pulling.value = false
  }
}

function openNewLocalApp() {
  editingSlug.value = ''
  dashboardIconQuery.value = ''
  iconPickerOpen.value = false
  newScreenshotURL.value = ''
  appForm.slug = ''
  appForm.title = ''
  appForm.title_zh = ''
  appForm.tagline = ''
  appForm.tagline_zh = ''
  appForm.description = ''
  appForm.description_zh = ''
  appForm.category = 'utilities'
  appForm.version = 'latest'
  appForm.developer = ''
  appForm.author = storeName.value || ''
  appForm.icon = ''
  appForm.thumbnail = ''
  appForm.screenshots = []
  appForm.architectures = ['amd64', 'arm64']
  appForm.tips = ''
  appForm.fields = []
  appForm.port = ''
  appForm.scheme = 'http'
  appForm.index_path = '/'
  appForm.compose_yaml = 'name: my-app\nservices:\n  app:\n    image: nginx:alpine\n    restart: unless-stopped\n    ports:\n      - "8080:80"\n'
  appModalOpen.value = true
}

function openEditLocalApp(app: LocalAppDetail) {
  editingSlug.value = app.slug
  dashboardIconQuery.value = ''
  iconPickerOpen.value = false
  newScreenshotURL.value = ''
  appForm.slug = app.slug
  appForm.title = app.title
  appForm.title_zh = app.title_zh ?? ''
  appForm.tagline = app.tagline ?? ''
  appForm.tagline_zh = app.tagline_zh ?? ''
  appForm.description = app.description ?? ''
  appForm.description_zh = app.description_zh ?? ''
  appForm.category = app.category || 'utilities'
  appForm.version = app.version ?? 'latest'
  appForm.developer = app.developer ?? ''
  appForm.author = app.author ?? ''
  appForm.icon = app.icon_url ?? ''
  appForm.thumbnail = app.thumbnail_url ?? ''
  appForm.screenshots = [...(app.screenshots ?? [])]
  appForm.architectures = app.architectures && app.architectures.length > 0 ? [...app.architectures] : ['amd64', 'arm64']
  appForm.tips = app.tips ?? ''
  appForm.fields = (app.fields ?? []).map((f) => ({
    key: f.key,
    type: f.type || 'path',
    label_zh: f.label?.zh_cn ?? '',
    label_en: f.label?.en_us ?? '',
    desc_zh: f.description?.zh_cn ?? '',
    default: f.default ?? '',
    placeholder: f.placeholder ?? '',
    required: Boolean(f.required),
  }))
  appForm.port = app.port_map ?? ''
  appForm.scheme = app.scheme || 'http'
  appForm.index_path = app.index_path || '/'
  appForm.compose_yaml = app.compose_yaml
  appModalOpen.value = true
}

async function saveLocalApp() {
  savingApp.value = true
  try {
    const cleanFields = appForm.fields
      .filter((f) => f.key.trim() !== '')
      .map((f) => ({
        key: f.key.trim(),
        type: f.type || 'text',
        label: {
          en_us: f.label_en.trim() || f.label_zh.trim() || f.key.trim(),
          zh_cn: f.label_zh.trim() || f.label_en.trim() || f.key.trim(),
        },
        description: f.desc_zh.trim() ? { zh_cn: f.desc_zh.trim(), en_us: f.desc_zh.trim() } : undefined,
        default: f.default.trim() || undefined,
        placeholder: f.placeholder.trim() || undefined,
        required: f.required,
      }))
    const payload = {
      slug: appForm.slug.trim(),
      title: appForm.title.trim(),
      title_zh: appForm.title_zh.trim() || undefined,
      tagline: appForm.tagline.trim() || undefined,
      tagline_zh: appForm.tagline_zh.trim() || undefined,
      description: appForm.description.trim() || undefined,
      description_zh: appForm.description_zh.trim() || undefined,
      category: appForm.category.trim() || 'utilities',
      version: appForm.version.trim() || undefined,
      developer: appForm.developer.trim() || undefined,
      author: appForm.author.trim() || undefined,
      icon: appForm.icon.startsWith('/api/v1/appstore/assets/') ? undefined : appForm.icon.trim() || undefined,
      thumbnail: appForm.thumbnail.trim() || undefined,
      screenshots: appForm.screenshots.filter((u) => !u.startsWith('/api/v1/appstore/assets/')),
      architectures: appForm.architectures.length > 0 ? appForm.architectures : ['amd64', 'arm64'],
      tips: appForm.tips.trim() || undefined,
      fields: cleanFields.length > 0 ? cleanFields : undefined,
      port: appForm.port.trim() || undefined,
      scheme: appForm.scheme,
      index_path: appForm.index_path.trim() || '/',
      compose_yaml: appForm.compose_yaml,
    }
    const res = editingSlug.value
      ? await apiClient.PUT('/api/v1/appstore/local/{storeId}/apps/{slug}', {
          params: { path: { storeId: storeId.value, slug: editingSlug.value } },
          body: payload,
        })
      : await apiClient.POST('/api/v1/appstore/local/{storeId}/apps', {
          params: { path: { storeId: storeId.value } },
          body: payload,
        })
    if (res.error || !res.data) {
      toast.error(extractApiError(res.error, 'Save failed'))
      return
    }
    localApps.value = (res.data.items ?? []) as LocalAppDetail[]
    appModalOpen.value = false
    await loadInfo()
    toast.success(t('storeSettings.saved'))
  } finally {
    savingApp.value = false
  }
}

async function deleteLocalApp(slug: string) {
  const { data, error } = await apiClient.DELETE('/api/v1/appstore/local/{storeId}/apps/{slug}', {
    params: { path: { storeId: storeId.value, slug } },
  })
  if (error || !data) {
    toast.error(extractApiError(error, 'Delete failed'))
    return
  }
  localApps.value = (data.items ?? []) as LocalAppDetail[]
  await loadInfo()
}

function openPublishModal() {
  publishForm.git_remote = gitRemote.value
  publishForm.git_branch = gitBranch.value || 'main'
  publishForm.message = 'chore: update store index'
  publishOutput.value = ''
  publishModalOpen.value = true
}

async function publishToGit() {
  publishing.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/appstore/local/{storeId}/publish', {
      params: { path: { storeId: storeId.value } },
      body: {
        git_remote: publishForm.git_remote.trim(),
        git_branch: publishForm.git_branch.trim() || 'main',
        message: publishForm.message.trim() || 'chore: update store index',
      },
    })
    if (error || !data) {
      toast.error(extractApiError(error, 'Publish failed'))
      return
    }
    publishOutput.value = data.output || ''
    gitStatus.value = data.git
    gitRemote.value = publishForm.git_remote.trim()
    gitBranch.value = publishForm.git_branch.trim() || 'main'
    await loadInfo()
    toast.success(t('storeSettings.published'))
  } finally {
    publishing.value = false
  }
}

onMounted(async () => {
  loading.value = true
  try {
    await Promise.all([loadInfo(), loadApps(), loadCategories()])
  } finally {
    loading.value = false
  }
})
</script>
