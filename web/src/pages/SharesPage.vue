<template>
  <div class="space-y-5">
    <!-- 顶部协议切换与操作栏 -->
    <section class="fluent-acrylic rounded-2xl p-4 flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2">
        <button
          type="button"
          class="px-4 py-2 rounded-xl text-xs font-medium inline-flex items-center gap-2 transition-colors"
          :class="
            activeTab === 'samba'
              ? 'bg-sky-400 text-slate-950 font-semibold'
              : 'bg-white/6 text-zinc-300 hover:bg-white/12'
          "
          @click="switchTab('samba')"
        >
          <Share2 class="w-4 h-4" />
          <span>Samba 共享 ({{ sambaShares.length }})</span>
        </button>

        <button
          type="button"
          class="px-4 py-2 rounded-xl text-xs font-medium inline-flex items-center gap-2 transition-colors"
          :class="
            activeTab === 'nfs'
              ? 'bg-violet-400 text-slate-950 font-semibold'
              : 'bg-white/6 text-zinc-300 hover:bg-white/12'
          "
          @click="switchTab('nfs')"
        >
          <Network class="w-4 h-4" />
          <span>NFS 导出 ({{ nfsExports.length }})</span>
        </button>
      </div>

      <div class="flex items-center gap-2">
        <button
          v-if="activeTab === 'samba' && sambaEnabled"
          type="button"
          class="px-3.5 py-1.5 rounded-xl bg-sky-500 hover:bg-sky-400 text-slate-950 font-semibold text-xs inline-flex items-center gap-1.5"
          @click="openSambaModal(null)"
        >
          <Plus class="w-3.5 h-3.5" />
          <span>新建 Samba 共享</span>
        </button>

        <button
          v-if="activeTab === 'nfs' && nfsEnabled"
          type="button"
          class="px-3.5 py-1.5 rounded-xl bg-violet-500 hover:bg-violet-400 text-slate-950 font-semibold text-xs inline-flex items-center gap-1.5"
          @click="openNFSModal(null)"
        >
          <Plus class="w-3.5 h-3.5" />
          <span>新建 NFS 导出</span>
        </button>

        <button
          type="button"
          class="p-2 rounded-xl bg-white/6 hover:bg-white/14 text-zinc-300"
          title="刷新状态"
          @click="refreshCurrentTab"
        >
          <RefreshCw class="w-3.5 h-3.5" :class="loading ? 'animate-spin' : ''" />
        </button>
      </div>
    </section>

    <!-- ═══════════ TAB 1: Samba 共享 ═══════════ -->
    <template v-if="activeTab === 'samba'">
      <section v-if="!sambaEnabled && sambaFeature" class="max-w-3xl">
        <FeatureGateCard :feature="sambaFeature" @probed="loadSamba" />
      </section>

      <template v-else>
        <div class="grid grid-cols-1 xl:grid-cols-[1fr_340px] gap-5">
          <!-- Samba 共享列表 -->
          <section class="fluent-acrylic rounded-2xl p-5 space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div>
                <h3 class="text-base font-semibold text-white">Samba (SMB/CIFS) 共享目录</h3>
                <p class="text-xs text-zinc-400 mt-0.5">
                  配置独立托管于 <code class="text-sky-300">/etc/samba/smb.conf.d/mingyue.conf</code>，保存前自动 <code class="text-sky-300">testparm</code> 校验防损坏
                </p>
              </div>
              <span
                class="px-2.5 py-1 rounded-full text-xs font-medium"
                :class="
                  sambaActive
                    ? 'bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/30'
                    : 'bg-amber-500/15 text-amber-300 ring-1 ring-amber-400/30'
                "
              >
                smbd {{ sambaActive ? '● 运行中' : '○ 未运行' }}
              </span>
            </div>

            <div v-if="sambaError" class="rounded-xl bg-rose-500/15 border border-rose-400/30 p-3 text-xs text-rose-200">
              {{ sambaError }}
            </div>

            <div v-if="sambaShares.length === 0" class="py-12 text-center text-sm text-zinc-500">
              尚未创建 Samba 共享，点击右上角「新建 Samba 共享」快速配置
            </div>

            <div v-else class="space-y-3">
              <div
                v-for="sh in sambaShares"
                :key="sh.name"
                class="rounded-2xl bg-black/28 border border-white/8 p-4 space-y-3"
              >
                <div class="flex items-start justify-between gap-3">
                  <div class="space-y-1 min-w-0">
                    <div class="flex flex-wrap items-center gap-2">
                      <span class="text-sm font-semibold text-white">{{ sh.name }}</span>
                      <span
                        class="text-[10px] px-2 py-0.5 rounded-full"
                        :class="sh.enabled ? 'bg-emerald-500/15 text-emerald-300' : 'bg-zinc-700 text-zinc-400'"
                      >
                        {{ sh.enabled ? '已启用' : '已停用' }}
                      </span>
                      <span class="text-[10px] px-2 py-0.5 rounded-full bg-white/8 text-zinc-300">
                        {{ sh.read_only ? '只读' : '可读写' }}
                      </span>
                      <span v-if="sh.guest_ok" class="text-[10px] px-2 py-0.5 rounded-full bg-amber-500/15 text-amber-300">
                        允许访客
                      </span>
                      <span
                        v-if="!sh.managed"
                        class="text-[10px] px-2 py-0.5 rounded-full bg-indigo-500/15 text-indigo-300 ring-1 ring-indigo-400/25"
                      >
                        系统已有 · {{ sambaManageExternal ? '可纳管' : '只读' }}
                      </span>
                    </div>
                    <div class="text-xs font-mono text-zinc-400 truncate">{{ sh.path }}</div>
                    <div v-if="!sh.managed && sh.source_file" class="text-[11px] text-zinc-500 font-mono truncate">
                      来源配置: {{ sh.source_file }}
                    </div>
                    <div v-if="sh.valid_users" class="text-[11px] text-zinc-400">
                      允许访问用户: <code class="text-sky-300">{{ sh.valid_users }}</code>
                    </div>
                  </div>

                  <div class="flex items-center gap-1.5 shrink-0">
                    <template v-if="sh.managed || sambaManageExternal">
                      <button
                        type="button"
                        class="p-1.5 rounded-lg hover:bg-white/12 text-zinc-400 hover:text-white"
                        :title="sh.managed ? '编辑' : '接管至 MingYue 并编辑'"
                        @click="openSambaModal(sh)"
                      >
                        <Pencil class="w-3.5 h-3.5" />
                      </button>
                      <button
                        type="button"
                        class="p-1.5 rounded-lg hover:bg-rose-500/20 text-zinc-400 hover:text-rose-300"
                        :title="sh.managed ? '删除' : '从外部配置中移除'"
                        @click="removeSambaShare(sh)"
                      >
                        <Trash2 class="w-3.5 h-3.5" />
                      </button>
                    </template>
                    <span v-else class="text-[11px] text-zinc-500 px-2 py-1 rounded-lg bg-white/4">
                      只读
                    </span>
                  </div>
                </div>

                <!-- Windows / macOS 一键连接地址 -->
                <div class="flex flex-wrap items-center gap-2 text-[11px]">
                  <button
                    type="button"
                    class="px-2.5 py-1 rounded-lg bg-white/6 hover:bg-white/12 text-sky-300 font-mono inline-flex items-center gap-1.5"
                    @click="copyText(`\\\\${hostIP}\\${sh.name}`)"
                  >
                    <Copy class="w-3 h-3" />
                    <span>\\{{ hostIP }}\{{ sh.name }}</span>
                  </button>
                  <button
                    type="button"
                    class="px-2.5 py-1 rounded-lg bg-white/6 hover:bg-white/12 text-zinc-300 font-mono inline-flex items-center gap-1.5"
                    @click="copyText(`smb://${hostIP}/${sh.name}`)"
                  >
                    <Copy class="w-3 h-3" />
                    <span>smb://{{ hostIP }}/{{ sh.name }}</span>
                  </button>
                </div>
              </div>
            </div>
          </section>

          <!-- Samba 独立访问账号面板 -->
          <aside class="fluent-acrylic rounded-2xl p-5 space-y-4 h-fit">
            <div>
              <h3 class="text-base font-semibold text-white">Samba 访问账号</h3>
              <p class="text-xs text-zinc-400 mt-0.5">
                自动补建无登录权限系统基础账号并设置独立 SMB 密码
              </p>
            </div>

            <form class="space-y-2.5" @submit.prevent="submitSambaUser">
              <input
                v-model="smbUserForm.username"
                required
                placeholder="用户名 (例如 elan 或 media)"
                class="w-full rounded-xl bg-white/6 border border-white/12 px-3 py-2 text-xs text-white focus:outline-none focus:border-sky-400"
              />
              <input
                v-model="smbUserForm.password"
                type="password"
                required
                minlength="4"
                placeholder="设置或重置 SMB 访问密码 (≥4位)"
                class="w-full rounded-xl bg-white/6 border border-white/12 px-3 py-2 text-xs text-white focus:outline-none focus:border-sky-400"
              />
              <button
                type="submit"
                :disabled="savingSmbUser"
                class="w-full py-2 rounded-xl bg-sky-500 hover:bg-sky-400 text-slate-950 font-semibold text-xs disabled:opacity-50"
              >
                {{ savingSmbUser ? '提交中...' : '创建 / 更新 SMB 账号' }}
              </button>
            </form>

            <div class="space-y-1.5 pt-2 border-t border-white/10">
              <div class="text-[11px] text-zinc-500">已有账号 ({{ sambaUsers.length }})</div>
              <div v-if="sambaUsers.length === 0" class="text-xs text-zinc-500 py-2">暂无 Samba 用户</div>
              <div
                v-for="u in sambaUsers"
                :key="u.username"
                class="flex items-center justify-between px-3 py-2 rounded-xl bg-black/25 border border-white/6 text-xs"
              >
                <span class="font-mono text-zinc-100">{{ u.username }}</span>
                <button
                  type="button"
                  class="text-zinc-400 hover:text-rose-300"
                  title="删除 SMB 账号"
                  @click="removeSambaUser(u.username)"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </aside>
        </div>
      </template>
    </template>

    <!-- ═══════════ TAB 2: NFS 导出 ═══════════ -->
    <template v-else>
      <section v-if="!nfsEnabled && nfsFeature" class="max-w-3xl">
        <FeatureGateCard :feature="nfsFeature" @probed="loadNFS" />
      </section>

      <section v-else class="fluent-acrylic rounded-2xl p-5 space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h3 class="text-base font-semibold text-white">NFS 高速网络导出</h3>
            <p class="text-xs text-zinc-400 mt-0.5">
              配置独立托管于 <code class="text-violet-300">/etc/exports.d/mingyue.exports</code>，变更后自动 <code class="text-violet-300">exportfs -ra</code> 热生效
            </p>
          </div>
          <span
            class="px-2.5 py-1 rounded-full text-xs font-medium"
            :class="
              nfsActive
                ? 'bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/30'
                : 'bg-amber-500/15 text-amber-300 ring-1 ring-amber-400/30'
            "
          >
            nfs-server {{ nfsActive ? '● 运行中' : '○ 未运行' }}
          </span>
        </div>

        <div v-if="nfsError" class="rounded-xl bg-rose-500/15 border border-rose-400/30 p-3 text-xs text-rose-200">
          {{ nfsError }}
        </div>

        <div v-if="nfsExports.length === 0" class="py-12 text-center text-sm text-zinc-500">
          尚未创建 NFS 导出，点击右上角「新建 NFS 导出」开始配置
        </div>

        <div v-else class="space-y-3">
          <div
            v-for="ex in nfsExports"
            :key="ex.name"
            class="rounded-2xl bg-black/28 border border-white/8 p-4 space-y-2.5"
          >
            <div class="flex items-start justify-between gap-3">
              <div class="space-y-1 min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-sm font-semibold text-white">{{ ex.name }}</span>
                  <span class="text-[10px] px-2 py-0.5 rounded-full bg-violet-500/15 text-violet-300">
                    允许网段: {{ ex.hosts }}
                  </span>
                  <span class="text-[10px] px-2 py-0.5 rounded-full bg-white/8 text-zinc-300">
                    {{ ex.read_only ? '只读 (ro)' : '可读写 (rw)' }}
                  </span>
                  <span
                    v-if="!ex.managed"
                    class="text-[10px] px-2 py-0.5 rounded-full bg-indigo-500/15 text-indigo-300 ring-1 ring-indigo-400/25"
                  >
                    系统已有 · {{ nfsManageExternal ? '可纳管' : '只读' }}
                  </span>
                </div>
                <div class="text-xs font-mono text-zinc-400">{{ ex.path }}</div>
                <div v-if="!ex.managed && ex.source_file" class="text-[11px] text-zinc-500 font-mono truncate">
                  来源配置: {{ ex.source_file }}
                </div>
              </div>

              <div class="flex items-center gap-1.5 shrink-0">
                <template v-if="ex.managed || nfsManageExternal">
                  <button
                    type="button"
                    class="p-1.5 rounded-lg hover:bg-white/12 text-zinc-400 hover:text-white"
                    :title="ex.managed ? '编辑' : '接管至 MingYue 并编辑'"
                    @click="openNFSModal(ex)"
                  >
                    <Pencil class="w-3.5 h-3.5" />
                  </button>
                  <button
                    type="button"
                    class="p-1.5 rounded-lg hover:bg-rose-500/20 text-zinc-400 hover:text-rose-300"
                    :title="ex.managed ? '删除' : '从外部配置中移除'"
                    @click="removeNFSExport(ex)"
                  >
                    <Trash2 class="w-3.5 h-3.5" />
                  </button>
                </template>
                <span v-else class="text-[11px] text-zinc-500 px-2 py-1 rounded-lg bg-white/4">
                  只读
                </span>
              </div>
            </div>

            <button
              type="button"
              class="px-2.5 py-1 rounded-lg bg-white/6 hover:bg-white/12 text-violet-300 font-mono text-[11px] inline-flex items-center gap-1.5"
              @click="copyText(`sudo mount -t nfs ${hostIP}:${ex.path} /mnt/${ex.name}`)"
            >
              <Copy class="w-3 h-3" />
              <span>sudo mount -t nfs {{ hostIP }}:{{ ex.path }} /mnt/{{ ex.name }}</span>
            </button>
          </div>
        </div>
      </section>
    </template>

    <!-- 弹窗 1：新建/编辑 Samba 共享 -->
    <Teleport to="body">
      <div
        v-if="sambaModalOpen"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/75 backdrop-blur-sm"
        @click.self="sambaModalOpen = false"
      >
        <form
          class="fluent-acrylic w-full max-w-md rounded-2xl p-6 border border-white/15 space-y-4"
          @submit.prevent="submitSambaShare"
        >
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">{{ sambaEditing ? '编辑 Samba 共享' : '新建 Samba 共享' }}</h3>
            <button type="button" class="text-zinc-400 hover:text-white" @click="sambaModalOpen = false">✕</button>
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1">共享名称 *</label>
            <input
              v-model="sambaForm.name"
              required
              :readonly="sambaEditing"
              placeholder="例如 media 或 backup"
              class="w-full rounded-xl bg-white/6 border border-white/12 px-3 py-2 text-xs text-white disabled:opacity-60"
            />
          </div>
          <div>
            <label class="block text-xs text-zinc-400 mb-1">宿主机目录绝对路径 *</label>
            <input
              v-model="sambaForm.path"
              required
              placeholder="/mnt/data/media"
              class="w-full rounded-xl bg-white/6 border border-white/12 px-3 py-2 text-xs font-mono text-white"
            />
          </div>
          <div>
            <label class="block text-xs text-zinc-400 mb-1">允许访问的 SMB 用户名（空格分隔，留空不限）</label>
            <input
              v-model="sambaForm.valid_users"
              placeholder="elan"
              class="w-full rounded-xl bg-white/6 border border-white/12 px-3 py-2 text-xs text-white"
            />
          </div>
          <div class="flex flex-wrap gap-4 text-xs text-zinc-300 pt-1">
            <label class="inline-flex items-center gap-2 cursor-pointer">
              <input v-model="sambaForm.enabled" type="checkbox" class="rounded accent-sky-400 w-4 h-4" />
              <span>启用</span>
            </label>
            <label class="inline-flex items-center gap-2 cursor-pointer">
              <input v-model="sambaForm.browseable" type="checkbox" class="rounded accent-sky-400 w-4 h-4" />
              <span>局域网可见</span>
            </label>
            <label class="inline-flex items-center gap-2 cursor-pointer">
              <input v-model="sambaForm.read_only" type="checkbox" class="rounded accent-sky-400 w-4 h-4" />
              <span>仅只读</span>
            </label>
            <label class="inline-flex items-center gap-2 cursor-pointer">
              <input v-model="sambaForm.guest_ok" type="checkbox" class="rounded accent-sky-400 w-4 h-4" />
              <span>允许访客</span>
            </label>
          </div>
          <div class="flex justify-end gap-2 pt-2 border-t border-white/10">
            <button type="button" class="px-4 py-2 rounded-xl text-xs text-zinc-300 hover:bg-white/10" @click="sambaModalOpen = false">
              取消
            </button>
            <button type="submit" class="px-5 py-2 rounded-xl bg-sky-500 hover:bg-sky-400 text-slate-950 font-semibold text-xs">
              保存并重载 Samba
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <!-- 弹窗 2：新建/编辑 NFS 导出 -->
    <Teleport to="body">
      <div
        v-if="nfsModalOpen"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/75 backdrop-blur-sm"
        @click.self="nfsModalOpen = false"
      >
        <form
          class="fluent-acrylic w-full max-w-md rounded-2xl p-6 border border-white/15 space-y-4"
          @submit.prevent="submitNFSExport"
        >
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">{{ nfsEditing ? '编辑 NFS 导出' : '新建 NFS 导出' }}</h3>
            <button type="button" class="text-zinc-400 hover:text-white" @click="nfsModalOpen = false">✕</button>
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1">导出标识名 *</label>
            <input
              v-model="nfsForm.name"
              required
              :readonly="nfsEditing"
              placeholder="例如 movies"
              class="w-full rounded-xl bg-white/6 border border-white/12 px-3 py-2 text-xs text-white"
            />
          </div>
          <div>
            <label class="block text-xs text-zinc-400 mb-1">宿主机导出目录绝对路径 *</label>
            <input
              v-model="nfsForm.path"
              required
              placeholder="/mnt/data/movies"
              class="w-full rounded-xl bg-white/6 border border-white/12 px-3 py-2 text-xs font-mono text-white"
            />
          </div>
          <div>
            <label class="block text-xs text-zinc-400 mb-1">允许访问的客户端网段 *</label>
            <input
              v-model="nfsForm.hosts"
              required
              placeholder="192.168.100.0/24 或 *"
              class="w-full rounded-xl bg-white/6 border border-white/12 px-3 py-2 text-xs font-mono text-white"
            />
          </div>
          <div class="flex flex-wrap gap-4 text-xs text-zinc-300 pt-1">
            <label class="inline-flex items-center gap-2 cursor-pointer">
              <input v-model="nfsForm.enabled" type="checkbox" class="rounded accent-violet-400 w-4 h-4" />
              <span>启用</span>
            </label>
            <label class="inline-flex items-center gap-2 cursor-pointer">
              <input v-model="nfsForm.read_only" type="checkbox" class="rounded accent-violet-400 w-4 h-4" />
              <span>仅只读 (ro)</span>
            </label>
            <label class="inline-flex items-center gap-2 cursor-pointer">
              <input v-model="nfsForm.root_squash" type="checkbox" class="rounded accent-violet-400 w-4 h-4" />
              <span>启用 root_squash</span>
            </label>
          </div>
          <div class="flex justify-end gap-2 pt-2 border-t border-white/10">
            <button type="button" class="px-4 py-2 rounded-xl text-xs text-zinc-300 hover:bg-white/10" @click="nfsModalOpen = false">
              取消
            </button>
            <button type="submit" class="px-5 py-2 rounded-xl bg-violet-500 hover:bg-violet-400 text-slate-950 font-semibold text-xs">
              保存并重载 NFS
            </button>
          </div>
        </form>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { Copy, Network, Pencil, Plus, RefreshCw, Share2, Trash2 } from 'lucide-vue-next'
import {
  apiClient,
  extractApiError,
  type NFSExport,
  type SambaShare,
  type SambaUser,
} from '@/api/client'
import FeatureGateCard from '@/components/FeatureGateCard.vue'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import { copyToClipboard } from '@/utils/clipboard'

const telemetry = useTelemetryStore()
const toast = useToastStore()

const activeTab = ref<'samba' | 'nfs'>('samba')
const loading = ref(false)
const hostIP = computed(() => window.location.hostname || '127.0.0.1')
const currentOSUser = ref('')

// Samba state
const sambaEnabled = ref(false)
const sambaActive = ref(false)
const sambaManageExternal = ref(false)
const sambaShares = ref<SambaShare[]>([])
const sambaUsers = ref<SambaUser[]>([])
const sambaError = ref('')

// NFS state
const nfsEnabled = ref(false)
const nfsActive = ref(false)
const nfsManageExternal = ref(false)
const nfsExports = ref<NFSExport[]>([])
const nfsError = ref('')

const sambaFeature = computed(() => telemetry.features.find((f) => f.id === 'samba') ?? null)
const nfsFeature = computed(() => telemetry.features.find((f) => f.id === 'nfs') ?? null)

// Samba modals & user form
const sambaModalOpen = ref(false)
const sambaEditing = ref(false)
const sambaForm = reactive<SambaShare>({
  name: '',
  path: '/mnt/',
  comment: '',
  read_only: false,
  guest_ok: false,
  browseable: true,
  valid_users: '',
  enabled: true,
  managed: true,
  source_file: '',
})
const savingSmbUser = ref(false)
const smbUserForm = reactive({ username: '', password: '' })

// NFS modal
const nfsModalOpen = ref(false)
const nfsEditing = ref(false)
const nfsOriginalPath = ref('')
const nfsOriginalHosts = ref('')
const nfsForm = reactive<NFSExport>({
  name: '',
  path: '/mnt/',
  hosts: '192.168.100.0/24',
  read_only: false,
  root_squash: false,
  enabled: true,
  managed: true,
  source_file: '',
})

async function loadSamba() {
  loading.value = true
  try {
    await telemetry.fetchFeatures()
    const { data, error } = await apiClient.GET('/api/v1/storage/samba')
    if (error || !data) {
      toast.error(extractApiError(error, '读取 Samba 状态失败'))
      return
    }
    sambaEnabled.value = data.enabled
    sambaActive.value = data.service_active
    sambaManageExternal.value = data.manage_external
    sambaShares.value = data.shares ?? []
    sambaUsers.value = data.users ?? []
    sambaError.value = data.error_message ?? ''
  } finally {
    loading.value = false
  }
}

async function loadNFS() {
  loading.value = true
  try {
    await telemetry.fetchFeatures()
    const { data, error } = await apiClient.GET('/api/v1/storage/nfs')
    if (error || !data) {
      toast.error(extractApiError(error, '读取 NFS 状态失败'))
      return
    }
    nfsEnabled.value = data.enabled
    nfsActive.value = data.service_active
    nfsManageExternal.value = data.manage_external
    nfsExports.value = data.exports ?? []
    nfsError.value = data.error_message ?? ''
  } finally {
    loading.value = false
  }
}

async function loadAllShares() {
  loading.value = true
  try {
    await telemetry.fetchFeatures()
    const [smbRes, nfsRes, diskRes] = await Promise.all([
      apiClient.GET('/api/v1/storage/samba'),
      apiClient.GET('/api/v1/storage/nfs'),
      apiClient.GET('/api/v1/storage/disks'),
    ])
    if (smbRes.data) {
      sambaEnabled.value = smbRes.data.enabled
      sambaActive.value = smbRes.data.service_active
      sambaManageExternal.value = smbRes.data.manage_external
      sambaShares.value = smbRes.data.shares ?? []
      sambaUsers.value = smbRes.data.users ?? []
      sambaError.value = smbRes.data.error_message ?? ''
    }
    if (nfsRes.data) {
      nfsEnabled.value = nfsRes.data.enabled
      nfsActive.value = nfsRes.data.service_active
      nfsManageExternal.value = nfsRes.data.manage_external
      nfsExports.value = nfsRes.data.exports ?? []
      nfsError.value = nfsRes.data.error_message ?? ''
    }
    if (diskRes.data?.current_os_user) {
      currentOSUser.value = diskRes.data.current_os_user
    }
  } finally {
    loading.value = false
  }
}

async function refreshCurrentTab() {
  if (activeTab.value === 'samba') await loadSamba()
  else await loadNFS()
}

function switchTab(tab: 'samba' | 'nfs') {
  activeTab.value = tab
  refreshCurrentTab()
}

function openSambaModal(existing: SambaShare | null) {
  sambaEditing.value = !!existing
  if (existing) {
    Object.assign(sambaForm, {
      ...existing,
      source_file: existing.source_file ?? '',
    })
  } else {
    Object.assign(sambaForm, {
      name: '',
      path: '/mnt/',
      comment: '',
      read_only: false,
      guest_ok: false,
      browseable: true,
      valid_users: currentOSUser.value || '',
      enabled: true,
      managed: true,
      source_file: '',
    })
  }
  sambaModalOpen.value = true
}

async function submitSambaShare() {
  const { error } = await apiClient.POST('/api/v1/storage/samba/shares', {
    body: { ...sambaForm },
  })
  if (error) {
    toast.error(extractApiError(error, '保存 Samba 共享失败'))
    return
  }
  toast.success(`Samba 共享 [${sambaForm.name}] 已保存并热重载`)
  sambaModalOpen.value = false
  await loadSamba()
}

async function removeSambaShare(sh: SambaShare) {
  const tip = sh.managed
    ? `确认移除 Samba 共享 [${sh.name}] 吗？（不会删除目录内文件）`
    : `确认从外部配置文件 (${sh.source_file}) 中移除共享 [${sh.name}] 吗？（首次修改前会自动生成 .mingyue.bak 备份）`
  if (!window.confirm(tip)) return
  const { error } = await apiClient.DELETE('/api/v1/storage/samba/shares/{name}', {
    params: {
      path: { name: sh.name },
      query: sh.managed ? {} : { source_file: sh.source_file },
    },
  })
  if (error) {
    toast.error(extractApiError(error, '删除共享失败'))
    return
  }
  toast.success(`已删除 Samba 共享 [${sh.name}]`)
  await loadSamba()
}

async function submitSambaUser() {
  savingSmbUser.value = true
  try {
    const { error } = await apiClient.POST('/api/v1/storage/samba/users', {
      body: { username: smbUserForm.username.trim(), password: smbUserForm.password },
    })
    smbUserForm.password = ''
    if (error) {
      toast.error(extractApiError(error, '设置 Samba 账号失败'))
      return
    }
    toast.success(`Samba 账号 ${smbUserForm.username} 已就绪`)
    smbUserForm.username = ''
    await loadSamba()
  } finally {
    savingSmbUser.value = false
  }
}

async function removeSambaUser(username: string) {
  if (!window.confirm(`确认移除 Samba 访问账号 [${username}] 吗？`)) return
  const { error } = await apiClient.DELETE('/api/v1/storage/samba/users/{username}', {
    params: { path: { username } },
  })
  if (error) {
    toast.error(extractApiError(error, '删除 Samba 账号失败'))
    return
  }
  toast.success(`已删除 Samba 账号 ${username}`)
  await loadSamba()
}

function openNFSModal(existing: NFSExport | null) {
  nfsEditing.value = !!existing
  if (existing) {
    nfsOriginalPath.value = existing.path
    nfsOriginalHosts.value = existing.hosts
    Object.assign(nfsForm, {
      ...existing,
      source_file: existing.source_file ?? '',
    })
  } else {
    nfsOriginalPath.value = ''
    nfsOriginalHosts.value = ''
    Object.assign(nfsForm, {
      name: '',
      path: '/mnt/',
      hosts: '192.168.100.0/24',
      read_only: false,
      root_squash: false,
      enabled: true,
      managed: true,
      source_file: '',
    })
  }
  nfsModalOpen.value = true
}

async function submitNFSExport() {
  const { error } = await apiClient.POST('/api/v1/storage/nfs/exports', {
    body: {
      ...nfsForm,
      original_path: nfsOriginalPath.value || undefined,
      original_hosts: nfsOriginalHosts.value || undefined,
    },
  })
  if (error) {
    toast.error(extractApiError(error, '保存 NFS 导出失败'))
    return
  }
  toast.success(`NFS 导出 [${nfsForm.name}] 已热重载生效`)
  nfsModalOpen.value = false
  await loadNFS()
}

async function removeNFSExport(ex: NFSExport) {
  const tip = ex.managed
    ? `确认删除 NFS 导出 [${ex.name}] 吗？`
    : `确认从外部配置文件 (${ex.source_file}) 中移除导出 [${ex.path} -> ${ex.hosts}] 吗？（首次修改前会自动备份 .mingyue.bak）`
  if (!window.confirm(tip)) return
  const { error } = await apiClient.DELETE('/api/v1/storage/nfs/exports/{name}', {
    params: {
      path: { name: ex.name },
      query: ex.managed ? {} : { source_file: ex.source_file, path: ex.path, hosts: ex.hosts },
    },
  })
  if (error) {
    toast.error(extractApiError(error, '删除 NFS 导出失败'))
    return
  }
  toast.success(`已移除 NFS 导出 [${ex.name}]`)
  await loadNFS()
}

async function copyText(text: string) {
  const ok = await copyToClipboard(text)
  if (ok) {
    toast.success(`已复制: ${text}`)
  } else {
    toast.info(`复制受限，请手动复制: ${text}`)
  }
}

// SSE 实时感知终端 sudo mingyue feature enable samba / nfs 自动解锁页面
watch(
  () => telemetry.featuresTick,
  () => {
    refreshCurrentTab()
  },
)

onMounted(() => {
  loadAllShares()
})
</script>
