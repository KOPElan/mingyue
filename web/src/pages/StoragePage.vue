<template>
  <div class="space-y-5">
    <!-- 顶部标签切换与刷新 -->
    <section class="fluent-acrylic rounded-2xl p-4 flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2">
        <button
          type="button"
          class="px-4 py-2 rounded-xl text-xs font-medium inline-flex items-center gap-2 transition-colors"
          :class="
            activeTab === 'disks'
              ? 'bg-emerald-400 text-slate-950 font-semibold'
              : 'bg-white/6 text-zinc-300 hover:bg-white/12'
          "
          @click="switchTab('disks')"
        >
          <HardDrive class="w-4 h-4" />
          <span>磁盘与挂载 ({{ mounts.length }})</span>
        </button>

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
          v-if="activeTab === 'disks' && diskFeatureEnabled"
          type="button"
          class="px-3.5 py-1.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-semibold text-xs inline-flex items-center gap-1.5"
          @click="openMountModal()"
        >
          <Plus class="w-3.5 h-3.5" />
          <span>新建挂载</span>
        </button>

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

    <!-- ═══════════ TAB 1: 磁盘与挂载 ═══════════ -->
    <template v-if="activeTab === 'disks'">
      <!-- 若 disk 特权未解锁，保留只读查看的同时提示如何解锁挂载/SMART/休眠 -->
      <section v-if="!diskFeatureEnabled && diskFeature" class="max-w-3xl">
        <FeatureGateCard :feature="diskFeature" @probed="loadDisks" />
      </section>

      <!-- 物理磁盘与分区树 -->
      <section class="fluent-acrylic rounded-2xl p-5 space-y-4">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-base font-semibold text-white">物理磁盘与分区拓扑</h3>
            <p class="text-xs text-zinc-400 mt-0.5">
              块设备结构只读查看免特权；SMART 健康检测、休眠待机与挂载变更由 <code class="text-emerald-300">disk</code> 特权模块受控执行
            </p>
          </div>
          <span class="text-xs text-zinc-400">{{ devices.length }} 个顶层设备</span>
        </div>

        <div v-if="devices.length === 0" class="py-10 text-center text-sm text-zinc-500">
          未检测到物理块设备
        </div>

        <div v-else class="space-y-3">
          <div
            v-for="dev in devices"
            :key="dev.path"
            class="rounded-2xl bg-black/28 border border-white/8 p-4 space-y-3"
          >
            <!-- 整盘信息头 -->
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div class="flex items-center gap-3 min-w-0">
                <div
                  class="w-10 h-10 rounded-xl bg-emerald-500/15 border border-emerald-400/25 flex items-center justify-center shrink-0"
                >
                  <HardDrive class="w-5 h-5 text-emerald-300" />
                </div>
                <div class="min-w-0">
                  <div class="flex flex-wrap items-center gap-2">
                    <span class="text-sm font-semibold text-white font-mono">{{ dev.path }}</span>
                    <span class="text-[11px] px-2 py-0.5 rounded bg-white/8 text-zinc-300">
                      {{ formatBytes(dev.size_bytes) }}
                    </span>
                    <span
                      v-if="dev.removable"
                      class="text-[10px] px-2 py-0.5 rounded-full bg-amber-500/15 text-amber-300"
                    >
                      可移动设备
                    </span>
                  </div>
                  <div class="text-xs text-zinc-400 truncate mt-0.5">
                    {{ dev.model || '标准块设备' }}
                    <span v-if="dev.serial" class="text-zinc-500"> · SN: {{ dev.serial }}</span>
                  </div>
                </div>
              </div>

              <div class="flex items-center gap-2">
                <button
                  v-if="diskFeatureEnabled && dev.type === 'disk'"
                  type="button"
                  class="px-3 py-1.5 rounded-xl bg-white/8 hover:bg-white/15 text-xs text-sky-300 inline-flex items-center gap-1.5"
                  @click="openSmartModal(dev.path)"
                >
                  <Activity class="w-3.5 h-3.5" />
                  <span>SMART 健康</span>
                </button>
                <button
                  v-if="diskFeatureEnabled && dev.type === 'disk'"
                  type="button"
                  class="px-3 py-1.5 rounded-xl bg-white/8 hover:bg-white/15 text-xs text-amber-300 inline-flex items-center gap-1.5"
                  @click="openPowerModal(dev.path)"
                >
                  <Moon class="w-3.5 h-3.5" />
                  <span>电源 / 休眠</span>
                </button>
                <button
                  v-if="diskFeatureEnabled && !dev.mount_point && (dev.children ?? []).length === 0"
                  type="button"
                  class="px-3 py-1.5 rounded-xl bg-emerald-500/20 hover:bg-emerald-500/35 text-emerald-200 text-xs"
                  @click="openMountModal(dev.path, dev.fs_type)"
                >
                  挂载
                </button>
              </div>
            </div>

            <!-- 子分区表格 -->
            <div v-if="(dev.children ?? []).length > 0" class="overflow-x-auto pt-1">
              <table class="w-full text-left text-xs">
                <thead class="text-zinc-500 border-b border-white/8">
                  <tr>
                    <th class="py-2 pr-3 font-medium">分区设备</th>
                    <th class="py-2 px-3 font-medium">文件系统</th>
                    <th class="py-2 px-3 font-medium">容量 / 已用</th>
                    <th class="py-2 px-3 font-medium">挂载路径</th>
                    <th class="py-2 pl-3 font-medium text-right">操作</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-white/6 text-zinc-200">
                  <tr v-for="part in dev.children ?? []" :key="part.path" class="hover:bg-white/4">
                    <td class="py-2.5 pr-3 font-mono text-zinc-100">
                      {{ part.path }}
                      <span v-if="part.label" class="text-[10px] text-zinc-400 ml-1">({{ part.label }})</span>
                    </td>
                    <td class="py-2.5 px-3 font-mono text-zinc-400">{{ part.fs_type || '-' }}</td>
                    <td class="py-2.5 px-3">
                      <div class="flex items-center gap-2">
                        <span>{{ formatBytes(part.size_bytes) }}</span>
                        <template v-if="part.mount_point">
                          <div class="w-16 h-1.5 rounded-full bg-white/10 overflow-hidden">
                            <div
                              class="h-full bg-emerald-400"
                              :style="{ width: `${Math.min(100, part.used_percent)}%` }"
                            />
                          </div>
                          <span class="text-zinc-400">{{ part.used_percent }}%</span>
                        </template>
                      </div>
                    </td>
                    <td class="py-2.5 px-3 font-mono text-sky-300">{{ part.mount_point || '未挂载' }}</td>
                    <td class="py-2.5 pl-3 text-right">
                      <button
                        v-if="diskFeatureEnabled && !part.mount_point && part.fs_type"
                        type="button"
                        class="px-2.5 py-1 rounded-lg bg-emerald-500/20 hover:bg-emerald-500/35 text-emerald-200 text-xs"
                        @click="openMountModal(part.path, part.fs_type)"
                      >
                        挂载
                      </button>
                      <button
                        v-else-if="diskFeatureEnabled && part.mount_point && isRemovableMount(part.mount_point)"
                        type="button"
                        class="px-2.5 py-1 rounded-lg bg-rose-500/20 hover:bg-rose-500/35 text-rose-200 text-xs"
                        @click="handleUmount(part.mount_point, true)"
                      >
                        卸载
                      </button>
                      <span v-else class="text-zinc-500 text-[11px]">系统分区</span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </section>

      <!-- 当前活跃挂载点（含本地/CIFS/NFS） -->
      <section class="fluent-acrylic rounded-2xl p-5 space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="text-base font-semibold text-white">当前活跃挂载点 (本地 / CIFS / NFS)</h3>
          <span class="text-xs text-zinc-400">{{ mounts.length }} 个挂载点</span>
        </div>

        <div class="overflow-x-auto">
          <table class="w-full text-left text-xs">
            <thead class="text-zinc-400 border-b border-white/10">
              <tr>
                <th class="py-2.5 pr-3 font-medium">类型</th>
                <th class="py-2.5 px-3 font-medium">挂载源</th>
                <th class="py-2.5 px-3 font-medium">挂载路径</th>
                <th class="py-2.5 px-3 font-medium">空间占用</th>
                <th class="py-2.5 px-3 font-medium">开机持久化</th>
                <th class="py-2.5 pl-3 font-medium text-right">操作</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-white/6 text-zinc-200">
              <tr v-for="m in mounts" :key="m.mount_point" class="hover:bg-white/4">
                <td class="py-2.5 pr-3">
                  <span
                    class="px-2 py-0.5 rounded-full text-[10px] font-medium uppercase"
                    :class="{
                      'bg-emerald-500/15 text-emerald-300': m.kind === 'local',
                      'bg-sky-500/15 text-sky-300': m.kind === 'cifs',
                      'bg-violet-500/15 text-violet-300': m.kind === 'nfs',
                    }"
                  >
                    {{ m.kind }} ({{ m.fs_type }})
                  </span>
                </td>
                <td class="py-2.5 px-3 font-mono text-zinc-300 max-w-xs truncate">{{ m.source }}</td>
                <td class="py-2.5 px-3 font-mono text-sky-300">{{ m.mount_point }}</td>
                <td class="py-2.5 px-3 text-zinc-300 whitespace-nowrap">
                  {{ formatBytes(m.used_bytes) }} / {{ formatBytes(m.total_bytes) }} ({{ m.used_percent }}%)
                </td>
                <td class="py-2.5 px-3">
                  <span :class="m.persistent ? 'text-emerald-400' : 'text-zinc-500'">
                    {{ m.persistent ? '✔ 已写入 fstab' : '临时挂载' }}
                  </span>
                </td>
                <td class="py-2.5 pl-3 text-right">
                  <button
                    v-if="diskFeatureEnabled && isRemovableMount(m.mount_point)"
                    type="button"
                    class="px-2.5 py-1 rounded-lg bg-rose-500/20 hover:bg-rose-500/35 text-rose-200 text-xs"
                    @click="handleUmount(m.mount_point, m.persistent)"
                  >
                    卸载
                  </button>
                  <span v-else class="text-zinc-500 text-[11px]">受保护</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </template>

    <!-- ═══════════ TAB 2: Samba 共享 ═══════════ -->
    <template v-else-if="activeTab === 'samba'">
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
                    </div>
                    <div class="text-xs font-mono text-zinc-400 truncate">{{ sh.path }}</div>
                    <div v-if="sh.valid_users" class="text-[11px] text-zinc-400">
                      允许访问用户: <code class="text-sky-300">{{ sh.valid_users }}</code>
                    </div>
                  </div>

                  <div class="flex items-center gap-1.5 shrink-0">
                    <button
                      type="button"
                      class="p-1.5 rounded-lg hover:bg-white/12 text-zinc-400 hover:text-white"
                      title="编辑"
                      @click="openSambaModal(sh)"
                    >
                      <Pencil class="w-3.5 h-3.5" />
                    </button>
                    <button
                      type="button"
                      class="p-1.5 rounded-lg hover:bg-rose-500/20 text-zinc-400 hover:text-rose-300"
                      title="删除"
                      @click="removeSambaShare(sh.name)"
                    >
                      <Trash2 class="w-3.5 h-3.5" />
                    </button>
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

    <!-- ═══════════ TAB 3: NFS 导出 ═══════════ -->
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
                </div>
                <div class="text-xs font-mono text-zinc-400">{{ ex.path }}</div>
              </div>

              <div class="flex items-center gap-1.5 shrink-0">
                <button
                  type="button"
                  class="p-1.5 rounded-lg hover:bg-white/12 text-zinc-400 hover:text-white"
                  @click="openNFSModal(ex)"
                >
                  <Pencil class="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  class="p-1.5 rounded-lg hover:bg-rose-500/20 text-zinc-400 hover:text-rose-300"
                  @click="removeNFSExport(ex.name)"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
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

    <!-- ═══════════ 弹窗 1：新建挂载向导 ═══════════ -->
    <Teleport to="body">
      <div
        v-if="mountModalOpen"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/75 backdrop-blur-sm"
        @click.self="mountModalOpen = false"
      >
        <form
          class="fluent-acrylic w-full max-w-lg rounded-2xl p-6 border border-white/15 space-y-4"
          @submit.prevent="submitMount"
        >
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">新建磁盘 / 网络存储挂载</h3>
            <button type="button" class="text-zinc-400 hover:text-white" @click="mountModalOpen = false">✕</button>
          </div>

          <div class="grid grid-cols-3 gap-2">
            <button
              v-for="k in (['local', 'cifs', 'nfs'] as const)"
              :key="k"
              type="button"
              class="py-2 rounded-xl text-xs font-medium border transition-colors"
              :class="
                mountForm.kind === k
                  ? 'bg-emerald-500/20 border-emerald-400 text-emerald-200'
                  : 'bg-white/5 border-white/10 text-zinc-400 hover:bg-white/10'
              "
              @click="mountForm.kind = k"
            >
              {{ k === 'local' ? '本地磁盘' : k === 'cifs' ? 'CIFS / SMB' : 'NFS 共享' }}
            </button>
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1">
              {{ mountForm.kind === 'local' ? '块设备或 UUID *' : mountForm.kind === 'cifs' ? 'SMB 共享地址 *' : 'NFS 导出地址 *' }}
            </label>
            <input
              v-model="mountForm.source"
              required
              :placeholder="
                mountForm.kind === 'local'
                  ? '/dev/sdb1 或 UUID=...'
                  : mountForm.kind === 'cifs'
                    ? '//192.168.100.10/media'
                    : '192.168.100.10:/srv/media'
              "
              class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2 text-xs font-mono text-white focus:outline-none focus:border-emerald-400"
            />
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label class="block text-xs text-zinc-400 mb-1">挂载目标目录 *</label>
              <input
                v-model="mountForm.mount_point"
                required
                placeholder="/mnt/data"
                class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2 text-xs font-mono text-white focus:outline-none focus:border-emerald-400"
              />
            </div>
            <div v-if="mountForm.kind === 'local'">
              <label class="block text-xs text-zinc-400 mb-1">文件系统 (留空 auto)</label>
              <input
                v-model="mountForm.fs_type"
                placeholder="ext4 / xfs / btrfs / ntfs3"
                class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2 text-xs font-mono text-white focus:outline-none focus:border-emerald-400"
              />
            </div>
          </div>

          <div v-if="mountForm.kind === 'cifs'" class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-xs text-zinc-400 mb-1">SMB 用户名 (留空访客)</label>
              <input
                v-model="mountForm.username"
                class="w-full rounded-xl bg-white/6 border border-white/12 px-3 py-2 text-xs text-white"
              />
            </div>
            <div>
              <label class="block text-xs text-zinc-400 mb-1">SMB 密码 (安全写入 0600 文件)</label>
              <input
                v-model="mountForm.password"
                type="password"
                class="w-full rounded-xl bg-white/6 border border-white/12 px-3 py-2 text-xs text-white"
              />
            </div>
          </div>

          <div class="space-y-2 pt-1 text-xs text-zinc-300">
            <label class="flex items-center gap-2 cursor-pointer">
              <input v-model="mountForm.persistent" type="checkbox" class="rounded accent-emerald-400 w-4 h-4" />
              <span>开机自动挂载（安全写入 <code>/etc/fstab</code> MingYue 隔离托管块）</span>
            </label>
            <label v-if="currentOSUser" class="flex items-center gap-2 cursor-pointer">
              <input v-model="mountForm.alignOwner" type="checkbox" class="rounded accent-emerald-400 w-4 h-4" />
              <span>自动授权目录给当前账号 <code class="text-emerald-300">{{ currentOSUser }}</code>（文件管理器可直接写入）</span>
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
              <input v-model="mountForm.read_only" type="checkbox" class="rounded accent-emerald-400 w-4 h-4" />
              <span>以只读模式 (ro) 挂载</span>
            </label>
          </div>

          <div class="flex justify-end gap-2 pt-3 border-t border-white/10">
            <button type="button" class="px-4 py-2 rounded-xl text-xs text-zinc-300 hover:bg-white/10" @click="mountModalOpen = false">
              取消
            </button>
            <button
              type="submit"
              :disabled="submittingMount"
              class="px-5 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-semibold text-xs disabled:opacity-50"
            >
              {{ submittingMount ? '挂载中...' : '确认挂载' }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <!-- ═══════════ 弹窗 2：SMART 健康详情 ═══════════ -->
    <Teleport to="body">
      <div
        v-if="smartModalOpen"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/75 backdrop-blur-sm"
        @click.self="smartModalOpen = false"
      >
        <div class="fluent-acrylic w-full max-w-2xl max-h-[85vh] rounded-2xl border border-white/15 flex flex-col overflow-hidden">
          <div class="flex items-center justify-between px-5 py-3.5 border-b border-white/10">
            <h3 class="text-sm font-semibold text-white">SMART 健康检测 · {{ smartDevice }}</h3>
            <button type="button" class="text-zinc-400 hover:text-white" @click="smartModalOpen = false">✕</button>
          </div>

          <div class="flex-1 overflow-auto p-5 space-y-4">
            <div v-if="smartLoading" class="py-10 text-center text-sm text-zinc-400">正在读取磁盘 SMART 传感器数据...</div>
            <div v-else-if="smartError" class="rounded-xl bg-amber-500/15 border border-amber-400/30 p-4 text-xs text-amber-200">
              {{ smartError }}
            </div>
            <template v-else-if="smartData">
              <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 text-xs">
                <div class="rounded-xl bg-black/30 p-3 border border-white/6">
                  <div class="text-zinc-400">总体健康</div>
                  <div class="text-base font-semibold mt-1" :class="smartData.health_ok ? 'text-emerald-400' : 'text-rose-400'">
                    {{ smartData.health_ok ? '✔ 健康' : '⚠ 异常警告' }}
                  </div>
                </div>
                <div class="rounded-xl bg-black/30 p-3 border border-white/6">
                  <div class="text-zinc-400">当前温度</div>
                  <div class="text-base font-semibold text-white mt-1">{{ smartData.temperature_c || '-' }} ℃</div>
                </div>
                <div class="rounded-xl bg-black/30 p-3 border border-white/6">
                  <div class="text-zinc-400">累计通电</div>
                  <div class="text-base font-semibold text-white mt-1">{{ smartData.power_on_hours }} 小时</div>
                </div>
                <div class="rounded-xl bg-black/30 p-3 border border-white/6">
                  <div class="text-zinc-400">通电次数</div>
                  <div class="text-base font-semibold text-white mt-1">{{ smartData.power_cycles }} 次</div>
                </div>
              </div>

              <div v-if="(smartData.attributes ?? []).length > 0" class="overflow-x-auto">
                <table class="w-full text-left text-xs">
                  <thead class="text-zinc-400 border-b border-white/10">
                    <tr>
                      <th class="py-2 pr-3">ID</th>
                      <th class="py-2 px-3">指标名称</th>
                      <th class="py-2 px-3">当前值</th>
                      <th class="py-2 pl-3">原始值 (Raw)</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-white/6 text-zinc-200 font-mono">
                    <tr v-for="attr in smartData.attributes ?? []" :key="attr.id + attr.name">
                      <td class="py-2 pr-3 text-zinc-400">{{ attr.id }}</td>
                      <td class="py-2 px-3">{{ attr.name }}</td>
                      <td class="py-2 px-3">{{ attr.value }}</td>
                      <td class="py-2 pl-3 text-sky-300">{{ attr.raw }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </template>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- ═══════════ 弹窗 3：磁盘电源休眠 ═══════════ -->
    <Teleport to="body">
      <div
        v-if="powerModalOpen"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/75 backdrop-blur-sm"
        @click.self="powerModalOpen = false"
      >
        <div class="fluent-acrylic w-full max-w-sm rounded-2xl p-6 border border-white/15 space-y-4">
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">磁盘电源管理 · {{ powerDevice }}</h3>
            <button type="button" class="text-zinc-400 hover:text-white" @click="powerModalOpen = false">✕</button>
          </div>

          <div class="rounded-xl bg-black/30 border border-white/8 p-4 text-center space-y-1">
            <div class="text-xs text-zinc-400">当前硬盘电源状态</div>
            <div class="text-lg font-semibold text-sky-300 font-mono">{{ powerMode || '读取中...' }}</div>
          </div>

          <div class="grid grid-cols-2 gap-2.5">
            <button
              type="button"
              class="py-2 rounded-xl bg-amber-500/20 hover:bg-amber-500/35 text-amber-200 text-xs font-medium"
              @click="triggerPowerAction('standby')"
            >
              立即停转待机 (Standby)
            </button>
            <button
              type="button"
              class="py-2 rounded-xl bg-white/8 hover:bg-white/15 text-zinc-200 text-xs font-medium"
              @click="triggerPowerAction('sleep')"
            >
              深度睡眠 (Sleep)
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- ═══════════ 弹窗 4：新建/编辑 Samba 共享 ═══════════ -->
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

    <!-- ═══════════ 弹窗 5：新建/编辑 NFS 导出 ═══════════ -->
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
import {
  Activity,
  Copy,
  HardDrive,
  Moon,
  Network,
  Pencil,
  Plus,
  RefreshCw,
  Share2,
  Trash2,
} from 'lucide-vue-next'
import {
  apiClient,
  extractApiError,
  type BlockDevice,
  type MountInfo,
  type NFSExport,
  type SambaShare,
  type SambaUser,
  type SmartInfo,
} from '@/api/client'
import FeatureGateCard from '@/components/FeatureGateCard.vue'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import { formatBytes } from '@/utils/format'

const telemetry = useTelemetryStore()
const toast = useToastStore()

const activeTab = ref<'disks' | 'samba' | 'nfs'>('disks')
const loading = ref(false)
const hostIP = computed(() => window.location.hostname || '127.0.0.1')

// Disk state
const diskFeatureEnabled = ref(false)
const currentOSUser = ref('')
const devices = ref<BlockDevice[]>([])
const mounts = ref<MountInfo[]>([])

// Samba state
const sambaEnabled = ref(false)
const sambaActive = ref(false)
const sambaShares = ref<SambaShare[]>([])
const sambaUsers = ref<SambaUser[]>([])
const sambaError = ref('')

// NFS state
const nfsEnabled = ref(false)
const nfsActive = ref(false)
const nfsExports = ref<NFSExport[]>([])
const nfsError = ref('')

const diskFeature = computed(() => telemetry.features.find((f) => f.id === 'disk') ?? null)
const sambaFeature = computed(() => telemetry.features.find((f) => f.id === 'samba') ?? null)
const nfsFeature = computed(() => telemetry.features.find((f) => f.id === 'nfs') ?? null)

// Mount modal
const mountModalOpen = ref(false)
const submittingMount = ref(false)
const mountForm = reactive({
  kind: 'local' as 'local' | 'cifs' | 'nfs',
  source: '',
  mount_point: '/mnt/data',
  fs_type: '',
  username: '',
  password: '',
  persistent: true,
  read_only: false,
  alignOwner: true,
})

// SMART modal
const smartModalOpen = ref(false)
const smartDevice = ref('')
const smartLoading = ref(false)
const smartError = ref('')
const smartData = ref<SmartInfo | null>(null)

// Power modal
const powerModalOpen = ref(false)
const powerDevice = ref('')
const powerMode = ref('')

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
})
const savingSmbUser = ref(false)
const smbUserForm = reactive({ username: '', password: '' })

// NFS modal
const nfsModalOpen = ref(false)
const nfsEditing = ref(false)
const nfsForm = reactive<NFSExport>({
  name: '',
  path: '/mnt/',
  hosts: '192.168.100.0/24',
  read_only: false,
  root_squash: false,
  enabled: true,
})

function isRemovableMount(mp: string): boolean {
  return mp.startsWith('/mnt/') || mp.startsWith('/media/') || mp.startsWith('/srv/')
}

async function loadDisks() {
  loading.value = true
  try {
    await telemetry.fetchFeatures()
    const { data, error } = await apiClient.GET('/api/v1/storage/disks')
    if (error || !data) {
      toast.error(extractApiError(error, '读取磁盘列表失败'))
      return
    }
    diskFeatureEnabled.value = data.disk_feature_enabled
    currentOSUser.value = data.current_os_user
    devices.value = data.devices ?? []
    mounts.value = data.mounts ?? []
  } finally {
    loading.value = false
  }
}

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
    nfsExports.value = data.exports ?? []
    nfsError.value = data.error_message ?? ''
  } finally {
    loading.value = false
  }
}

async function refreshCurrentTab() {
  if (activeTab.value === 'disks') await loadDisks()
  else if (activeTab.value === 'samba') await loadSamba()
  else await loadNFS()
}

function switchTab(tab: 'disks' | 'samba' | 'nfs') {
  activeTab.value = tab
  refreshCurrentTab()
}

function openMountModal(source = '', fsType = '') {
  mountForm.kind = 'local'
  mountForm.source = source
  mountForm.fs_type = fsType
  mountForm.mount_point = source ? `/mnt/${source.split('/').pop()}` : '/mnt/data'
  mountForm.username = ''
  mountForm.password = ''
  mountForm.persistent = true
  mountForm.read_only = false
  mountForm.alignOwner = true
  mountModalOpen.value = true
}

async function submitMount() {
  submittingMount.value = true
  try {
    const { error } = await apiClient.POST('/api/v1/storage/mounts', {
      body: {
        kind: mountForm.kind,
        source: mountForm.source.trim(),
        mount_point: mountForm.mount_point.trim(),
        fs_type: mountForm.fs_type.trim() || undefined,
        username: mountForm.username.trim() || undefined,
        password: mountForm.password || undefined,
        persistent: mountForm.persistent,
        read_only: mountForm.read_only,
        chown_user: mountForm.alignOwner ? currentOSUser.value : undefined,
      },
    })
    mountForm.password = ''
    if (error) {
      toast.error(extractApiError(error, '挂载失败'))
      return
    }
    toast.success(`已成功挂载至 ${mountForm.mount_point}`)
    mountModalOpen.value = false
    await loadDisks()
  } finally {
    submittingMount.value = false
  }
}

async function handleUmount(mp: string, removeFstab: boolean) {
  if (!window.confirm(`确认安全卸载 ${mp}${removeFstab ? ' 并从 fstab 托管块中移除' : ''} 吗？`)) return
  const { error } = await apiClient.POST('/api/v1/storage/umount', {
    body: { mount_point: mp, remove_fstab: removeFstab },
  })
  if (error) {
    toast.error(extractApiError(error, '卸载失败'))
    return
  }
  toast.success(`已安全卸载 ${mp}`)
  await loadDisks()
}

async function openSmartModal(device: string) {
  smartDevice.value = device
  smartModalOpen.value = true
  smartLoading.value = true
  smartError.value = ''
  smartData.value = null
  try {
    const { data, error } = await apiClient.GET('/api/v1/storage/smart', {
      params: { query: { device } },
    })
    if (error || !data) {
      smartError.value = extractApiError(error, '无法读取 SMART 数据')
      return
    }
    smartData.value = data
  } finally {
    smartLoading.value = false
  }
}

async function openPowerModal(device: string) {
  powerDevice.value = device
  powerMode.value = ''
  powerModalOpen.value = true
  const { data, error } = await apiClient.GET('/api/v1/storage/power', {
    params: { query: { device } },
  })
  if (error || !data) {
    powerMode.value = extractApiError(error, '查询失败')
    return
  }
  powerMode.value = data.power_mode
}

async function triggerPowerAction(action: 'standby' | 'sleep') {
  const { error } = await apiClient.POST('/api/v1/storage/power', {
    body: { device: powerDevice.value, action },
  })
  if (error) {
    toast.error(extractApiError(error, '发送休眠指令失败'))
    return
  }
  toast.success(`已向 ${powerDevice.value} 下发 ${action} 指令`)
  await openPowerModal(powerDevice.value)
}

function openSambaModal(existing: SambaShare | null) {
  sambaEditing.value = !!existing
  if (existing) {
    Object.assign(sambaForm, existing)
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

async function removeSambaShare(name: string) {
  if (!window.confirm(`确认移除 Samba 共享 [${name}] 吗？（不会删除目录内文件）`)) return
  const { error } = await apiClient.DELETE('/api/v1/storage/samba/shares/{name}', {
    params: { path: { name } },
  })
  if (error) {
    toast.error(extractApiError(error, '删除共享失败'))
    return
  }
  toast.success(`已删除 Samba 共享 [${name}]`)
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
    Object.assign(nfsForm, existing)
  } else {
    Object.assign(nfsForm, {
      name: '',
      path: '/mnt/',
      hosts: '192.168.100.0/24',
      read_only: false,
      root_squash: false,
      enabled: true,
    })
  }
  nfsModalOpen.value = true
}

async function submitNFSExport() {
  const { error } = await apiClient.POST('/api/v1/storage/nfs/exports', {
    body: { ...nfsForm },
  })
  if (error) {
    toast.error(extractApiError(error, '保存 NFS 导出失败'))
    return
  }
  toast.success(`NFS 导出 [${nfsForm.name}] 已热重载生效`)
  nfsModalOpen.value = false
  await loadNFS()
}

async function removeNFSExport(name: string) {
  if (!window.confirm(`确认删除 NFS 导出 [${name}] 吗？`)) return
  const { error } = await apiClient.DELETE('/api/v1/storage/nfs/exports/{name}', {
    params: { path: { name } },
  })
  if (error) {
    toast.error(extractApiError(error, '删除 NFS 导出失败'))
    return
  }
  toast.success(`已移除 NFS 导出 [${name}]`)
  await loadNFS()
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    toast.success(`已复制: ${text}`)
  } catch {
    toast.info(text)
  }
}

// SSE 实时感知终端 sudo mingyue feature enable disk / samba / nfs 自动解锁页面！
watch(
  () => telemetry.featuresTick,
  () => {
    refreshCurrentTab()
  },
)

onMounted(() => {
  loadDisks()
})
</script>
