<template>
  <div
    class="fluent-acrylic rounded-3xl overflow-hidden flex border border-white/12 relative"
    :class="inAppModal ? 'flex-1 h-full min-h-[420px]' : 'h-[calc(100vh-175px)] min-h-[560px]'"
    @dragover.prevent="dragActive = true"
    @dragleave.self="dragActive = false"
    @drop.prevent="handleDrop"
  >
    <!-- 全区拖拽上传高亮层 -->
    <div
      v-if="dragActive"
      class="absolute inset-0 z-40 bg-sky-950/70 backdrop-blur-md flex items-center justify-center pointer-events-none"
    >
      <div class="fluent-acrylic rounded-3xl px-10 py-8 border-2 border-dashed border-sky-400 text-center space-y-2">
        <Upload class="w-10 h-10 text-sky-300 mx-auto" />
        <p class="text-base font-semibold text-white">
          松开即发送到「{{ activeTopic?.name || '当前主题' }}」
        </p>
        <p class="text-xs text-zinc-300">支持图片、视频与 GB 级大文件流式落盘</p>
      </div>
    </div>

    <!-- 左侧：主题列表栏 (Recent Topics + Archived) -->
    <aside
      class="w-64 lg:w-72 shrink-0 border-r border-white/8 bg-black/25 flex flex-col"
      :class="mobileSidebarOpen ? 'flex absolute inset-y-0 left-0 z-30 bg-[#0d1019]/95 backdrop-blur-xl' : 'hidden md:flex'"
    >
      <!-- 品牌头 + 新建主题按钮 -->
      <div class="p-4 flex items-center justify-between border-b border-white/8">
        <div class="text-base font-semibold text-white tracking-tight">主题</div>

        <button
          type="button"
          title="新建主题（如：日常、工作、素材）"
          class="w-8 h-8 rounded-xl bg-white/8 hover:bg-sky-500 hover:text-slate-950 text-zinc-200 flex items-center justify-center transition-colors"
          @click="openCreateTopicModal"
        >
          <Plus class="w-4 h-4" />
        </button>
      </div>

      <!-- 活跃主题列表 -->
      <div class="flex-1 overflow-y-auto p-3 space-y-4">
        <div class="space-y-1.5">
          <div class="px-2 text-[10px] font-semibold uppercase tracking-widest text-zinc-500">
            最近主题 ({{ activeTopics.length }})
          </div>

          <button
            v-for="tp in activeTopics"
            :key="tp.id"
            type="button"
            class="w-full flex items-center gap-3 px-3 py-2.5 rounded-2xl text-left transition-all"
            :class="
              tp.id === activeTopicId
                ? 'bg-gradient-to-r from-sky-500/22 to-blue-600/14 ring-1 ring-sky-400/40 shadow-lg shadow-sky-950/30'
                : 'hover:bg-white/6'
            "
            @click="selectTopic(tp.id)"
          >
            <div
              class="w-9 h-9 rounded-xl flex items-center justify-center shrink-0"
              :class="
                tp.id === activeTopicId
                  ? 'bg-sky-500 text-slate-950 shadow-md shadow-sky-500/30'
                  : 'bg-white/8 text-zinc-300'
              "
            >
              <component :is="topicIconComponent(tp.icon)" class="w-4 h-4" />
            </div>

            <div class="min-w-0 flex-1">
              <div class="flex items-center justify-between gap-2">
                <span
                  class="text-sm font-medium truncate"
                  :class="tp.id === activeTopicId ? 'text-sky-200' : 'text-zinc-100'"
                >
                  {{ tp.name }}
                </span>
                <span class="text-[10px] text-zinc-500 shrink-0">
                  {{ tp.last_message_at ? formatShortTime(tp.last_message_at) : '' }}
                </span>
              </div>
              <div
                class="text-[11px] truncate mt-0.5"
                :class="tp.id === activeTopicId ? 'text-sky-300/80' : 'text-zinc-400'"
              >
                {{ tp.last_preview || (tp.id === activeTopicId ? '当前活跃会话' : '暂无消息') }}
              </div>
            </div>
          </button>
        </div>

        <!-- 已归档主题折叠分组 -->
        <div v-if="archivedTopics.length > 0" class="space-y-1.5 pt-2 border-t border-white/8">
          <button
            type="button"
            class="w-full flex items-center justify-between px-2 py-1.5 rounded-xl text-xs text-zinc-400 hover:text-zinc-200 hover:bg-white/5 transition-colors"
            @click="showArchived = !showArchived"
          >
            <span class="inline-flex items-center gap-2">
              <Archive class="w-3.5 h-3.5" />
              <span>已归档主题 ({{ archivedTopics.length }})</span>
            </span>
            <ChevronDown
              class="w-3.5 h-3.5 transition-transform"
              :class="showArchived ? 'rotate-180' : ''"
            />
          </button>

          <div v-if="showArchived" class="space-y-1 pl-1">
            <button
              v-for="tp in archivedTopics"
              :key="tp.id"
              type="button"
              class="w-full flex items-center gap-2.5 px-3 py-2 rounded-xl text-left text-xs transition-colors"
              :class="
                tp.id === activeTopicId
                  ? 'bg-sky-500/18 text-sky-200 ring-1 ring-sky-400/35'
                  : 'text-zinc-400 hover:bg-white/6 hover:text-zinc-200'
              "
              @click="selectTopic(tp.id)"
            >
              <component :is="topicIconComponent(tp.icon)" class="w-3.5 h-3.5 shrink-0" />
              <span class="truncate flex-1">{{ tp.name }}</span>
              <span class="text-[10px] text-zinc-500">{{ tp.message_count }}</span>
            </button>
          </div>
        </div>
      </div>

      <!-- 底部存储路径提示 -->
      <div class="p-3 border-t border-white/8 text-[11px] text-zinc-500 flex items-center gap-2">
        <FolderOpen class="w-3.5 h-3.5 text-zinc-400 shrink-0" />
        <span class="truncate font-mono" :title="storageDir">{{ storageDir || '~/Anydrop' }}</span>
      </div>
    </aside>

    <!-- 中间：主题聊天室主视图 -->
    <section class="flex-1 flex flex-col min-w-0 bg-black/10 relative">
      <!-- 顶部聊天室 Header -->
      <header class="px-5 py-3.5 border-b border-white/8 flex items-center justify-between gap-3 bg-black/15">
        <div class="flex items-center gap-3 min-w-0">
          <button
            type="button"
            class="md:hidden p-2 rounded-xl bg-white/8 text-zinc-200"
            @click="mobileSidebarOpen = !mobileSidebarOpen"
          >
            <Menu class="w-4 h-4" />
          </button>
          <div class="min-w-0">
            <div class="flex items-center gap-2">
              <h2 class="text-base font-semibold text-white truncate">
                {{ activeTopic?.name || '默认空间' }}
              </h2>
              <span
                v-if="activeTopic?.archived"
                class="text-[10px] px-2 py-0.5 rounded-full bg-amber-500/18 text-amber-300"
              >
                已归档
              </span>
            </div>
            <div class="text-[11px] text-zinc-400 tracking-wide truncate">
              STORAGE TOPIC · {{ messages.length }} 条记录
              <span v-if="activeTopic?.description"> · {{ activeTopic.description }}</span>
            </div>
          </div>
        </div>

        <!-- 右上角操作区：Select 多选 / 检索与分类抽屉 / 主题菜单 -->
        <div class="flex items-center gap-1.5 shrink-0 relative">
          <button
            type="button"
            class="px-3 py-1.5 rounded-xl text-xs inline-flex items-center gap-1.5 transition-colors"
            :class="
              selectMode
                ? 'bg-sky-500 text-slate-950 font-semibold'
                : 'bg-white/6 hover:bg-white/12 text-zinc-200'
            "
            @click="toggleSelectMode"
          >
            <CheckSquare class="w-3.5 h-3.5" />
            <span>{{ selectMode ? `完成 (${selectedIds.size})` : '多选' }}</span>
          </button>

          <button
            type="button"
            title="主题内分类检索与定位跳转"
            class="px-3 py-1.5 rounded-xl text-xs inline-flex items-center gap-1.5 transition-colors"
            :class="
              searchDrawerOpen
                ? 'bg-sky-500/22 text-sky-200 ring-1 ring-sky-400/40'
                : 'bg-white/6 hover:bg-white/12 text-zinc-200'
            "
            @click="toggleSearchDrawer"
          >
            <Search class="w-3.5 h-3.5" />
            <span class="hidden sm:inline">检索与媒体</span>
          </button>

          <button
            type="button"
            title="主题设置"
            class="p-2 rounded-xl bg-white/6 hover:bg-white/12 text-zinc-300"
            @click="topicMenuOpen = !topicMenuOpen"
          >
            <MoreVertical class="w-4 h-4" />
          </button>

          <!-- 主题下拉菜单 -->
          <div
            v-if="topicMenuOpen && activeTopic"
            class="absolute right-0 top-11 z-30 w-44 fluent-acrylic rounded-xl p-1.5 border border-white/15 shadow-2xl text-xs space-y-0.5"
          >
            <button
              type="button"
              class="w-full flex items-center gap-2 px-3 py-2 rounded-lg text-zinc-200 hover:bg-white/10 text-left"
              @click="openEditTopicModal"
            >
              <Pencil class="w-3.5 h-3.5 text-sky-300" />
              <span>重命名 / 编辑主题</span>
            </button>
            <button
              v-if="!activeTopic.is_default"
              type="button"
              class="w-full flex items-center gap-2 px-3 py-2 rounded-lg text-zinc-200 hover:bg-white/10 text-left"
              @click="toggleArchiveTopic"
            >
              <Archive class="w-3.5 h-3.5 text-amber-300" />
              <span>{{ activeTopic.archived ? '取消归档' : '归档此主题' }}</span>
            </button>
            <div class="my-1 border-t border-white/10" />
            <button
              type="button"
              class="w-full flex items-center gap-2 px-3 py-2 rounded-lg text-amber-300 hover:bg-amber-500/15 text-left"
              @click="openDangerConfirm('clear')"
            >
              <Eraser class="w-3.5 h-3.5" />
              <span>清空全部历史内容</span>
            </button>
            <button
              v-if="!activeTopic.is_default"
              type="button"
              class="w-full flex items-center gap-2 px-3 py-2 rounded-lg text-rose-300 hover:bg-rose-500/20 text-left"
              @click="openDangerConfirm('delete')"
            >
              <Trash2 class="w-3.5 h-3.5" />
              <span>删除此主题</span>
            </button>
          </div>
        </div>
      </header>

      <!-- 多选批量操作条 -->
      <div
        v-if="selectMode"
        class="px-5 py-2.5 bg-sky-500/12 border-b border-sky-400/25 flex items-center justify-between gap-3 text-xs"
      >
        <div class="text-sky-200">已选择 {{ selectedIds.size }} 条消息</div>
        <div class="flex items-center gap-2">
          <button
            type="button"
            class="px-3 py-1 rounded-lg bg-white/8 hover:bg-white/15 text-zinc-200"
            @click="selectAllMessages"
          >
            全选本主题
          </button>
          <button
            type="button"
            :disabled="selectedIds.size === 0"
            class="px-3 py-1 rounded-lg bg-rose-500/25 hover:bg-rose-500/40 text-rose-200 disabled:opacity-40"
            @click="batchDeleteSelected"
          >
            批量删除 ({{ selectedIds.size }})
          </button>
        </div>
      </div>

      <!-- 中间可滚动聊天时间流 -->
      <div
        ref="chatScrollRef"
        class="flex-1 overflow-y-auto px-5 py-5 space-y-5"
        @click="topicMenuOpen = false"
      >
        <div v-if="loadingMessages && messages.length === 0" class="py-16 text-center text-sm text-zinc-400">
          正在加载主题记录...
        </div>

        <div
          v-else-if="messages.length === 0"
          class="h-full flex flex-col items-center justify-center text-center space-y-3 py-12"
        >
          <div class="w-14 h-14 rounded-2xl bg-sky-500/15 border border-sky-400/25 flex items-center justify-center">
            <MessageSquare class="w-7 h-7 text-sky-300" />
          </div>
          <div class="space-y-1">
            <p class="text-sm font-medium text-zinc-200">
              「{{ activeTopic?.name || '默认空间' }}」还没有任何消息
            </p>
            <p class="text-xs text-zinc-400">
              在下方输入文字/链接，直接 Ctrl+V 粘贴截图，或将任意文件拖入聊天窗开始传输
            </p>
          </div>
        </div>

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
            class="mt-3 rounded accent-sky-400 w-4 h-4 shrink-0 cursor-pointer"
            @change="toggleMessageSelect(msg.id)"
          />

          <div class="max-w-xl w-full space-y-1.5">
            <!-- 聊天气泡主体 -->
            <div
              class="rounded-2xl overflow-hidden transition-all duration-500 border"
              :class="[
                highlightedId === msg.id
                  ? 'ring-2 ring-sky-400 border-sky-300 shadow-[0_0_32px_rgba(56,189,248,0.45)] scale-[1.01]'
                  : msg.pinned
                    ? 'border-amber-400/40'
                    : 'border-sky-400/25',
                msg.kind === 'image' || msg.kind === 'video'
                  ? 'bg-gradient-to-br from-sky-500/22 via-blue-600/20 to-indigo-700/22 p-2.5'
                  : 'bg-gradient-to-br from-sky-500/20 via-blue-600/18 to-indigo-700/20 px-4 py-3.5',
              ]"
            >
              <!-- 图片气泡（呼应参考图：顶部大图 + 底部文件名/大小/下载按钮条） -->
              <template v-if="msg.kind === 'image'">
                <img
                  :src="`/api/v1/anydrop/messages/${msg.id}/raw`"
                  :alt="msg.file_name"
                  class="w-full max-h-80 object-cover rounded-xl bg-black/40 cursor-zoom-in"
                  @click="lightboxUrl = `/api/v1/anydrop/messages/${msg.id}/raw`"
                />
                <div class="flex items-center justify-between gap-3 pt-2.5 px-1.5">
                  <div class="flex items-center gap-2.5 min-w-0">
                    <div class="w-8 h-8 rounded-lg bg-white/12 flex items-center justify-center shrink-0">
                      <ImageIcon class="w-4 h-4 text-sky-200" />
                    </div>
                    <div class="min-w-0">
                      <div class="text-xs font-medium text-white truncate">{{ msg.file_name }}</div>
                      <div class="text-[11px] text-sky-200/75">{{ formatBytes(msg.file_size) }}</div>
                    </div>
                  </div>
                  <a
                    :href="`/api/v1/anydrop/messages/${msg.id}/raw?download=1`"
                    title="下载原图"
                    class="p-2 rounded-xl bg-white/10 hover:bg-white/20 text-white shrink-0"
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
                    <div class="w-8 h-8 rounded-lg bg-white/12 flex items-center justify-center shrink-0">
                      <Film class="w-4 h-4 text-sky-200" />
                    </div>
                    <div class="min-w-0">
                      <div class="text-xs font-medium text-white truncate">{{ msg.file_name }}</div>
                      <div class="text-[11px] text-sky-200/75">{{ formatBytes(msg.file_size) }}</div>
                    </div>
                  </div>
                  <a
                    :href="`/api/v1/anydrop/messages/${msg.id}/raw?download=1`"
                    title="下载视频"
                    class="p-2 rounded-xl bg-white/10 hover:bg-white/20 text-white shrink-0"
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
                <div class="flex items-center gap-2 text-sm font-semibold text-white group-hover/link:text-sky-200">
                  <ExternalLink class="w-4 h-4 text-sky-300 shrink-0" />
                  <span class="truncate">{{ msg.link_title || msg.content }}</span>
                </div>
                <p v-if="msg.link_desc" class="text-xs text-sky-100/80 line-clamp-2 leading-relaxed">
                  {{ msg.link_desc }}
                </p>
                <div class="text-[11px] font-mono text-sky-200/70 truncate">{{ msg.content }}</div>
              </a>

              <!-- 通用文件附件气泡 -->
              <div v-else-if="msg.kind === 'file'" class="flex items-center justify-between gap-3">
                <div class="flex items-center gap-3 min-w-0">
                  <div class="w-10 h-10 rounded-xl bg-white/12 flex items-center justify-center shrink-0">
                    <FileText class="w-5 h-5 text-sky-200" />
                  </div>
                  <div class="min-w-0">
                    <div class="text-sm font-medium text-white truncate">{{ msg.file_name }}</div>
                    <div class="text-xs text-sky-200/75">{{ formatBytes(msg.file_size) }}</div>
                  </div>
                </div>
                <a
                  :href="`/api/v1/anydrop/messages/${msg.id}/raw?download=1`"
                  class="p-2 rounded-xl bg-white/12 hover:bg-white/22 text-white shrink-0"
                  title="下载文件"
                >
                  <Download class="w-4 h-4" />
                </a>
              </div>

              <!-- 纯文本聊天气泡 -->
              <pre
                v-else
                class="text-sm text-white/95 whitespace-pre-wrap break-words font-sans leading-relaxed"
              >{{ msg.content }}</pre>
            </div>

            <!-- 气泡下方时间戳 + 设备来源 + 悬浮快捷操作 -->
            <div class="flex items-center justify-between gap-2 px-1 text-[11px] text-zinc-500">
              <div class="flex items-center gap-1.5">
                <span class="w-1.5 h-1.5 rounded-full bg-sky-400/70" />
                <span>{{ formatFullTime(msg.created_at) }}</span>
                <span v-if="msg.device_label">· {{ msg.device_label }}</span>
                <span v-if="msg.pinned" class="text-amber-300 font-medium">· ★ 已置顶</span>
              </div>

              <div class="flex items-center gap-0.5 opacity-0 group-hover:opacity-100 transition-opacity">
                <button
                  v-if="msg.content"
                  type="button"
                  title="复制文字"
                  class="p-1 rounded-lg hover:bg-white/10 text-zinc-400 hover:text-white"
                  @click="copyText(msg.content)"
                >
                  <Copy class="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  :title="msg.pinned ? '取消置顶' : '置顶收藏'"
                  class="p-1 rounded-lg hover:bg-white/10"
                  :class="msg.pinned ? 'text-amber-400' : 'text-zinc-400 hover:text-white'"
                  @click="togglePin(msg)"
                >
                  <Pin class="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  title="删除"
                  class="p-1 rounded-lg hover:bg-rose-500/20 text-zinc-400 hover:text-rose-300"
                  @click="deleteSingleMessage(msg)"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 底部悬浮毛玻璃输入栏（呼应参考图底部圆角输入胶囊） -->
      <footer class="p-4 pt-2">
        <div v-if="uploading" class="mb-2 px-2 space-y-1">
          <div class="flex justify-between text-xs text-sky-300">
            <span>正在流式上传附件到「{{ activeTopic?.name }}」({{ uploadPercent }}%)...</span>
          </div>
          <div class="h-1.5 w-full rounded-full bg-white/10 overflow-hidden">
            <div
              class="h-full rounded-full bg-gradient-to-r from-sky-400 to-blue-500 transition-all"
              :style="{ width: `${uploadPercent}%` }"
            />
          </div>
        </div>

        <div
          class="fluent-card rounded-2xl px-3 py-2 flex items-end gap-2 border border-white/12 shadow-xl"
        >
          <div class="flex items-center gap-1 pb-0.5 shrink-0">
            <button
              type="button"
              title="发送图片或视频"
              class="p-2 rounded-xl hover:bg-white/10 text-zinc-300 hover:text-sky-300 transition-colors"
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
              class="p-2 rounded-xl hover:bg-white/10 text-zinc-300 hover:text-sky-300 transition-colors"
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
            placeholder="输入文字或链接，粘贴截图 (Ctrl+V)，或拖入文件到聊天窗... (Ctrl+Enter 发送)"
            class="flex-1 bg-transparent text-sm text-white placeholder-zinc-500 py-2 px-1 focus:outline-none resize-none max-h-32 leading-relaxed"
            @keydown.ctrl.enter.prevent="sendText"
            @keydown.meta.enter.prevent="sendText"
            @paste="handlePaste"
          />

          <button
            type="button"
            :disabled="sending || !draftText.trim()"
            title="发送 (Ctrl + Enter)"
            class="w-9 h-9 rounded-xl bg-gradient-to-br from-sky-400 to-blue-600 hover:from-sky-300 hover:to-blue-500 text-slate-950 flex items-center justify-center shrink-0 shadow-md shadow-sky-500/25 transition-all disabled:opacity-35"
            @click="sendText"
          >
            <ArrowUp class="w-4 h-4 stroke-[2.5]" />
          </button>
        </div>
      </footer>
    </section>

    <!-- 右侧滑出抽屉：当前主题检索 + 分类选项卡 + 点击精准跳转定位 -->
    <aside
      v-if="searchDrawerOpen"
      class="w-80 lg:w-96 shrink-0 border-l border-white/10 bg-[#0c0f18]/92 backdrop-blur-xl flex flex-col"
    >
      <div class="p-4 border-b border-white/8 flex items-center justify-between gap-2">
        <div>
          <div class="text-sm font-semibold text-white">主题检索与归类</div>
          <div class="text-[11px] text-zinc-400">
            在「{{ activeTopic?.name }}」中搜索，点击结果直达聊天位置
          </div>
        </div>
        <button
          type="button"
          class="p-1.5 rounded-lg hover:bg-white/10 text-zinc-400 hover:text-white"
          @click="searchDrawerOpen = false"
        >
          ✕
        </button>
      </div>

      <!-- 搜索框 + 分类选项卡 -->
      <div class="p-3.5 border-b border-white/8 space-y-3">
        <div class="relative">
          <Search class="w-3.5 h-3.5 text-zinc-400 absolute left-3 top-1/2 -translate-y-1/2" />
          <input
            ref="searchInputRef"
            v-model="drawerQuery"
            type="text"
            placeholder="输入关键字搜索消息或文件名..."
            class="w-full rounded-xl bg-white/6 border border-white/12 pl-9 pr-3 py-2 text-xs text-white placeholder-zinc-500 focus:outline-none focus:border-sky-400"
          />
        </div>

        <div class="flex flex-wrap gap-1.5">
          <button
            v-for="tab in filterTabs"
            :key="tab.value"
            type="button"
            class="px-2.5 py-1 rounded-full text-[11px] font-medium transition-colors"
            :class="
              drawerFilter === tab.value
                ? 'bg-sky-400 text-slate-950'
                : 'bg-white/6 text-zinc-300 hover:bg-white/12'
            "
            @click="drawerFilter = tab.value"
          >
            {{ tab.label }}
          </button>
        </div>

        <!-- 按日期检索 -->
        <div class="space-y-2 pt-2 border-t border-white/8">
          <div class="flex items-center justify-between text-[11px] text-zinc-400">
            <span class="inline-flex items-center gap-1">
              <Calendar class="w-3 h-3 text-sky-400" />
              <span>按日期检索</span>
            </span>
            <button
              v-if="drawerDatePreset !== 'all' || drawerDate"
              type="button"
              class="text-sky-300 hover:text-sky-200"
              @click="clearDateFilter"
            >
              重置日期
            </button>
          </div>

          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="preset in datePresets"
              :key="preset.value"
              type="button"
              class="px-2.5 py-1 rounded-full text-[11px] transition-colors"
              :class="
                drawerDatePreset === preset.value && !drawerDate
                  ? 'bg-violet-400 text-slate-950 font-medium'
                  : 'bg-white/6 text-zinc-300 hover:bg-white/12'
              "
              @click="selectDatePreset(preset.value)"
            >
              {{ preset.label }}
            </button>
          </div>

          <div class="flex items-center gap-1.5">
            <input
              v-model="drawerDate"
              type="date"
              class="flex-1 rounded-xl bg-white/6 border border-white/12 px-3 py-1.5 text-xs text-white [color-scheme:dark] focus:outline-none focus:border-sky-400"
              @change="onExactDatePicked"
            />
            <button
              v-if="drawerDate"
              type="button"
              class="px-2.5 py-1.5 rounded-xl bg-white/8 hover:bg-white/15 text-[11px] text-zinc-300 shrink-0"
              @click="clearDateFilter"
            >
              清除
            </button>
          </div>
        </div>
      </div>

      <!-- 检索结果列表 / 媒体网格 -->
      <div class="flex-1 overflow-y-auto p-3 space-y-2">
        <div v-if="drawerLoading" class="py-10 text-center text-xs text-zinc-400">
          正在按日期检索历史记录...
        </div>
        <div v-else-if="drawerResults.length === 0" class="py-12 text-center text-xs text-zinc-500">
          当前主题下没有匹配的内容
        </div>

        <!-- 图片分类采用双列缩略图网格 -->
        <div v-else-if="drawerFilter === 'image'" class="grid grid-cols-2 gap-2">
          <button
            v-for="item in drawerResults"
            :key="item.id"
            type="button"
            class="group relative rounded-xl overflow-hidden border border-white/10 hover:border-sky-400/60 bg-black/40 aspect-square text-left"
            @click="jumpToMessage(item.id)"
          >
            <img
              :src="`/api/v1/anydrop/messages/${item.id}/raw`"
              :alt="item.file_name"
              class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-200"
            />
            <div
              class="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/85 via-black/40 to-transparent p-2"
            >
              <div class="text-[10px] text-white truncate">{{ item.file_name }}</div>
              <div class="text-[9px] text-zinc-300">{{ formatShortTime(item.created_at) }}</div>
            </div>
          </button>
        </div>

        <!-- 文本 / 链接 / 视频 / 文件 / 全部：结果卡片列表，点击直达聊天位置 -->
        <button
          v-else
          v-for="item in drawerResults"
          :key="item.id"
          type="button"
          class="w-full rounded-xl bg-white/5 hover:bg-sky-500/15 border border-white/8 hover:border-sky-400/35 p-3 text-left transition-all space-y-1.5"
          @click="jumpToMessage(item.id)"
        >
          <div class="flex items-center justify-between gap-2 text-[10px]">
            <span class="px-1.5 py-0.5 rounded bg-white/10 text-sky-300 font-medium">
              {{ kindLabel(item.kind) }}
            </span>
            <span class="text-zinc-500">{{ formatFullTime(item.created_at) }}</span>
          </div>

          <div class="text-xs text-zinc-100 line-clamp-2 break-all leading-relaxed">
            {{ item.file_name || item.link_title || item.content }}
          </div>

          <div class="text-[10px] text-sky-400/90 flex items-center justify-between">
            <span>{{ item.file_size ? formatBytes(item.file_size) : item.device_label }}</span>
            <span>跳转定位 →</span>
          </div>
        </button>
      </div>
    </aside>

    <!-- 新建 / 编辑主题弹窗 -->
    <Teleport to="body">
      <div
        v-if="topicModalOpen"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/72 backdrop-blur-sm"
        @click.self="topicModalOpen = false"
      >
        <form
          class="fluent-acrylic w-full max-w-md rounded-2xl p-6 border border-white/15 space-y-4"
          @submit.prevent="saveTopic"
        >
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">
              {{ editingTopic ? '编辑主题' : '新建快传主题' }}
            </h3>
            <button type="button" class="text-zinc-400 hover:text-white" @click="topicModalOpen = false">
              ✕
            </button>
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1">主题名称 *</label>
            <input
              v-model="topicForm.name"
              required
              placeholder="例如：日常、工作、素材收集、手机相册"
              class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2 text-sm text-white focus:outline-none focus:border-sky-400"
            />
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1">主题备注说明</label>
            <input
              v-model="topicForm.description"
              placeholder="简短说明此主题用途"
              class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2 text-sm text-white focus:outline-none focus:border-sky-400"
            />
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1.5">主题图标</label>
            <div class="grid grid-cols-5 gap-2">
              <button
                v-for="opt in topicIconOptions"
                :key="opt.value"
                type="button"
                class="p-2.5 rounded-xl border flex flex-col items-center gap-1 text-[11px] transition-colors"
                :class="
                  topicForm.icon === opt.value
                    ? 'bg-sky-500/20 border-sky-400 text-sky-200'
                    : 'bg-white/5 border-white/8 text-zinc-400 hover:bg-white/10'
                "
                @click="topicForm.icon = opt.value"
              >
                <component :is="opt.comp" class="w-4 h-4" />
                <span>{{ opt.label }}</span>
              </button>
            </div>
          </div>

          <div class="flex justify-end gap-2 pt-2 border-t border-white/10">
            <button
              type="button"
              class="px-4 py-2 rounded-xl text-xs text-zinc-300 hover:bg-white/10"
              @click="topicModalOpen = false"
            >
              取消
            </button>
            <button
              type="submit"
              :disabled="savingTopic"
              class="px-5 py-2 rounded-xl bg-sky-500 hover:bg-sky-400 text-slate-950 font-semibold text-xs disabled:opacity-50"
            >
              {{ savingTopic ? '保存中...' : '保存主题' }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <!-- 删除主题 / 清空历史 二次确认弹窗 -->
    <Teleport to="body">
      <div
        v-if="dangerModal.open && activeTopic"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/75 backdrop-blur-sm"
        @click.self="dangerModal.open = false"
      >
        <div class="fluent-acrylic w-full max-w-md rounded-2xl p-6 border border-rose-400/30 space-y-4">
          <div class="flex items-start gap-3">
            <div class="w-10 h-10 rounded-xl bg-rose-500/20 border border-rose-400/35 flex items-center justify-center shrink-0">
              <AlertTriangle class="w-5 h-5 text-rose-300" />
            </div>
            <div class="space-y-1">
              <h3 class="text-base font-semibold text-white">
                {{ dangerModal.mode === 'delete' ? `永久删除主题「${activeTopic.name}」` : `清空「${activeTopic.name}」全部历史记录` }}
              </h3>
              <p class="text-xs text-zinc-300 leading-relaxed">
                <template v-if="dangerModal.mode === 'delete'">
                  此操作将彻底删除主题 <strong class="text-white">{{ activeTopic.name }}</strong>，并同时永久删除其包含的全部
                  <strong class="text-rose-300">{{ messages.length }} 条历史消息</strong> 以及所有已上传的磁盘图片、视频与附件文件，且无法恢复。
                </template>
                <template v-else>
                  此操作将保留主题 <strong class="text-white">{{ activeTopic.name }}</strong>，但会永久删除该主题内的全部
                  <strong class="text-rose-300">{{ messages.length }} 条历史消息</strong> 以及关联的磁盘附件文件，且无法恢复。
                </template>
              </p>
            </div>
          </div>

          <div class="flex justify-end gap-2 pt-2 border-t border-white/10">
            <button
              type="button"
              :disabled="dangerModal.busy"
              class="px-4 py-2 rounded-xl text-xs text-zinc-300 hover:bg-white/10"
              @click="dangerModal.open = false"
            >
              取消
            </button>
            <button
              type="button"
              :disabled="dangerModal.busy"
              class="px-5 py-2 rounded-xl bg-rose-500 hover:bg-rose-400 text-white font-semibold text-xs disabled:opacity-50"
              @click="confirmDangerAction"
            >
              {{
                dangerModal.busy
                  ? '正在清理...'
                  : dangerModal.mode === 'delete'
                    ? '确认删除主题与全部历史'
                    : '确认清空全部历史'
              }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 图片全屏灯箱 -->
    <Teleport to="body">
      <div
        v-if="lightboxUrl"
        class="fixed inset-0 z-50 bg-black/88 backdrop-blur-sm flex items-center justify-center p-4 cursor-zoom-out"
        @click="lightboxUrl = ''"
      >
        <img :src="lightboxUrl" class="max-h-[92vh] max-w-[94vw] rounded-2xl shadow-2xl" />
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, inject, nextTick, onMounted, reactive, ref, watch, type Component } from 'vue'
import {
  AlertTriangle,
  Archive,
  ArrowUp,
  BookOpen,
  Briefcase,
  Calendar,
  CheckSquare,
  ChevronDown,
  Copy,
  Download,
  Eraser,
  ExternalLink,
  FileText,
  Film,
  FolderOpen,
  Home,
  Image as ImageIcon,
  Menu,
  MessageSquare,
  MoreVertical,
  Paperclip,
  Pencil,
  Pin,
  Plus,
  Search,
  Sparkles,
  Trash2,
  Upload,
} from 'lucide-vue-next'
import {
  apiClient,
  extractApiError,
  uploadMultipartWithProgress,
  type AnydropMessage,
  type AnydropTopic,
} from '@/api/client'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import { formatBytes } from '@/utils/format'
import { copyToClipboard } from '@/utils/clipboard'

const inAppModal = inject<boolean>('inAppModal', false)
const telemetry = useTelemetryStore()
const toast = useToastStore()

const topics = ref<AnydropTopic[]>([])
const activeTopicId = ref<number>(1)
const storageDir = ref('')
const showArchived = ref(false)
const mobileSidebarOpen = ref(false)
const topicMenuOpen = ref(false)

const messages = ref<AnydropMessage[]>([])
const loadingMessages = ref(false)
const chatScrollRef = ref<HTMLElement | null>(null)
const messageRefs = new Map<number, HTMLElement>()
const highlightedId = ref<number | null>(null)
let highlightTimer: ReturnType<typeof setTimeout> | null = null

// 发送区状态
const draftText = ref('')
const sending = ref(false)
const uploading = ref(false)
const uploadPercent = ref(0)
const dragActive = ref(false)
const mediaInputRef = ref<HTMLInputElement | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)
const lightboxUrl = ref('')

// 多选模式
const selectMode = ref(false)
const selectedIds = ref<Set<number>>(new Set())

// 右侧主题检索与归类抽屉
const searchDrawerOpen = ref(false)
const searchInputRef = ref<HTMLInputElement | null>(null)
const drawerQuery = ref('')
const drawerFilter = ref<'all' | 'pinned' | 'text' | 'link' | 'image' | 'video' | 'file'>('all')
const drawerDatePreset = ref<'all' | 'today' | '7d' | '30d'>('all')
const drawerDate = ref('')
const drawerLoading = ref(false)
const drawerRemoteMessages = ref<AnydropMessage[] | null>(null)

const datePresets: { value: typeof drawerDatePreset.value; label: string }[] = [
  { value: 'all', label: '全部日期' },
  { value: 'today', label: '今天' },
  { value: '7d', label: '近 7 天' },
  { value: '30d', label: '近 30 天' },
]

// 删除主题 / 清空历史二次确认弹窗
const dangerModal = reactive({
  open: false,
  mode: 'delete' as 'delete' | 'clear',
  busy: false,
})

const filterTabs: { value: typeof drawerFilter.value; label: string }[] = [
  { value: 'all', label: '全部' },
  { value: 'pinned', label: '置顶' },
  { value: 'text', label: '文字' },
  { value: 'link', label: '链接' },
  { value: 'image', label: '图片' },
  { value: 'video', label: '视频' },
  { value: 'file', label: '文件' },
]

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
    if (error || !data) {
      toast.error(extractApiError(error, '按日期检索失败'))
      return
    }
    drawerRemoteMessages.value = data.messages ?? []
  } finally {
    drawerLoading.value = false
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

async function scrollToBottom(smooth = false) {
  await nextTick()
  const el = chatScrollRef.value
  if (!el) return
  el.scrollTo({
    top: el.scrollHeight,
    behavior: smooth ? 'smooth' : 'auto',
  })
}

function jumpToMessage(msgId: number) {
  const targetEl = messageRefs.get(msgId)
  if (!targetEl) {
    toast.info('未在当前视图中找到该消息')
    return
  }
  targetEl.scrollIntoView({ behavior: 'smooth', block: 'center' })
  highlightedId.value = msgId
  if (highlightTimer) clearTimeout(highlightTimer)
  highlightTimer = setTimeout(() => {
    highlightedId.value = null
  }, 2400)
}

async function loadTopics() {
  const { data, error } = await apiClient.GET('/api/v1/anydrop/topics')
  if (error || !data) {
    toast.error(extractApiError(error, '加载主题列表失败'))
    return
  }
  storageDir.value = data.storage_dir
  topics.value = data.topics ?? []
  if (topics.value.length > 0 && !topics.value.some((t) => t.id === activeTopicId.value)) {
    activeTopicId.value = topics.value[0]!.id
  }
}

async function loadTopicMessages(autoScrollBottom = false) {
  loadingMessages.value = true
  try {
    const { data, error } = await apiClient.GET('/api/v1/anydrop/messages', {
      params: {
        query: {
          topic_id: activeTopicId.value,
          kind: 'all',
          limit: 300,
        },
      },
    })
    if (error || !data) {
      toast.error(extractApiError(error, '加载主题消息失败'))
      return
    }
    messages.value = data.messages ?? []
    if (autoScrollBottom) {
      await scrollToBottom(false)
    }
  } finally {
    loadingMessages.value = false
  }
}

async function selectTopic(id: number) {
  activeTopicId.value = id
  mobileSidebarOpen.value = false
  topicMenuOpen.value = false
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

function selectAllMessages() {
  selectedIds.value = new Set(messages.value.map((m) => m.id))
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

async function toggleSearchDrawer() {
  searchDrawerOpen.value = !searchDrawerOpen.value
  if (searchDrawerOpen.value) {
    await nextTick()
    searchInputRef.value?.focus()
  }
}

async function sendText() {
  const text = draftText.value.trim()
  if (!text) return
  sending.value = true
  try {
    const { error } = await apiClient.POST('/api/v1/anydrop/messages', {
      body: { topic_id: activeTopicId.value, content: text },
    })
    if (error) {
      toast.error(extractApiError(error, '发送失败'))
      return
    }
    draftText.value = ''
    await Promise.all([loadTopics(), loadTopicMessages(true)])
  } finally {
    sending.value = false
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

function openDangerConfirm(mode: 'delete' | 'clear') {
  topicMenuOpen.value = false
  if (!activeTopic.value) return
  if (mode === 'delete' && activeTopic.value.is_default) return
  dangerModal.mode = mode
  dangerModal.open = true
}

async function confirmDangerAction() {
  if (!activeTopic.value) return
  dangerModal.busy = true
  try {
    if (dangerModal.mode === 'delete') {
      const { error } = await apiClient.DELETE('/api/v1/anydrop/topics/{id}', {
        params: { path: { id: activeTopic.value.id }, query: { delete_files: true } },
      })
      if (error) {
        toast.error(extractApiError(error, '删除主题失败'))
        return
      }
      toast.success(`已永久删除主题「${activeTopic.value.name}」及全部历史内容`)
      dangerModal.open = false
      clearDateFilter()
      await loadTopics()
      await loadTopicMessages(true)
    } else {
      const { data, error } = await apiClient.DELETE('/api/v1/anydrop/topics/{id}/messages', {
        params: { path: { id: activeTopic.value.id }, query: { delete_files: true } },
      })
      if (error) {
        toast.error(extractApiError(error, '清空历史内容失败'))
        return
      }
      toast.success(`已清空 ${data?.deleted ?? 0} 条历史记录与关联附件`)
      dangerModal.open = false
      clearDateFilter()
      await loadTopics()
      await loadTopicMessages(true)
    }
  } finally {
    dangerModal.busy = false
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
    await Promise.all([loadTopics(), loadTopicMessages(true)])
  },
)

onMounted(async () => {
  await loadTopics()
  await loadTopicMessages(true)
})
</script>
