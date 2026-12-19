<template>
  <div class="space-y-4 sm:space-y-5">
    <!-- 全局 60 秒网络防失联回滚倒计时警示横幅 -->
    <section
      v-if="rollback.active"
      class="rounded-2xl border border-amber-400/40 bg-amber-500/15 backdrop-blur-md px-4 py-3.5 flex flex-wrap items-center justify-between gap-3 shadow-lg"
    >
      <div class="flex items-start gap-3 min-w-0">
        <AlertTriangle class="w-5 h-5 text-amber-300 shrink-0 mt-0.5 animate-pulse" />
        <div class="min-w-0">
          <div class="text-sm font-semibold text-amber-200 flex items-center gap-2">
            <span>{{ t('ops.rollbackTitle') }}</span>
            <span class="px-2 py-0.5 rounded-full bg-amber-500/25 font-mono text-xs text-amber-100">
              {{ rollbackRemaining }}s
            </span>
          </div>
          <p class="text-xs text-amber-100/90 mt-0.5">
            {{ t('ops.rollbackDesc', { iface: rollback.interface || '-', sec: rollbackRemaining }) }}
          </p>
        </div>
      </div>

      <div class="flex items-center gap-2 shrink-0">
        <button
          type="button"
          :disabled="rollbackBusy"
          class="btn-primary btn-sm"
          @click="confirmNetworkRollback"
        >
          <Check class="w-3.5 h-3.5" />
          <span>{{ t('ops.rollbackConfirm') }}</span>
        </button>
        <button
          type="button"
          :disabled="rollbackBusy"
          class="btn-danger-solid btn-sm"
          @click="revertNetworkRollback"
        >
          <RotateCcw class="w-3.5 h-3.5" />
          <span>{{ t('ops.rollbackRevert') }}</span>
        </button>
      </div>
    </section>

    <!-- 顶部模块化导航与操作栏 -->
    <section class="fluent-acrylic rounded-2xl p-3.5 sm:p-4 flex flex-wrap items-center justify-between gap-3">
      <div class="ui-segmented overflow-x-auto max-w-full">
        <button
          type="button"
          class="ui-tab"
          :class="activeTab === 'processes' ? 'ui-tab-active' : ''"
          @click="switchTab('processes')"
        >
          <Cpu class="w-3.5 h-3.5" />
          <span>{{ t('ops.tabProcesses') }}</span>
        </button>
        <button
          type="button"
          class="ui-tab"
          :class="activeTab === 'services' ? 'ui-tab-active' : ''"
          @click="switchTab('services')"
        >
          <Server class="w-3.5 h-3.5" />
          <span>{{ t('ops.tabServices') }}</span>
        </button>
        <button
          type="button"
          class="ui-tab"
          :class="activeTab === 'network' ? 'ui-tab-active' : ''"
          @click="switchTab('network')"
        >
          <Network class="w-3.5 h-3.5" />
          <span>{{ t('ops.tabNetwork') }}</span>
        </button>
        <button
          type="button"
          class="ui-tab"
          :class="activeTab === 'cron' ? 'ui-tab-active' : ''"
          @click="switchTab('cron')"
        >
          <Clock class="w-3.5 h-3.5" />
          <span>{{ t('ops.tabCron') }}</span>
        </button>
      </div>

      <div class="flex items-center gap-2 flex-1 sm:flex-initial justify-end min-w-[200px]">
        <div class="relative flex-1 sm:w-60">
          <Search class="w-3.5 h-3.5 text-zinc-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
          <input
            v-model="searchQuery"
            type="text"
            :placeholder="searchPlaceholder"
            class="ui-input ui-input-sm !pl-8"
          />
        </div>

        <button
          v-if="activeTab === 'cron'"
          type="button"
          class="btn-primary btn-sm shrink-0"
          @click="openCronModal()"
        >
          <Plus class="w-3.5 h-3.5" />
          <span class="hidden sm:inline">{{ t('ops.cronNew') }}</span>
        </button>

        <button
          type="button"
          class="btn-secondary btn-icon-sm shrink-0"
          :title="t('common.refresh')"
          @click="refreshActiveTab"
        >
          <RefreshCw class="w-3.5 h-3.5" :class="loading ? 'animate-spin' : ''" />
        </button>
      </div>
    </section>

    <!-- ====================================================================== -->
    <!-- TAB 1: 进程管理 -->
    <!-- ====================================================================== -->
    <template v-if="activeTab === 'processes'">
      <section class="fluent-acrylic rounded-2xl p-4 sm:p-5 space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-2.5">
          <div class="flex flex-wrap items-center gap-2 text-xs">
            <span class="px-3 py-1 rounded-full bg-white/8 text-zinc-200 font-medium">
              {{ t('ops.procCount', { count: filteredProcesses.length }) }}
            </span>
            <span v-if="currentOSUser" class="px-3 py-1 rounded-full bg-white/6 text-zinc-300 font-mono">
              {{ t('ops.currentUser', { user: currentOSUser }) }}
            </span>
            <span
              class="px-3 py-1 rounded-full font-medium"
              :class="
                serviceFeatureEnabled
                  ? 'bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/30'
                  : 'bg-amber-500/15 text-amber-300 ring-1 ring-amber-400/30'
              "
            >
              {{ serviceFeatureEnabled ? t('ops.serviceUnlocked') : t('ops.serviceReadOnly') }}
            </span>
            <button
              v-if="!serviceFeatureEnabled && serviceFeature"
              type="button"
              class="btn-ghost btn-xs"
              @click="showServiceGate = !showServiceGate"
            >
              <Shield class="w-3 h-3" />
              <span>{{ showServiceGate ? t('ops.hideGuide') : t('ops.unlockGuide') }}</span>
            </button>
          </div>

          <div class="ui-segmented">
            <button
              type="button"
              class="ui-tab !py-1 !px-2.5 !text-xs"
              :class="procSortBy === 'cpu' ? 'ui-tab-active' : ''"
              @click="procSortBy = 'cpu'"
            >
              {{ t('ops.sortCpu') }}
            </button>
            <button
              type="button"
              class="ui-tab !py-1 !px-2.5 !text-xs"
              :class="procSortBy === 'mem' ? 'ui-tab-active' : ''"
              @click="procSortBy = 'mem'"
            >
              {{ t('ops.sortMem') }}
            </button>
            <button
              type="button"
              class="ui-tab !py-1 !px-2.5 !text-xs"
              :class="procSortBy === 'pid' ? 'ui-tab-active' : ''"
              @click="procSortBy = 'pid'"
            >
              {{ t('ops.sortPid') }}
            </button>
          </div>
        </div>

        <div v-if="!serviceFeatureEnabled && showServiceGate && serviceFeature" class="max-w-3xl">
          <FeatureGateCard :feature="serviceFeature" @probed="loadProcesses" />
        </div>

        <div v-if="filteredProcesses.length === 0" class="py-10 text-center text-sm text-zinc-500">
          {{ t('ops.emptyProcesses') }}
        </div>

        <div v-else class="overflow-x-auto">
          <table class="w-full text-left text-xs border-collapse">
            <thead>
              <tr class="border-b border-white/10 text-zinc-400">
                <th class="py-2.5 pr-3 font-medium">{{ t('ops.colPid') }}</th>
                <th class="py-2.5 px-3 font-medium">{{ t('ops.colProcess') }}</th>
                <th class="py-2.5 px-3 font-medium hidden sm:table-cell">{{ t('ops.colUser') }}</th>
                <th class="py-2.5 px-3 font-medium text-right">{{ t('ops.colCpu') }}</th>
                <th class="py-2.5 px-3 font-medium text-right">{{ t('ops.colMem') }}</th>
                <th class="py-2.5 px-3 font-medium hidden md:table-cell">{{ t('ops.colStatus') }}</th>
                <th class="py-2.5 pl-3 font-medium text-right">{{ t('ops.colActions') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-white/6">
              <tr
                v-for="proc in filteredProcesses"
                :key="proc.pid"
                class="hover:bg-white/4 transition-colors"
              >
                <td class="py-2.5 pr-3 font-mono text-zinc-300 whitespace-nowrap">{{ proc.pid }}</td>
                <td class="py-2.5 px-3 max-w-[260px] sm:max-w-md">
                  <div class="flex items-center gap-1.5">
                    <span class="font-medium text-white truncate">{{ proc.name }}</span>
                    <span
                      v-if="proc.own_process"
                      class="px-1.5 py-0.2 rounded bg-sky-500/15 text-sky-300 text-[10px] shrink-0"
                    >
                      {{ t('ops.ownTag') }}
                    </span>
                  </div>
                  <div v-if="proc.cmdline" class="text-[11px] text-zinc-500 font-mono truncate mt-0.5">
                    {{ proc.cmdline }}
                  </div>
                </td>
                <td class="py-2.5 px-3 text-zinc-300 font-mono hidden sm:table-cell whitespace-nowrap">
                  {{ proc.username || '-' }}
                </td>
                <td class="py-2.5 px-3 text-right font-mono whitespace-nowrap" :class="proc.cpu_percent >= 50 ? 'text-amber-300 font-semibold' : 'text-zinc-200'">
                  {{ proc.cpu_percent.toFixed(1) }}%
                </td>
                <td class="py-2.5 px-3 text-right font-mono text-zinc-200 whitespace-nowrap">
                  <span>{{ formatBytes(proc.mem_rss) }}</span>
                  <span class="text-zinc-500 ml-1 hidden sm:inline">({{ proc.mem_percent.toFixed(1) }}%)</span>
                </td>
                <td class="py-2.5 px-3 text-zinc-400 hidden md:table-cell whitespace-nowrap">
                  {{ proc.status || '-' }}
                </td>
                <td class="py-2.5 pl-3 text-right whitespace-nowrap">
                  <div class="inline-flex items-center gap-1.5">
                    <button
                      type="button"
                      class="btn-secondary btn-xs"
                      :disabled="!canSignalProcess(proc) || signalingPid === proc.pid"
                      :title="canSignalProcess(proc) ? 'SIGTERM' : t('ops.needServiceFeature')"
                      @click="sendProcessSignal(proc, 'TERM')"
                    >
                      {{ t('ops.signalTerm') }}
                    </button>
                    <button
                      type="button"
                      class="btn-danger btn-xs"
                      :disabled="!canSignalProcess(proc) || signalingPid === proc.pid"
                      :title="canSignalProcess(proc) ? 'SIGKILL' : t('ops.needServiceFeature')"
                      @click="sendProcessSignal(proc, 'KILL')"
                    >
                      {{ t('ops.signalKill') }}
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </template>

    <!-- ====================================================================== -->
    <!-- TAB 2: Systemd 服务与日志 -->
    <!-- ====================================================================== -->
    <template v-else-if="activeTab === 'services'">
      <section v-if="!servicesSupported && !loading" class="fluent-acrylic rounded-2xl p-8 text-center space-y-2">
        <Server class="w-9 h-9 text-zinc-400 mx-auto" />
        <h3 class="text-base font-semibold text-white">{{ t('ops.servicesUnsupportedTitle') }}</h3>
        <p class="text-xs text-zinc-400 max-w-md mx-auto">{{ t('ops.servicesUnsupportedDesc') }}</p>
      </section>

      <section v-else class="fluent-acrylic rounded-2xl p-4 sm:p-5 space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-2.5">
          <div class="flex flex-wrap items-center gap-2">
            <button
              type="button"
              class="ui-pill"
              :class="svcFilter === 'all' ? 'ui-pill-active' : ''"
              @click="svcFilter = 'all'"
            >
              {{ t('ops.filterAll', { count: services.length }) }}
            </button>
            <button
              type="button"
              class="ui-pill"
              :class="svcFilter === 'active' ? 'ui-pill-active' : ''"
              @click="svcFilter = 'active'"
            >
              {{ t('ops.filterActive', { count: svcCounts.active }) }}
            </button>
            <button
              type="button"
              class="ui-pill"
              :class="svcFilter === 'failed' ? 'ui-pill-active' : ''"
              @click="svcFilter = 'failed'"
            >
              {{ t('ops.filterFailed', { count: svcCounts.failed }) }}
            </button>
            <button
              type="button"
              class="ui-pill"
              :class="svcFilter === 'inactive' ? 'ui-pill-active' : ''"
              @click="svcFilter = 'inactive'"
            >
              {{ t('ops.filterInactive', { count: svcCounts.inactive }) }}
            </button>
          </div>

          <div class="flex items-center gap-2 text-xs">
            <span
              class="px-3 py-1 rounded-full font-medium"
              :class="
                serviceFeatureEnabled
                  ? 'bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/30'
                  : 'bg-amber-500/15 text-amber-300 ring-1 ring-amber-400/30'
              "
            >
              {{ serviceFeatureEnabled ? t('ops.serviceUnlocked') : t('ops.serviceReadOnly') }}
            </span>
            <button
              v-if="!serviceFeatureEnabled && serviceFeature"
              type="button"
              class="btn-ghost btn-xs"
              @click="showServiceGate = !showServiceGate"
            >
              <Shield class="w-3 h-3" />
              <span>{{ showServiceGate ? t('ops.hideGuide') : t('ops.unlockGuide') }}</span>
            </button>
          </div>
        </div>

        <div v-if="!serviceFeatureEnabled && showServiceGate && serviceFeature" class="max-w-3xl">
          <FeatureGateCard :feature="serviceFeature" @probed="loadServices" />
        </div>

        <div v-if="filteredServices.length === 0" class="py-10 text-center text-sm text-zinc-500">
          {{ t('ops.emptyServices') }}
        </div>

        <div v-else class="space-y-2">
          <div
            v-for="svc in filteredServices"
            :key="svc.unit"
            class="rounded-xl bg-black/25 border border-white/8 p-3.5 flex flex-wrap items-center justify-between gap-3 hover:border-white/15 transition-colors"
          >
            <div class="min-w-0 flex-1 space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-sm font-semibold text-white font-mono truncate">{{ svc.unit }}</span>
                <span
                  class="px-2 py-0.5 rounded-full text-[11px] font-medium"
                  :class="serviceStateBadgeClass(svc.active_state)"
                >
                  {{ svc.active_state }} / {{ svc.sub_state }}
                </span>
                <span
                  v-if="svc.unit_file_state"
                  class="px-2 py-0.5 rounded-full text-[11px] bg-white/8 text-zinc-300"
                >
                  {{ svc.unit_file_state }}
                </span>
                <span
                  v-if="svc.protected"
                  class="px-2 py-0.5 rounded-full text-[10px] bg-sky-500/15 text-sky-300 ring-1 ring-sky-400/30"
                >
                  {{ t('ops.protectedUnit') }}
                </span>
              </div>
              <p v-if="svc.description" class="text-xs text-zinc-400 truncate">{{ svc.description }}</p>
            </div>

            <div class="flex flex-wrap items-center gap-1.5 shrink-0">
              <button
                type="button"
                class="btn-secondary btn-xs"
                @click="openServiceLogs(svc.unit)"
              >
                <FileText class="w-3 h-3" />
                <span>{{ t('ops.svcLogs') }}</span>
              </button>

              <template v-if="serviceFeatureEnabled">
                <button
                  v-if="svc.active_state !== 'active'"
                  type="button"
                  class="btn-soft btn-xs"
                  :disabled="busyServiceUnit === svc.unit"
                  @click="runServiceAction(svc, 'start')"
                >
                  <Play class="w-3 h-3" />
                  <span>{{ t('ops.svcStart') }}</span>
                </button>
                <button
                  type="button"
                  class="btn-secondary btn-xs"
                  :disabled="busyServiceUnit === svc.unit"
                  @click="runServiceAction(svc, 'restart')"
                >
                  <RotateCw class="w-3 h-3" />
                  <span>{{ t('ops.svcRestart') }}</span>
                </button>
                <button
                  v-if="svc.active_state === 'active' && !svc.protected"
                  type="button"
                  class="btn-danger btn-xs"
                  :disabled="busyServiceUnit === svc.unit"
                  @click="runServiceAction(svc, 'stop')"
                >
                  <Square class="w-3 h-3" />
                  <span>{{ t('ops.svcStop') }}</span>
                </button>
                <button
                  v-if="!svc.protected && (svc.unit_file_state === 'enabled' || svc.unit_file_state === 'disabled')"
                  type="button"
                  class="btn-ghost btn-xs"
                  :disabled="busyServiceUnit === svc.unit"
                  @click="runServiceAction(svc, svc.unit_file_state === 'enabled' ? 'disable' : 'enable')"
                >
                  {{ svc.unit_file_state === 'enabled' ? t('ops.svcDisable') : t('ops.svcEnable') }}
                </button>
              </template>
            </div>
          </div>
        </div>
      </section>
    </template>

    <!-- ====================================================================== -->
    <!-- TAB 3: 网络接口与监听端口 -->
    <!-- ====================================================================== -->
    <template v-else-if="activeTab === 'network'">
      <!-- 网卡区块 -->
      <section class="fluent-acrylic rounded-2xl p-4 sm:p-5 space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-2.5">
          <h3 class="text-sm sm:text-base font-semibold text-white">
            {{ t('ops.ifacesTitle', { count: filteredInterfaces.length }) }}
          </h3>
          <div class="flex items-center gap-2 text-xs">
            <span
              class="px-3 py-1 rounded-full font-medium"
              :class="
                networkFeatureEnabled
                  ? 'bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/30'
                  : 'bg-amber-500/15 text-amber-300 ring-1 ring-amber-400/30'
              "
            >
              {{ networkFeatureEnabled ? t('ops.networkUnlocked') : t('ops.networkReadOnly') }}
            </span>
            <button
              v-if="!networkFeatureEnabled && networkFeature"
              type="button"
              class="btn-ghost btn-xs"
              @click="showNetworkGate = !showNetworkGate"
            >
              <Shield class="w-3 h-3" />
              <span>{{ showNetworkGate ? t('ops.hideGuide') : t('ops.unlockGuide') }}</span>
            </button>
          </div>
        </div>

        <div v-if="!networkFeatureEnabled && showNetworkGate && networkFeature" class="max-w-3xl">
          <FeatureGateCard :feature="networkFeature" @probed="loadNetwork" />
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-2 gap-3">
          <div
            v-for="ifa in filteredInterfaces"
            :key="ifa.name"
            class="rounded-2xl bg-black/25 border border-white/8 p-4 space-y-3"
          >
            <div class="flex items-start justify-between gap-2">
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-sm font-semibold text-white font-mono">{{ ifa.name }}</span>
                  <span
                    class="px-2 py-0.5 rounded-full text-[10px] font-semibold"
                    :class="
                      ifa.is_up
                        ? 'bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/30'
                        : 'bg-zinc-700/70 text-zinc-400 ring-1 ring-white/10'
                    "
                  >
                    {{ ifa.is_up ? 'UP' : 'DOWN' }}
                  </span>
                  <span
                    v-if="ifa.is_loopback"
                    class="px-2 py-0.5 rounded-full text-[10px] bg-white/8 text-zinc-400"
                  >
                    {{ t('ops.ifaceLoopback') }}
                  </span>
                </div>
                <div class="text-[11px] text-zinc-400 font-mono mt-1 flex flex-wrap gap-x-3">
                  <span v-if="ifa.hardware_addr">MAC: {{ ifa.hardware_addr }}</span>
                  <span>MTU: {{ ifa.mtu }}</span>
                </div>
              </div>

              <div v-if="networkFeatureEnabled && !ifa.is_loopback" class="flex items-center gap-1.5 shrink-0">
                <button
                  v-if="!ifa.is_up"
                  type="button"
                  class="btn-soft btn-xs"
                  :disabled="busyIface === ifa.name"
                  @click="runIfaceAction(ifa.name, 'up')"
                >
                  {{ t('ops.ifaceUp') }}
                </button>
                <button
                  v-else
                  type="button"
                  class="btn-danger btn-xs"
                  :disabled="busyIface === ifa.name || rollback.active"
                  @click="runIfaceAction(ifa.name, 'down')"
                >
                  {{ t('ops.ifaceDown') }}
                </button>
                <button
                  type="button"
                  class="btn-secondary btn-xs"
                  :disabled="busyIface === ifa.name"
                  @click="runIfaceAction(ifa.name, 'renew_dhcp')"
                >
                  {{ t('ops.ifaceRenewDhcp') }}
                </button>
              </div>
            </div>

            <div class="flex flex-wrap gap-1.5 text-xs font-mono">
              <span
                v-for="ip in ifa.ipv4 ?? []"
                :key="ip"
                class="px-2 py-0.5 rounded-lg bg-sky-500/15 text-sky-200 border border-sky-400/25"
              >
                {{ ip }}
              </span>
              <span
                v-for="ip in (ifa.ipv6 ?? []).slice(0, 2)"
                :key="ip"
                class="px-2 py-0.5 rounded-lg bg-white/6 text-zinc-300 border border-white/10 truncate max-w-full"
              >
                {{ ip }}
              </span>
            </div>

            <div class="grid grid-cols-2 gap-2 text-xs pt-1 border-t border-white/6">
              <div class="text-zinc-400">
                {{ t('ops.ifaceRx') }}:
                <span class="text-emerald-300 font-mono ml-1">{{ formatBytes(ifa.bytes_recv) }}</span>
              </div>
              <div class="text-zinc-400">
                {{ t('ops.ifaceTx') }}:
                <span class="text-sky-300 font-mono ml-1">{{ formatBytes(ifa.bytes_sent) }}</span>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- 监听端口区块 -->
      <section class="fluent-acrylic rounded-2xl p-4 sm:p-5 space-y-4">
        <h3 class="text-sm sm:text-base font-semibold text-white">
          {{ t('ops.portsTitle', { count: filteredPorts.length }) }}
        </h3>

        <div v-if="filteredPorts.length === 0" class="py-8 text-center text-sm text-zinc-500">
          {{ t('ops.emptyPorts') }}
        </div>

        <div v-else class="overflow-x-auto">
          <table class="w-full text-left text-xs border-collapse">
            <thead>
              <tr class="border-b border-white/10 text-zinc-400">
                <th class="py-2 pr-3 font-medium">{{ t('ops.colProto') }}</th>
                <th class="py-2 px-3 font-medium">{{ t('ops.colBindAddr') }}</th>
                <th class="py-2 px-3 font-medium">{{ t('ops.colPort') }}</th>
                <th class="py-2 px-3 font-medium hidden sm:table-cell">{{ t('ops.colState') }}</th>
                <th class="py-2 pl-3 font-medium">{{ t('ops.colProcPid') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-white/6">
              <tr
                v-for="(pt, idx) in filteredPorts"
                :key="`${pt.protocol}-${pt.local_addr}-${pt.port}-${pt.pid}-${idx}`"
                class="hover:bg-white/4"
              >
                <td class="py-2 pr-3">
                  <span
                    class="px-2 py-0.5 rounded font-mono text-[11px] uppercase"
                    :class="
                      pt.protocol.startsWith('tcp')
                        ? 'bg-sky-500/15 text-sky-300'
                        : 'bg-violet-500/15 text-violet-300'
                    "
                  >
                    {{ pt.protocol }}
                  </span>
                </td>
                <td class="py-2 px-3 font-mono text-zinc-300">{{ pt.local_addr || '*' }}</td>
                <td class="py-2 px-3 font-mono font-semibold text-white">{{ pt.port }}</td>
                <td class="py-2 px-3 font-mono text-zinc-400 hidden sm:table-cell">{{ pt.state }}</td>
                <td class="py-2 pl-3 font-mono text-zinc-200">
                  <span v-if="pt.process_name">{{ pt.process_name }}</span>
                  <span v-if="pt.pid > 0" class="text-zinc-500 ml-1.5">(PID {{ pt.pid }})</span>
                  <span v-if="!pt.process_name && pt.pid <= 0" class="text-zinc-500">-</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </template>

    <!-- ====================================================================== -->
    <!-- TAB 4: 计划任务与执行历史 -->
    <!-- ====================================================================== -->
    <template v-else-if="activeTab === 'cron'">
      <section class="fluent-acrylic rounded-2xl p-4 sm:p-5 space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-2.5">
          <span class="px-3 py-1 rounded-full text-xs bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/30 font-medium">
            {{ t('ops.cronZeroPrivBadge', { user: cronOSUser || currentOSUser || 'mingyue' }) }}
          </span>
        </div>

        <div v-if="filteredCronTasks.length === 0" class="py-12 text-center space-y-3">
          <Clock class="w-10 h-10 text-zinc-500 mx-auto" />
          <p class="text-sm text-zinc-400">{{ t('ops.cronEmpty') }}</p>
          <button type="button" class="btn-primary btn-sm" @click="openCronModal()">
            <Plus class="w-3.5 h-3.5" />
            <span>{{ t('ops.cronNew') }}</span>
          </button>
        </div>

        <div v-else class="space-y-3">
          <div
            v-for="task in filteredCronTasks"
            :key="task.id"
            class="rounded-2xl bg-black/25 border border-white/8 p-4 space-y-3"
          >
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div class="min-w-0 flex-1 space-y-1.5">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-sm font-semibold text-white">{{ task.name }}</span>
                  <span
                    class="px-2 py-0.5 rounded-md font-mono text-[11px] bg-white/8 text-sky-300 border border-white/10"
                  >
                    {{ task.schedule }}
                  </span>
                  <span class="px-2 py-0.5 rounded-full text-[10px] bg-white/8 text-zinc-300 uppercase">
                    {{ task.kind === 'webhook' ? t('ops.cronKindWebhook') : t('ops.cronKindShell') }}
                  </span>
                  <span
                    v-if="task.last_status"
                    class="px-2 py-0.5 rounded-full text-[10px] font-medium"
                    :class="cronStatusBadgeClass(task.last_status)"
                  >
                    {{ cronStatusLabel(task.last_status) }}
                  </span>
                </div>

                <div class="text-xs font-mono text-zinc-300 truncate bg-black/30 rounded-lg px-2.5 py-1.5 border border-white/6">
                  <template v-if="task.kind === 'webhook'">
                    {{ task.webhook_method }} {{ task.webhook_url }}
                  </template>
                  <template v-else>
                    {{ task.command }}
                  </template>
                </div>

                <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-[11px] text-zinc-400">
                  <span v-if="task.enabled && task.next_run_at">
                    {{ t('ops.cronNextRun', { time: formatTime(task.next_run_at) }) }}
                  </span>
                  <span v-else class="text-zinc-500">{{ t('ops.cronDisabled') }}</span>
                  <span>
                    {{
                      task.last_run_at
                        ? t('ops.cronLastRun', { time: formatTime(task.last_run_at), ms: task.last_duration_ms })
                        : t('ops.cronNeverRun')
                    }}
                  </span>
                </div>
              </div>

              <div class="flex flex-wrap items-center gap-2 shrink-0">
                <label class="relative inline-flex items-center cursor-pointer select-none">
                  <input
                    type="checkbox"
                    class="sr-only peer"
                    :checked="task.enabled"
                    @change="toggleCronTask(task)"
                  />
                  <div class="ui-toggle-track w-10 h-5 rounded-full relative after:content-[''] after:absolute after:top-0.5 after:left-0.5 after:w-4 after:h-4 after:rounded-full after:bg-white after:transition-transform peer-checked:after:translate-x-5" />
                </label>

                <button
                  type="button"
                  class="btn-soft btn-xs"
                  :disabled="runningCronId === task.id"
                  @click="runCronNow(task)"
                >
                  <Play class="w-3 h-3" :class="runningCronId === task.id ? 'animate-pulse' : ''" />
                  <span>{{ t('ops.cronRunNow') }}</span>
                </button>
                <button
                  type="button"
                  class="btn-secondary btn-xs"
                  @click="openCronHistory(task)"
                >
                  <History class="w-3 h-3" />
                  <span>{{ t('ops.cronHistory') }}</span>
                </button>
                <button
                  type="button"
                  class="btn-ghost btn-icon-sm"
                  :title="t('common.edit')"
                  @click="openCronModal(task)"
                >
                  <Pencil class="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  class="btn-danger btn-icon-sm"
                  :title="t('common.delete')"
                  @click="deleteCronTask(task)"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </section>
    </template>

    <!-- ====================================================================== -->
    <!-- 弹窗 1：Systemd 服务 journalctl 日志查看 -->
    <!-- ====================================================================== -->
    <Teleport to="body">
      <div
        v-if="logsModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-3 sm:p-5"
        @click.self="logsModalOpen = false"
      >
        <div class="fluent-acrylic w-full max-w-4xl max-h-[88dvh] flex flex-col rounded-2xl overflow-hidden">
          <div class="px-5 py-3.5 border-b border-white/10 flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-2 min-w-0">
              <h3 class="text-sm sm:text-base font-semibold text-white truncate">
                {{ t('ops.logsTitle', { unit: logsUnit }) }}
              </h3>
              <span
                v-if="logsSource"
                class="px-2 py-0.5 rounded-full text-[10px] font-medium"
                :class="
                  logsSource === 'helper'
                    ? 'bg-emerald-500/15 text-emerald-300'
                    : 'bg-white/10 text-zinc-300'
                "
              >
                {{ logsSource === 'helper' ? t('ops.logsSourceHelper') : t('ops.logsSourceLocal') }}
              </span>
            </div>

            <div class="flex items-center gap-2">
              <select
                v-model.number="logsLines"
                class="ui-select !py-1 !text-xs !w-auto"
                @change="fetchServiceLogs"
              >
                <option :value="80">{{ t('ops.logsLines', { n: 80 }) }}</option>
                <option :value="120">{{ t('ops.logsLines', { n: 120 }) }}</option>
                <option :value="300">{{ t('ops.logsLines', { n: 300 }) }}</option>
              </select>
              <button type="button" class="btn-secondary btn-icon-sm" @click="fetchServiceLogs">
                <RefreshCw class="w-3.5 h-3.5" :class="logsLoading ? 'animate-spin' : ''" />
              </button>
              <button type="button" class="btn-ghost btn-icon-sm" @click="logsModalOpen = false">
                ✕
              </button>
            </div>
          </div>

          <div class="flex-1 overflow-auto p-4 bg-[#090b10]">
            <div v-if="logsLoading" class="text-xs text-zinc-400 font-mono py-8 text-center">
              {{ t('ops.logsLoading') }}
            </div>
            <pre
              v-else
              class="text-xs font-mono text-zinc-200 whitespace-pre-wrap break-all leading-relaxed"
            >{{ logsContent.trim() || t('ops.logsEmpty') }}</pre>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- ====================================================================== -->
    <!-- 弹窗 2：新建 / 编辑计划任务 -->
    <!-- ====================================================================== -->
    <Teleport to="body">
      <div
        v-if="cronModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="cronModalOpen = false"
      >
        <form
          class="fluent-acrylic w-full max-w-xl max-h-[90dvh] overflow-y-auto rounded-2xl p-5 sm:p-6 space-y-4"
          @submit.prevent="submitCronTask"
        >
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">
              {{ editingCronId ? t('ops.cronEdit') : t('ops.cronNew') }}
            </h3>
            <button type="button" class="btn-ghost btn-icon-sm" @click="cronModalOpen = false">✕</button>
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldName') }}</label>
            <input
              v-model="cronForm.name"
              required
              :placeholder="t('ops.cronFieldNamePlaceholder')"
              class="ui-input ui-input-md"
            />
          </div>

          <div class="space-y-2">
            <label class="block text-xs text-zinc-400">{{ t('ops.cronFieldSchedule') }}</label>
            <input
              v-model="cronForm.schedule"
              required
              placeholder="0 3 * * *"
              class="ui-input ui-input-md font-mono"
            />
            <div class="flex flex-wrap gap-1.5">
              <button
                v-for="preset in cronPresets"
                :key="preset.expr"
                type="button"
                class="ui-pill !text-[11px] !py-0.5 !px-2.5"
                :class="cronForm.schedule === preset.expr ? 'ui-pill-active' : ''"
                @click="cronForm.schedule = preset.expr"
              >
                {{ preset.label }}
              </button>
            </div>
            <p class="text-[11px] text-zinc-500">{{ t('ops.cronFieldScheduleHint') }}</p>
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1.5">{{ t('ops.cronFieldKind') }}</label>
            <div class="ui-segmented">
              <button
                type="button"
                class="ui-tab !text-xs"
                :class="cronForm.kind === 'shell' ? 'ui-tab-active' : ''"
                @click="cronForm.kind = 'shell'"
              >
                {{ t('ops.cronKindShell') }}
              </button>
              <button
                type="button"
                class="ui-tab !text-xs"
                :class="cronForm.kind === 'webhook' ? 'ui-tab-active' : ''"
                @click="cronForm.kind = 'webhook'"
              >
                {{ t('ops.cronKindWebhook') }}
              </button>
            </div>
          </div>

          <template v-if="cronForm.kind === 'shell'">
            <div>
              <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldCommand') }}</label>
              <textarea
                v-model="cronForm.command"
                required
                rows="3"
                :placeholder="t('ops.cronFieldCommandPlaceholder')"
                class="ui-input ui-input-md font-mono"
              />
            </div>
            <div>
              <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldWorkDir') }}</label>
              <input
                v-model="cronForm.work_dir"
                placeholder="/home/user"
                class="ui-input ui-input-md font-mono"
              />
            </div>
          </template>

          <template v-else>
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
              <div>
                <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldWebhookMethod') }}</label>
                <select v-model="cronForm.webhook_method" class="ui-select">
                  <option value="POST">POST</option>
                  <option value="GET">GET</option>
                  <option value="PUT">PUT</option>
                  <option value="DELETE">DELETE</option>
                </select>
              </div>
              <div class="sm:col-span-2">
                <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldWebhookUrl') }}</label>
                <input
                  v-model="cronForm.webhook_url"
                  required
                  type="url"
                  placeholder="http://127.0.0.1:8080/hook"
                  class="ui-input ui-input-md font-mono"
                />
              </div>
            </div>
          </template>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 items-center">
            <div>
              <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldTimeout') }}</label>
              <input
                v-model.number="cronForm.timeout_sec"
                type="number"
                min="5"
                max="1800"
                class="ui-input ui-input-md font-mono"
              />
            </div>

            <div class="flex items-center justify-between pt-3 sm:pt-5">
              <span class="text-xs text-zinc-300">{{ t('ops.cronFieldEnabled') }}</span>
              <label class="relative inline-flex items-center cursor-pointer select-none">
                <input v-model="cronForm.enabled" type="checkbox" class="sr-only peer" />
                <div class="ui-toggle-track w-10 h-5 rounded-full relative after:content-[''] after:absolute after:top-0.5 after:left-0.5 after:w-4 after:h-4 after:rounded-full after:bg-white after:transition-transform peer-checked:after:translate-x-5" />
              </label>
            </div>
          </div>

          <div class="flex items-center justify-end gap-2 pt-2">
            <button type="button" class="btn-secondary btn-sm" @click="cronModalOpen = false">
              {{ t('common.cancel') }}
            </button>
            <button type="submit" :disabled="savingCron" class="btn-primary btn-sm">
              {{ savingCron ? t('common.saving') : t('common.save') }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <!-- ====================================================================== -->
    <!-- 弹窗 3：计划任务执行历史 -->
    <!-- ====================================================================== -->
    <Teleport to="body">
      <div
        v-if="historyModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-3 sm:p-5"
        @click.self="historyModalOpen = false"
      >
        <div class="fluent-acrylic w-full max-w-3xl max-h-[86dvh] flex flex-col rounded-2xl overflow-hidden">
          <div class="px-5 py-3.5 border-b border-white/10 flex items-center justify-between gap-2">
            <h3 class="text-sm sm:text-base font-semibold text-white truncate">
              {{ t('ops.cronHistoryTitle', { name: historyTask?.name || '' }) }}
            </h3>
            <div class="flex items-center gap-2">
              <button
                type="button"
                class="btn-secondary btn-icon-sm"
                @click="historyTask && openCronHistory(historyTask)"
              >
                <RefreshCw class="w-3.5 h-3.5" :class="historyLoading ? 'animate-spin' : ''" />
              </button>
              <button type="button" class="btn-ghost btn-icon-sm" @click="historyModalOpen = false">
                ✕
              </button>
            </div>
          </div>

          <div class="flex-1 overflow-auto p-4 space-y-3">
            <div v-if="cronRuns.length === 0" class="py-10 text-center text-sm text-zinc-500">
              {{ t('ops.cronHistoryEmpty') }}
            </div>

            <div
              v-for="run in cronRuns"
              :key="run.id"
              class="rounded-xl bg-black/30 border border-white/8 p-3.5 space-y-2"
            >
              <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
                <div class="flex items-center gap-2">
                  <span
                    class="px-2 py-0.5 rounded-full text-[11px] font-medium"
                    :class="cronStatusBadgeClass(run.status)"
                  >
                    {{ cronStatusLabel(run.status) }}
                  </span>
                  <span class="font-mono text-zinc-400">{{ t('ops.cronExitCode', { code: run.exit_code }) }}</span>
                  <span class="font-mono text-zinc-500">{{ run.duration_ms }} ms</span>
                </div>
                <span class="text-[11px] text-zinc-400 font-mono">{{ formatTime(run.started_at) }}</span>
              </div>

              <pre
                v-if="run.output"
                class="text-xs font-mono text-zinc-200 bg-[#090b10] rounded-lg p-3 max-h-60 overflow-auto whitespace-pre-wrap break-all border border-white/6"
              >{{ run.output }}</pre>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import {
  AlertTriangle,
  Check,
  Clock,
  Cpu,
  FileText,
  History,
  Network,
  Pencil,
  Play,
  Plus,
  RefreshCw,
  RotateCcw,
  RotateCw,
  Search,
  Server,
  Shield,
  Square,
  Trash2,
} from 'lucide-vue-next'
import {
  apiClient,
  extractApiError,
  type CronRun,
  type CronTask,
  type ListeningPortInfo,
  type NetworkInterfaceInfo,
  type NetworkRollbackStatus,
  type ProcessInfo,
  type SystemdServiceInfo,
} from '@/api/client'
import FeatureGateCard from '@/components/FeatureGateCard.vue'
import { useI18n } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import { formatBytes } from '@/utils/format'

type OpsTab = 'processes' | 'services' | 'network' | 'cron'

const { t } = useI18n()
const telemetry = useTelemetryStore()
const toast = useToastStore()

const activeTab = ref<OpsTab>('processes')
const searchQuery = ref('')
const loading = ref(false)

const serviceFeature = computed(() => telemetry.features.find((f) => f.id === 'service') ?? null)
const networkFeature = computed(() => telemetry.features.find((f) => f.id === 'network') ?? null)

const showServiceGate = ref(false)
const showNetworkGate = ref(false)

// ── Processes state ──
const serviceFeatureEnabled = ref(false)
const currentOSUser = ref('')
const processes = ref<ProcessInfo[]>([])
const procSortBy = ref<'cpu' | 'mem' | 'pid'>('cpu')
const signalingPid = ref<number | null>(null)

// ── Systemd Services state ──
const servicesSupported = ref(true)
const services = ref<SystemdServiceInfo[]>([])
const svcFilter = ref<'all' | 'active' | 'failed' | 'inactive'>('all')
const busyServiceUnit = ref('')

// Logs modal
const logsModalOpen = ref(false)
const logsUnit = ref('')
const logsLines = ref(120)
const logsSource = ref('')
const logsContent = ref('')
const logsLoading = ref(false)

// ── Network & Ports state ──
const networkFeatureEnabled = ref(false)
const interfaces = ref<NetworkInterfaceInfo[]>([])
const ports = ref<ListeningPortInfo[]>([])
const busyIface = ref('')
const rollback = ref<NetworkRollbackStatus>({ active: false, remaining_sec: 0 })
const rollbackRemaining = ref(0)
const rollbackBusy = ref(false)
let rollbackTimer: number | null = null

// ── Cron state ──
const cronOSUser = ref('')
const cronTasks = ref<CronTask[]>([])
const runningCronId = ref<number | null>(null)
const cronModalOpen = ref(false)
const editingCronId = ref<number | null>(null)
const savingCron = ref(false)
const cronForm = reactive({
  name: '',
  schedule: '0 3 * * *',
  kind: 'shell' as 'shell' | 'webhook',
  command: '',
  work_dir: '',
  webhook_url: '',
  webhook_method: 'POST',
  timeout_sec: 300,
  enabled: true,
})

const historyModalOpen = ref(false)
const historyTask = ref<CronTask | null>(null)
const historyLoading = ref(false)
const cronRuns = ref<CronRun[]>([])

const cronPresets = computed(() => [
  { label: t('ops.cronPreset5m'), expr: '*/5 * * * *' },
  { label: t('ops.cronPreset30m'), expr: '@every 30m' },
  { label: t('ops.cronPresetHourly'), expr: '@hourly' },
  { label: t('ops.cronPresetDaily3'), expr: '0 3 * * *' },
  { label: t('ops.cronPresetWeekly'), expr: '0 0 * * 0' },
])

const searchPlaceholder = computed(() => {
  switch (activeTab.value) {
    case 'processes':
      return t('ops.searchProcesses')
    case 'services':
      return t('ops.searchServices')
    case 'network':
      return t('ops.searchNetwork')
    case 'cron':
      return t('ops.searchCron')
  }
})

// ── Computed filters ──
const filteredProcesses = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const base = q
    ? processes.value.filter(
        (p) =>
          String(p.pid).includes(q) ||
          p.name.toLowerCase().includes(q) ||
          p.username.toLowerCase().includes(q) ||
          p.cmdline.toLowerCase().includes(q),
      )
    : [...processes.value]

  base.sort((a, b) => {
    if (procSortBy.value === 'mem') {
      return b.mem_rss - a.mem_rss || b.cpu_percent - a.cpu_percent
    }
    if (procSortBy.value === 'pid') {
      return a.pid - b.pid
    }
    return b.cpu_percent - a.cpu_percent || b.mem_rss - a.mem_rss
  })
  return base
})

const svcCounts = computed(() => {
  let active = 0
  let failed = 0
  let inactive = 0
  for (const s of services.value) {
    if (s.active_state === 'active') active++
    else if (s.active_state === 'failed') failed++
    else inactive++
  }
  return { active, failed, inactive }
})

const filteredServices = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return services.value.filter((s) => {
    if (svcFilter.value === 'active' && s.active_state !== 'active') return false
    if (svcFilter.value === 'failed' && s.active_state !== 'failed') return false
    if (svcFilter.value === 'inactive' && (s.active_state === 'active' || s.active_state === 'failed')) {
      return false
    }
    if (!q) return true
    return s.unit.toLowerCase().includes(q) || s.description.toLowerCase().includes(q)
  })
})

const filteredInterfaces = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return interfaces.value
  return interfaces.value.filter(
    (ifa) =>
      ifa.name.toLowerCase().includes(q) ||
      ifa.hardware_addr.toLowerCase().includes(q) ||
      (ifa.ipv4 ?? []).some((ip) => ip.toLowerCase().includes(q)) ||
      (ifa.ipv6 ?? []).some((ip) => ip.toLowerCase().includes(q)),
  )
})

const filteredPorts = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return ports.value
  return ports.value.filter(
    (pt) =>
      String(pt.port).includes(q) ||
      pt.protocol.toLowerCase().includes(q) ||
      pt.local_addr.toLowerCase().includes(q) ||
      pt.process_name.toLowerCase().includes(q) ||
      String(pt.pid).includes(q),
  )
})

const filteredCronTasks = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return cronTasks.value
  return cronTasks.value.filter(
    (task) =>
      task.name.toLowerCase().includes(q) ||
      task.schedule.toLowerCase().includes(q) ||
      task.command.toLowerCase().includes(q) ||
      task.webhook_url.toLowerCase().includes(q),
  )
})

// ── Rollback live countdown ──
function applyRollbackStatus(st?: NetworkRollbackStatus | null) {
  rollback.value = st ?? { active: false, remaining_sec: 0 }
  rollbackRemaining.value = rollback.value.remaining_sec ?? 0
  if (rollbackTimer !== null) {
    window.clearInterval(rollbackTimer)
    rollbackTimer = null
  }
  if (rollback.value.active && rollbackRemaining.value > 0) {
    rollbackTimer = window.setInterval(() => {
      if (rollbackRemaining.value > 1) {
        rollbackRemaining.value--
      } else {
        rollbackRemaining.value = 0
        if (rollbackTimer !== null) {
          window.clearInterval(rollbackTimer)
          rollbackTimer = null
        }
        void loadNetwork()
      }
    }, 1000)
  }
}

// ── Loaders ──
async function loadProcesses() {
  loading.value = true
  try {
    const { data, error } = await apiClient.GET('/api/v1/ops/processes')
    if (error || !data) {
      toast.error(extractApiError(error))
      return
    }
    serviceFeatureEnabled.value = data.service_feature_enabled
    currentOSUser.value = data.current_os_user
    processes.value = data.processes ?? []
  } finally {
    loading.value = false
  }
}

async function loadServices() {
  loading.value = true
  try {
    const { data, error } = await apiClient.GET('/api/v1/ops/services')
    if (error || !data) {
      toast.error(extractApiError(error))
      return
    }
    servicesSupported.value = data.supported
    serviceFeatureEnabled.value = data.service_feature_enabled
    services.value = data.services ?? []
  } finally {
    loading.value = false
  }
}

async function loadNetwork() {
  loading.value = true
  try {
    const { data, error } = await apiClient.GET('/api/v1/ops/network')
    if (error || !data) {
      toast.error(extractApiError(error))
      return
    }
    networkFeatureEnabled.value = data.network_feature_enabled
    interfaces.value = data.interfaces ?? []
    ports.value = data.ports ?? []
    applyRollbackStatus(data.rollback)
  } finally {
    loading.value = false
  }
}

async function loadCronTasks() {
  loading.value = true
  try {
    const { data, error } = await apiClient.GET('/api/v1/ops/cron')
    if (error || !data) {
      toast.error(extractApiError(error))
      return
    }
    cronOSUser.value = data.current_os_user
    cronTasks.value = data.tasks ?? []
  } finally {
    loading.value = false
  }
}

function switchTab(tab: OpsTab) {
  activeTab.value = tab
  searchQuery.value = ''
  void refreshActiveTab()
}

function refreshActiveTab() {
  switch (activeTab.value) {
    case 'processes':
      return loadProcesses()
    case 'services':
      return loadServices()
    case 'network':
      return loadNetwork()
    case 'cron':
      return loadCronTasks()
  }
}

// ── Process actions ──
function canSignalProcess(proc: ProcessInfo): boolean {
  if (proc.pid <= 1) return false
  return proc.own_process || serviceFeatureEnabled.value
}

async function sendProcessSignal(proc: ProcessInfo, signal: 'TERM' | 'KILL') {
  if (!window.confirm(t('ops.confirmSignal', { name: proc.name, pid: proc.pid, signal }))) {
    return
  }
  signalingPid.value = proc.pid
  try {
    const { error } = await apiClient.POST('/api/v1/ops/processes/{pid}/signal', {
      params: { path: { pid: proc.pid } },
      body: { signal },
    })
    if (error) {
      toast.error(extractApiError(error))
      return
    }
    toast.success(t('ops.signalSent', { pid: proc.pid, signal }))
    await loadProcesses()
  } finally {
    signalingPid.value = null
  }
}

// ── Service actions ──
function serviceStateBadgeClass(state: string): string {
  switch (state) {
    case 'active':
      return 'bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/25'
    case 'failed':
      return 'bg-rose-500/15 text-rose-300 ring-1 ring-rose-400/30'
    case 'activating':
    case 'deactivating':
      return 'bg-amber-500/15 text-amber-300 ring-1 ring-amber-400/25'
    default:
      return 'bg-zinc-800/80 text-zinc-400 ring-1 ring-white/10'
  }
}

async function runServiceAction(
  svc: SystemdServiceInfo,
  action: 'start' | 'stop' | 'restart' | 'enable' | 'disable',
) {
  if (action === 'stop' && !window.confirm(t('ops.confirmSvcStop', { unit: svc.unit }))) {
    return
  }
  busyServiceUnit.value = svc.unit
  try {
    const { error } = await apiClient.POST('/api/v1/ops/services/{unit}/action', {
      params: { path: { unit: svc.unit } },
      body: { action },
    })
    if (error) {
      toast.error(extractApiError(error))
      return
    }
    toast.success(t('ops.svcActionDone', { unit: svc.unit, action }))
    await loadServices()
  } finally {
    busyServiceUnit.value = ''
  }
}

async function openServiceLogs(unit: string) {
  logsUnit.value = unit
  logsModalOpen.value = true
  await fetchServiceLogs()
}

async function fetchServiceLogs() {
  if (!logsUnit.value) return
  logsLoading.value = true
  try {
    const { data, error } = await apiClient.GET('/api/v1/ops/services/{unit}/logs', {
      params: {
        path: { unit: logsUnit.value },
        query: { lines: logsLines.value },
      },
    })
    if (error || !data) {
      logsContent.value = extractApiError(error)
      logsSource.value = ''
      return
    }
    logsContent.value = data.content ?? ''
    logsSource.value = data.source ?? ''
  } finally {
    logsLoading.value = false
  }
}

// ── Network actions & 60s rollback ──
async function runIfaceAction(ifaceName: string, action: 'up' | 'down' | 'renew_dhcp') {
  if (action === 'down' && !window.confirm(t('ops.confirmIfaceDown', { iface: ifaceName }))) {
    return
  }
  busyIface.value = ifaceName
  try {
    const { data, error } = await apiClient.POST('/api/v1/ops/network/interfaces/{name}/action', {
      params: { path: { name: ifaceName } },
      body: { action },
    })
    if (error || !data) {
      toast.error(extractApiError(error))
      return
    }
    toast.success(data.message)
    applyRollbackStatus(data.rollback)
    await loadNetwork()
  } finally {
    busyIface.value = ''
  }
}

async function confirmNetworkRollback() {
  rollbackBusy.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/ops/network/rollback/confirm', {
      body: { token: rollback.value.token },
    })
    if (error) {
      toast.error(extractApiError(error))
      return
    }
    toast.success(t('ops.rollbackConfirmed'))
    applyRollbackStatus(data?.rollback)
  } finally {
    rollbackBusy.value = false
  }
}

async function revertNetworkRollback() {
  rollbackBusy.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/ops/network/rollback/revert', {
      body: { token: rollback.value.token },
    })
    if (error) {
      toast.error(extractApiError(error))
      return
    }
    toast.success(t('ops.rollbackReverted'))
    applyRollbackStatus(data?.rollback)
    await loadNetwork()
  } finally {
    rollbackBusy.value = false
  }
}

// ── Cron actions ──
function cronStatusBadgeClass(status: string): string {
  switch (status) {
    case 'success':
      return 'bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/25'
    case 'failed':
      return 'bg-rose-500/15 text-rose-300 ring-1 ring-rose-400/30'
    case 'running':
      return 'bg-sky-500/15 text-sky-300 ring-1 ring-sky-400/30'
    default:
      return 'bg-white/8 text-zinc-400'
  }
}

function cronStatusLabel(status: string): string {
  switch (status) {
    case 'success':
      return t('ops.cronStatusSuccess')
    case 'failed':
      return t('ops.cronStatusFailed')
    case 'running':
      return t('ops.cronStatusRunning')
    default:
      return status
  }
}

function openCronModal(task?: CronTask) {
  if (task) {
    editingCronId.value = task.id
    cronForm.name = task.name
    cronForm.schedule = task.schedule
    cronForm.kind = task.kind === 'webhook' ? 'webhook' : 'shell'
    cronForm.command = task.command
    cronForm.work_dir = task.work_dir
    cronForm.webhook_url = task.webhook_url
    cronForm.webhook_method = task.webhook_method || 'POST'
    cronForm.timeout_sec = task.timeout_sec || 300
    cronForm.enabled = task.enabled
  } else {
    editingCronId.value = null
    cronForm.name = ''
    cronForm.schedule = '0 3 * * *'
    cronForm.kind = 'shell'
    cronForm.command = ''
    cronForm.work_dir = ''
    cronForm.webhook_url = ''
    cronForm.webhook_method = 'POST'
    cronForm.timeout_sec = 300
    cronForm.enabled = true
  }
  cronModalOpen.value = true
}

async function submitCronTask() {
  savingCron.value = true
  try {
    const payload = {
      name: cronForm.name,
      schedule: cronForm.schedule,
      kind: cronForm.kind,
      command: cronForm.kind === 'shell' ? cronForm.command : '',
      work_dir: cronForm.kind === 'shell' ? cronForm.work_dir : '',
      webhook_url: cronForm.kind === 'webhook' ? cronForm.webhook_url : '',
      webhook_method: cronForm.kind === 'webhook' ? cronForm.webhook_method : 'POST',
      timeout_sec: cronForm.timeout_sec,
      enabled: cronForm.enabled,
    }
    const resp = editingCronId.value
      ? await apiClient.PUT('/api/v1/ops/cron/{id}', {
          params: { path: { id: editingCronId.value } },
          body: payload,
        })
      : await apiClient.POST('/api/v1/ops/cron', { body: payload })

    if (resp.error) {
      toast.error(extractApiError(resp.error))
      return
    }
    toast.success(t('ops.cronSaved'))
    cronModalOpen.value = false
    await loadCronTasks()
  } finally {
    savingCron.value = false
  }
}

async function toggleCronTask(task: CronTask) {
  const { error } = await apiClient.PUT('/api/v1/ops/cron/{id}', {
    params: { path: { id: task.id } },
    body: {
      name: task.name,
      schedule: task.schedule,
      kind: task.kind,
      command: task.command,
      work_dir: task.work_dir,
      webhook_url: task.webhook_url,
      webhook_method: task.webhook_method,
      timeout_sec: task.timeout_sec,
      enabled: !task.enabled,
    },
  })
  if (error) {
    toast.error(extractApiError(error))
    return
  }
  await loadCronTasks()
}

async function deleteCronTask(task: CronTask) {
  if (!window.confirm(t('ops.cronConfirmDelete', { name: task.name }))) {
    return
  }
  const { error } = await apiClient.DELETE('/api/v1/ops/cron/{id}', {
    params: { path: { id: task.id } },
  })
  if (error) {
    toast.error(extractApiError(error))
    return
  }
  toast.success(t('ops.cronDeleted'))
  await loadCronTasks()
}

async function runCronNow(task: CronTask) {
  runningCronId.value = task.id
  try {
    const { data, error } = await apiClient.POST('/api/v1/ops/cron/{id}/run', {
      params: { path: { id: task.id } },
    })
    if (error || !data) {
      toast.error(extractApiError(error))
      return
    }
    toast.success(
      t('ops.cronRunDone', {
        status: cronStatusLabel(data.status),
        ms: data.duration_ms,
      }),
    )
    await loadCronTasks()
  } finally {
    runningCronId.value = null
  }
}

async function openCronHistory(task: CronTask) {
  historyTask.value = task
  historyModalOpen.value = true
  historyLoading.value = true
  try {
    const { data, error } = await apiClient.GET('/api/v1/ops/cron/{id}/runs', {
      params: { path: { id: task.id }, query: { limit: 30 } },
    })
    if (error || !data) {
      toast.error(extractApiError(error))
      return
    }
    cronRuns.value = data.runs ?? []
  } finally {
    historyLoading.value = false
  }
}

function formatTime(iso?: string): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString()
}

// React to real-time feature unlocks & cron completions via SSE
watch(
  () => telemetry.featuresTick,
  () => {
    void refreshActiveTab()
  },
)

watch(
  () => telemetry.cronTick,
  () => {
    if (activeTab.value === 'cron') {
      void loadCronTasks()
    }
  },
)

onMounted(async () => {
  if (telemetry.features.length === 0) {
    await telemetry.fetchFeatures()
  }
  await loadProcesses()
})

onBeforeUnmount(() => {
  if (rollbackTimer !== null) {
    window.clearInterval(rollbackTimer)
    rollbackTimer = null
  }
})
</script>
