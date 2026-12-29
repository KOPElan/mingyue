<template>
  <!-- 2格：CPU 与系统负载 -->
  <div v-if="type === 'cpu_load'" class="space-y-3.5 relative">
    <div class="absolute -right-8 -top-8 w-28 h-28 rounded-full bg-sky-500/10 blur-2xl pointer-events-none" />
    <div class="flex items-center justify-between">
      <span class="my-xs font-medium text-muted">{{ t('home.cpuLoad') }}</span>
      <Cpu class="size-icon-md text-sky-400" />
    </div>
    <div class="flex items-baseline justify-between">
      <div class="text-3xl font-semibold text-fg">
        {{ (snap?.cpu_percent ?? 0).toFixed(1) }}<span class="text-base text-info ml-0.5">%</span>
      </div>
      <span class="text-xs text-muted">{{ t('home.cores', { count: snap?.cpu_cores ?? '-' }) }}</span>
    </div>
    <MyProgress
      :value="snap?.cpu_percent ?? 0"
      :aria-label="t('home.cpuLoad')"
      height="0.375rem" fill="linear-gradient(90deg, var(--color-sky-400), var(--color-cyan-300))"
    />
    <div class="flex items-center justify-between widget-detail text-muted">
      <span>{{ t('home.arch', { os: snap?.os ?? 'linux', arch: snap?.arch ?? 'amd64' }) }}</span>
      <span v-if="snap && (snap.load1 > 0 || snap.os === 'linux')">
        Load: {{ snap.load1 }} / {{ snap.load5 }} / {{ snap.load15 }}
      </span>
    </div>
  </div>

  <!-- 2格：内存与主存储池 -->
  <div v-else-if="type === 'mem_storage'" class="space-y-3 relative">
    <div class="absolute -right-8 -top-8 w-28 h-28 rounded-full bg-violet-500/10 blur-2xl pointer-events-none" />
    <div class="flex items-center justify-between">
      <span class="my-xs font-medium text-muted">{{ t('home.memStorage') }}</span>
      <HardDrive class="size-icon-md text-violet-400" />
    </div>
    <div class="space-y-1.5">
      <div class="flex items-center justify-between text-xs">
        <span class="text-fg">{{ t('home.memory', { percent: (snap?.mem_percent ?? 0).toFixed(0) }) }}</span>
        <span class="text-muted">{{ formatBytes(snap?.mem_used) }} / {{ formatBytes(snap?.mem_total) }}</span>
      </div>
      <MyProgress
        :value="snap?.mem_percent ?? 0"
        :aria-label="t('home.memory', { percent: (snap?.mem_percent ?? 0).toFixed(0) })"
        height="0.375rem" fill="linear-gradient(90deg, var(--color-violet-400), var(--color-fuchsia-400))"
      />
    </div>
    <div class="space-y-1.5 pt-1">
      <div class="flex items-center justify-between text-xs">
        <span class="text-fg">
          {{ t('home.disk', { mount: snap?.disk_mount ?? '/', percent: (snap?.disk_percent ?? 0).toFixed(0) }) }}
        </span>
        <span class="text-muted">{{ formatBytes(snap?.disk_used) }} / {{ formatBytes(snap?.disk_total) }}</span>
      </div>
      <MyProgress
        :value="snap?.disk_percent ?? 0"
        :aria-label="t('home.disk', { mount: snap?.disk_mount ?? '/', percent: (snap?.disk_percent ?? 0).toFixed(0) })"
        height="0.375rem" fill="linear-gradient(90deg, var(--color-emerald-400), var(--color-teal-300))"
      />
    </div>
  </div>

  <!-- 2格：实时上下行网络吞吐 -->
  <div v-else-if="type === 'network_io'" class="flex flex-col justify-between h-full space-y-2.5 relative">
    <div class="absolute -right-8 -top-8 w-28 h-28 rounded-full bg-emerald-500/10 blur-2xl pointer-events-none" />
    <div class="flex items-center justify-between">
      <span class="my-xs font-medium text-muted">{{ t('home.network') }}</span>
      <Activity class="size-icon-md text-emerald-400" />
    </div>
    <div class="grid grid-cols-2 gap-3 py-1">
      <div class="rounded-xl bg-(--my-ctrl-bg) border border-(--my-ctrl-border) px-3 py-2.5">
        <div class="flex items-center gap-1 widget-detail text-success">
          <ArrowDown class="size-icon-sm" />
          <span>{{ t('home.rxSpeed') }}</span>
        </div>
        <div class="mt-1 text-xl font-semibold text-fg">
          {{ rxSpeed.value }}
          <span class="text-xs font-normal text-muted">{{ rxSpeed.unit }}</span>
        </div>
      </div>
      <div class="rounded-xl bg-(--my-ctrl-bg) border border-(--my-ctrl-border) px-3 py-2.5">
        <div class="flex items-center gap-1 widget-detail text-info">
          <ArrowUp class="size-icon-sm" />
          <span>{{ t('home.txSpeed') }}</span>
        </div>
        <div class="mt-1 text-xl font-semibold text-fg">
          {{ txSpeed.value }}
          <span class="text-xs font-normal text-muted">{{ txSpeed.unit }}</span>
        </div>
      </div>
    </div>
    <div class="flex items-center justify-between widget-detail text-muted">
      <span>{{ t('home.rxTotal', { bytes: formatBytes(snap?.net_rx_total) }) }}</span>
      <span>{{ t('home.txTotal', { bytes: formatBytes(snap?.net_tx_total) }) }}</span>
    </div>
  </div>

  <!-- 2格：CPU 趋势折线图 -->
  <div v-else-if="type === 'cpu_chart'" class="flex flex-col justify-between h-full space-y-2.5 relative">
    <div class="absolute -right-8 -top-8 w-28 h-28 rounded-full bg-sky-500/10 blur-2xl pointer-events-none" />
    <div class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-1.5 min-w-0">
        <Cpu class="size-icon-md text-sky-400 shrink-0" />
        <span class="my-xs font-medium text-muted truncate">{{ t('widget.cpu_chart.title') }}</span>
      </div>
      <div class="text-xl font-semibold text-fg shrink-0">
        {{ (snap?.cpu_percent ?? 0).toFixed(1) }}<span class="text-xs text-info ml-0.5">%</span>
      </div>
    </div>
    <div class="py-0.5">
      <SparklineChart :values="cpuSeries" :max="100" color="var(--color-sky-400)" :height="52" show-grid />
    </div>
    <div class="flex items-center justify-between widget-detail text-muted">
      <span>{{ t('home.cores', { count: snap?.cpu_cores ?? '-' }) }}</span>
      <span v-if="snap && (snap.load1 > 0 || snap.os === 'linux')">
        Load: {{ snap.load1 }} / {{ snap.load5 }} / {{ snap.load15 }}
      </span>
    </div>
  </div>

  <!-- 2格：内存趋势折线图 -->
  <div v-else-if="type === 'mem_chart'" class="flex flex-col justify-between h-full space-y-2.5 relative">
    <div class="absolute -right-8 -top-8 w-28 h-28 rounded-full bg-violet-500/10 blur-2xl pointer-events-none" />
    <div class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-1.5 min-w-0">
        <MemoryStick class="size-icon-md text-violet-400 shrink-0" />
        <span class="my-xs font-medium text-muted truncate">{{ t('widget.mem_chart.title') }}</span>
      </div>
      <div class="text-xl font-semibold text-fg shrink-0">
        {{ (snap?.mem_percent ?? 0).toFixed(0) }}<span class="text-xs widget-violet ml-0.5">%</span>
      </div>
    </div>
    <div class="py-0.5">
      <SparklineChart :values="memSeries" :max="100" color="var(--color-violet-400)" :height="52" show-grid />
    </div>
    <div class="flex items-center justify-between widget-detail text-muted">
      <span>{{ formatBytes(snap?.mem_used) }} / {{ formatBytes(snap?.mem_total) }}</span>
      <span>{{ t('home.disk', { mount: snap?.disk_mount ?? '/', percent: (snap?.disk_percent ?? 0).toFixed(0) }) }}</span>
    </div>
  </div>

  <!-- 2格：网速趋势折线图 -->
  <div v-else-if="type === 'net_chart'" class="flex flex-col justify-between h-full space-y-2.5 relative">
    <div class="absolute -right-8 -top-8 w-28 h-28 rounded-full bg-emerald-500/10 blur-2xl pointer-events-none" />
    <div class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-1.5 min-w-0">
        <Activity class="size-icon-md text-emerald-400 shrink-0" />
        <span class="my-xs font-medium text-muted truncate">{{ t('widget.net_chart.title') }}</span>
      </div>
      <div class="flex items-center gap-2.5 text-xs font-mono shrink-0">
        <span class="text-success">↓ {{ rxSpeed.value }}<span class="widget-meta text-muted ml-0.5">{{ rxSpeed.unit }}</span></span>
        <span class="text-info">↑ {{ txSpeed.value }}<span class="widget-meta text-muted ml-0.5">{{ txSpeed.unit }}</span></span>
      </div>
    </div>
    <div class="py-0.5">
      <SparklineChart
        :values="netRxSeries"
        :secondary="netTxSeries"
        color="var(--color-emerald-400)"
        secondary-color="var(--color-sky-400)"
        :height="52"
        show-grid
      />
    </div>
    <div class="flex items-center justify-between widget-detail text-muted">
      <span>{{ t('home.rxTotal', { bytes: formatBytes(snap?.net_rx_total) }) }}</span>
      <span>{{ t('home.txTotal', { bytes: formatBytes(snap?.net_tx_total) }) }}</span>
    </div>
  </div>

  <!-- 2格：天气标准卡片 -->
  <div v-else-if="type === 'weather_card'" class="flex flex-col justify-between h-full space-y-2.5">
    <div class="flex items-center justify-between gap-2">
      <div class="min-w-0">
        <div class="my-xs font-medium text-muted truncate">
          {{ weather?.city || t('widget.weather_card.title') }}
        </div>
        <div v-if="weather?.available" class="widget-detail text-muted mt-0.5">
          {{ t(weatherMeta.labelKey) }} · {{ Math.round(weather.temp_min_c) }}° / {{ Math.round(weather.temp_max_c) }}°
        </div>
      </div>
      <component :is="weatherMeta.icon" class="w-7 h-7 shrink-0" :class="weatherMeta.colorClass" />
    </div>
    <template v-if="weather?.available">
      <div class="flex items-baseline justify-between gap-3">
        <div class="text-3xl font-semibold text-fg">
          {{ Math.round(weather.temp_c) }}<span class="text-lg text-muted ml-0.5">°C</span>
        </div>
        <div class="grid grid-cols-2 gap-x-3 gap-y-0.5 widget-detail text-muted text-right">
          <span>{{ t('weather.feelsLike', { temp: Math.round(weather.feels_like_c) }) }}</span>
          <span>{{ t('weather.humidity', { val: weather.humidity }) }}</span>
          <span class="col-span-2">{{ t('weather.wind', { val: Math.round(weather.wind_kmh) }) }}</span>
        </div>
      </div>
    </template>
    <div v-else class="text-xs text-muted py-2">
      {{ t('weather.notConfigured') }}
    </div>
  </div>

  <!-- 1格：天气紧凑卡片 -->
  <div v-else-if="type === 'weather_mini'" class="flex flex-col justify-between h-full space-y-2">
    <div class="flex items-center justify-between gap-1">
      <span class="widget-title truncate">{{ weather?.city || t('widget.weather_mini.title') }}</span>
      <component :is="weatherMeta.icon" class="size-icon-md shrink-0" :class="weatherMeta.colorClass" />
    </div>
    <div v-if="weather?.available" class="text-2xl font-semibold text-fg leading-none">
      {{ Math.round(weather.temp_c) }}<span class="text-xs text-muted ml-0.5">°C</span>
    </div>
    <div v-else class="text-lg font-medium text-muted leading-none">—</div>
    <div class="widget-meta text-muted truncate">
      {{ weather?.available ? t(weatherMeta.labelKey) : t('weather.notConfiguredShort') }}
    </div>
  </div>

  <!-- 2格：Top 进程 -->
  <div v-else-if="type === 'top_procs'" class="flex flex-col justify-between h-full space-y-2.5">
    <div class="flex items-center justify-between">
      <span class="my-xs font-medium text-muted">{{ t('widget.top_procs.title') }}</span>
      <ListTree class="size-icon-md text-sky-400 shrink-0" />
    </div>
    <div v-if="procs.items.length > 0" class="space-y-1.5 widget-detail">
      <div
        v-for="p in procs.items"
        :key="p.pid"
        class="flex items-center justify-between gap-2 rounded-lg bg-(--my-ctrl-bg) px-2 py-1"
      >
        <span class="text-fg truncate flex-1">{{ p.name }}</span>
        <span class="font-mono text-info shrink-0">{{ p.cpu_percent.toFixed(1) }}%</span>
        <span class="font-mono widget-violet shrink-0 w-10 text-right">{{ p.mem_percent.toFixed(1) }}%</span>
      </div>
    </div>
    <div v-else class="text-xs text-muted py-4 text-center">
      {{ procs.loaded ? '—' : '...' }}
    </div>
  </div>

  <!-- 1格：主机温度紧凑卡 -->
  <div v-else-if="type === 'temp_mini'" class="flex flex-col justify-between h-full space-y-2.5">
    <div class="flex items-center justify-between">
      <span class="widget-title truncate">{{ t('widget.temp_mini.title') }}</span>
      <Thermometer class="size-icon-sm text-amber-400 shrink-0" />
    </div>
    <div class="text-2xl font-semibold text-fg">
      <template v-if="snap && snap.temp_celsius > 0">
        {{ snap.temp_celsius.toFixed(1) }}<span class="text-xs text-warning ml-0.5">°C</span>
      </template>
      <template v-else>—</template>
    </div>
    <div class="widget-meta text-muted truncate">
      {{ snap?.temp_sensor || t('widget.tempUnavailable') }}
    </div>
  </div>

  <!-- 1格：磁盘 I/O 紧凑卡 -->
  <div v-else-if="type === 'disk_io_mini'" class="flex flex-col justify-between h-full space-y-2">
    <div class="flex items-center justify-between">
      <span class="widget-title truncate">{{ t('widget.disk_io_mini.title') }}</span>
      <HardDrive class="size-icon-sm text-cyan-400 shrink-0" />
    </div>
    <div class="space-y-1 font-mono text-xs">
      <div class="flex items-center justify-between text-info">
        <span>R</span>
        <span class="font-semibold text-fg">{{ diskReadSpeed.value }} <span class="widget-meta text-muted">{{ diskReadSpeed.unit }}</span></span>
      </div>
      <div class="flex items-center justify-between text-warning">
        <span>W</span>
        <span class="font-semibold text-fg">{{ diskWriteSpeed.value }} <span class="widget-meta text-muted">{{ diskWriteSpeed.unit }}</span></span>
      </div>
    </div>
  </div>

  <!-- 1格：系统服务状态紧凑卡 -->
  <div v-else-if="type === 'services_mini'" class="flex flex-col justify-between h-full space-y-2.5">
    <div class="flex items-center justify-between">
      <span class="widget-title truncate">{{ t('widget.services_mini.title') }}</span>
      <ServerCog class="size-icon-sm text-emerald-400 shrink-0" />
    </div>
    <div v-if="svc.supported && svc.total > 0" class="space-y-1">
      <div class="flex items-center justify-between text-xs">
        <span class="inline-flex items-center gap-1.5 text-success">
          <span class="w-1.5 h-1.5 rounded-full bg-emerald-400" />
          {{ t('widget.svcActive') }}
        </span>
        <span class="text-base font-semibold text-fg font-mono">{{ svc.activeCount }}</span>
      </div>
      <div class="flex items-center justify-between text-xs">
        <span class="inline-flex items-center gap-1.5 text-danger">
          <span class="w-1.5 h-1.5 rounded-full bg-rose-400" />
          {{ t('widget.svcFailed') }}
        </span>
        <span class="text-base font-semibold font-mono" :class="svc.failedCount > 0 ? 'text-danger' : 'text-muted'">{{ svc.failedCount }}</span>
      </div>
    </div>
    <div v-else class="text-sm font-medium text-muted">
      {{ svc.loaded ? '—' : '...' }}
    </div>
    <div class="widget-meta text-muted truncate">
      {{ svc.supported ? t('widget.svcTotal', { count: svc.total }) : 'systemd' }}
    </div>
  </div>

  <!-- 1格：Docker 容器状态紧凑卡 -->
  <div v-else-if="type === 'docker_mini'" class="flex flex-col justify-between h-full space-y-2.5">
    <div class="flex items-center justify-between">
      <span class="widget-title truncate">{{ t('widget.docker_mini.title') }}</span>
      <Box class="size-icon-sm text-cyan-400 shrink-0" />
    </div>
    <div v-if="docker.enabled && docker.running" class="space-y-1">
      <div class="flex items-center justify-between text-xs">
        <span class="inline-flex items-center gap-1.5 text-success">
          <span class="w-1.5 h-1.5 rounded-full bg-emerald-400" />
          {{ t('widget.dockerRunning') }}
        </span>
        <span class="text-base font-semibold text-fg font-mono">{{ docker.runningCount }}</span>
      </div>
      <div class="flex items-center justify-between text-xs">
        <span class="inline-flex items-center gap-1.5 text-muted">
          <span class="w-1.5 h-1.5 rounded-full bg-zinc-500" />
          {{ t('widget.dockerStopped') }}
        </span>
        <span class="text-base font-semibold text-fg font-mono">{{ docker.stoppedCount }}</span>
      </div>
    </div>
    <div v-else class="text-sm font-medium text-muted">
      {{ docker.loaded ? t('widget.dockerOffline') : '...' }}
    </div>
    <div class="widget-meta text-muted truncate">
      {{ docker.enabled && docker.running ? t('widget.dockerTotal', { count: docker.total }) : 'Docker Engine' }}
    </div>
  </div>

  <!-- 1格：AI Agents 任务状态紧凑卡 -->
  <div v-else-if="type === 'agents_mini'" class="flex flex-col justify-between h-full space-y-2.5">
    <div class="flex items-center justify-between">
      <span class="widget-title truncate">{{ t('widget.agents_mini.title') }}</span>
      <Bot class="size-icon-sm text-violet-400 shrink-0" />
    </div>
    <div v-if="agents.enabled" class="space-y-1">
      <div class="flex items-center justify-between text-xs">
        <span class="inline-flex items-center gap-1.5 text-info">
          <span class="w-1.5 h-1.5 rounded-full bg-violet-400" :class="agents.runningCount > 0 ? 'animate-pulse' : ''" />
          {{ t('widget.agentsRunning') }}
        </span>
        <span class="text-base font-semibold text-fg font-mono">{{ agents.runningCount }}</span>
      </div>
      <div class="flex items-center justify-between text-xs">
        <span class="inline-flex items-center gap-1.5" :class="agents.waitingApprovalCount > 0 ? 'text-warning' : 'text-success'">
          <span class="w-1.5 h-1.5 rounded-full" :class="agents.waitingApprovalCount > 0 ? 'bg-amber-400 animate-pulse' : 'bg-emerald-400'" />
          {{ agents.waitingApprovalCount > 0 ? t('widget.agentsWaiting') : t('widget.agentsReview') }}
        </span>
        <span class="text-base font-semibold font-mono" :class="agents.waitingApprovalCount > 0 ? 'text-warning' : 'text-fg'">
          {{ agents.waitingApprovalCount > 0 ? agents.waitingApprovalCount : agents.inReviewCount }}
        </span>
      </div>
    </div>
    <div v-else class="text-sm font-medium text-muted">
      {{ agents.loaded ? t('gate.locked') : '...' }}
    </div>
    <div class="widget-meta text-muted truncate">
      {{ agents.enabled ? t('widget.agentsProjects', { count: agents.projectCount }) : 'AI Agents' }}
    </div>
  </div>

  <!-- 1格：CPU 折线图紧凑卡 -->
  <div v-else-if="type === 'cpu_chart_mini'" class="flex flex-col justify-between h-full space-y-1.5">
    <div class="flex items-center justify-between gap-1">
      <span class="widget-title truncate">{{ t('widget.cpu_chart_mini.title') }}</span>
      <Cpu class="size-icon-sm text-sky-400 shrink-0" />
    </div>
    <div class="text-xl font-semibold text-fg leading-none">
      {{ (snap?.cpu_percent ?? 0).toFixed(1) }}<span class="widget-detail text-info ml-0.5">%</span>
    </div>
    <SparklineChart :values="cpuSeries" :max="100" color="var(--color-sky-400)" :height="32" />
  </div>

  <!-- 1格：内存折线图紧凑卡 -->
  <div v-else-if="type === 'mem_chart_mini'" class="flex flex-col justify-between h-full space-y-1.5">
    <div class="flex items-center justify-between gap-1">
      <span class="widget-title truncate">{{ t('widget.mem_chart_mini.title') }}</span>
      <MemoryStick class="size-icon-sm text-violet-400 shrink-0" />
    </div>
    <div class="text-xl font-semibold text-fg leading-none">
      {{ (snap?.mem_percent ?? 0).toFixed(0) }}<span class="widget-detail widget-violet ml-0.5">%</span>
    </div>
    <SparklineChart :values="memSeries" :max="100" color="var(--color-violet-400)" :height="32" />
  </div>

  <!-- 1格：实时网速折线图紧凑卡 -->
  <div v-else-if="type === 'net_chart_mini'" class="flex flex-col justify-between h-full space-y-1.5">
    <div class="flex items-center justify-between gap-1">
      <span class="widget-title truncate">{{ t('widget.net_chart_mini.title') }}</span>
      <Activity class="size-icon-sm text-emerald-400 shrink-0" />
    </div>
    <div class="flex items-center justify-between widget-meta font-mono leading-none">
      <span class="text-success truncate">↓{{ rxSpeed.value }}{{ rxSpeed.unit }}</span>
      <span class="text-info truncate">↑{{ txSpeed.value }}{{ txSpeed.unit }}</span>
    </div>
    <SparklineChart
      :values="netRxSeries"
      :secondary="netTxSeries"
      color="var(--color-emerald-400)"
      secondary-color="var(--color-sky-400)"
      :height="32"
    />
  </div>

  <!-- 1格：CPU 紧凑卡 -->
  <div v-else-if="type === 'cpu_mini'" class="flex flex-col justify-between h-full space-y-2.5">
    <div class="flex items-center justify-between">
      <span class="widget-title truncate">{{ t('widget.cpu_mini.title') }}</span>
      <Cpu class="size-icon-sm text-sky-400 shrink-0" />
    </div>
    <div class="text-2xl font-semibold text-fg">
      {{ (snap?.cpu_percent ?? 0).toFixed(1) }}<span class="text-xs text-info ml-0.5">%</span>
    </div>
    <div class="space-y-1">
      <MyProgress
        :value="snap?.cpu_percent ?? 0"
        :aria-label="t('home.cpuLoad')"
        height="0.25rem" fill="var(--color-sky-400)"
      />
      <div class="widget-meta text-muted truncate">{{ t('home.cores', { count: snap?.cpu_cores ?? '-' }) }}</div>
    </div>
  </div>

  <!-- 1格：内存紧凑卡 -->
  <div v-else-if="type === 'mem_mini'" class="flex flex-col justify-between h-full space-y-2.5">
    <div class="flex items-center justify-between">
      <span class="widget-title truncate">{{ t('widget.mem_mini.title') }}</span>
      <MemoryStick class="size-icon-sm text-violet-400 shrink-0" />
    </div>
    <div class="text-2xl font-semibold text-fg">
      {{ (snap?.mem_percent ?? 0).toFixed(0) }}<span class="text-xs widget-violet ml-0.5">%</span>
    </div>
    <div class="space-y-1">
      <MyProgress
        :value="snap?.mem_percent ?? 0"
        :aria-label="t('home.memory', { percent: (snap?.mem_percent ?? 0).toFixed(0) })"
        height="0.25rem" fill="var(--color-violet-400)"
      />
      <div class="widget-meta text-muted truncate">{{ formatBytes(snap?.mem_used) }}</div>
    </div>
  </div>

  <!-- 1格：磁盘紧凑卡 -->
  <div v-else-if="type === 'disk_mini'" class="flex flex-col justify-between h-full space-y-2.5">
    <div class="flex items-center justify-between">
      <span class="widget-title truncate">{{ t('widget.disk_mini.title') }}</span>
      <HardDrive class="size-icon-sm text-emerald-400 shrink-0" />
    </div>
    <div class="text-2xl font-semibold text-fg">
      {{ (snap?.disk_percent ?? 0).toFixed(0) }}<span class="text-xs text-success ml-0.5">%</span>
    </div>
    <div class="space-y-1">
      <MyProgress
        :value="snap?.disk_percent ?? 0"
        :aria-label="t('home.disk', { mount: snap?.disk_mount ?? '/', percent: (snap?.disk_percent ?? 0).toFixed(0) })"
        height="0.25rem" fill="var(--color-emerald-400)"
      />
      <div class="widget-meta text-muted truncate">{{ formatBytes(snap?.disk_used) }} / {{ formatBytes(snap?.disk_total) }}</div>
    </div>
  </div>

  <!-- 1格：实时网速紧凑卡 -->
  <div v-else-if="type === 'net_mini'" class="flex flex-col justify-between h-full space-y-2">
    <div class="flex items-center justify-between">
      <span class="widget-title truncate">{{ t('widget.net_mini.title') }}</span>
      <Activity class="size-icon-sm text-emerald-400 shrink-0" />
    </div>
    <div class="space-y-1 font-mono text-xs">
      <div class="flex items-center justify-between text-success">
        <span>↓</span>
        <span class="font-semibold text-fg">{{ rxSpeed.value }} <span class="widget-meta text-muted">{{ rxSpeed.unit }}</span></span>
      </div>
      <div class="flex items-center justify-between text-info">
        <span>↑</span>
        <span class="font-semibold text-fg">{{ txSpeed.value }} <span class="widget-meta text-muted">{{ txSpeed.unit }}</span></span>
      </div>
    </div>
  </div>

  <!-- 1格：运行时间紧凑卡 -->
  <div v-else-if="type === 'uptime_mini'" class="flex flex-col justify-between h-full space-y-2.5">
    <div class="flex items-center justify-between">
      <span class="widget-title truncate">{{ t('widget.uptime_mini.title') }}</span>
      <Clock class="size-icon-sm text-amber-400 shrink-0" />
    </div>
    <div class="text-lg font-semibold text-fg truncate">
      {{ formatUptime(snap?.uptime_sec) }}
    </div>
    <div class="widget-meta text-muted truncate">{{ snap?.hostname || 'Linux Host' }}</div>
  </div>

  <!-- 1格：系统负载紧凑卡 -->
  <div v-else-if="type === 'load_mini'" class="flex flex-col justify-between h-full space-y-2.5">
    <div class="flex items-center justify-between">
      <span class="widget-title truncate">{{ t('widget.load_mini.title') }}</span>
      <Gauge class="size-icon-sm text-cyan-400 shrink-0" />
    </div>
    <div class="text-2xl font-semibold text-fg font-mono">
      {{ (snap?.load1 ?? 0).toFixed(2) }}
    </div>
    <div class="widget-meta text-muted font-mono truncate">
      {{ (snap?.load5 ?? 0).toFixed(2) }} · {{ (snap?.load15 ?? 0).toFixed(2) }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { MyProgress } from '@mingyue-ui/vue'
import { computed, onMounted, onUnmounted } from 'vue'
import { Activity, ArrowDown, ArrowUp, Bot, Box, Clock, Cpu, Gauge, HardDrive, ListTree, MemoryStick, ServerCog, Thermometer } from 'lucide-vue-next'
import SparklineChart from '@/components/SparklineChart.vue'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useTelemetryStore } from '@/stores/telemetry'
import { formatBytes, formatSpeed, formatUptime } from '@/utils/format'
import { resolveWeatherMeta } from '@/utils/weather'

const props = defineProps<{
  type: string
}>()

const { t } = useI18n()
const portal = usePortalStore()
const telemetry = useTelemetryStore()

const weather = computed(() => portal.weather)
const weatherMeta = computed(() =>
  resolveWeatherMeta(weather.value?.weather_code ?? 0, weather.value?.is_day ?? true),
)

const snap = computed(() => telemetry.snapshot)
const rxSpeed = computed(() => formatSpeed(snap.value?.net_rx_bytes_per_sec))
const txSpeed = computed(() => formatSpeed(snap.value?.net_tx_bytes_per_sec))
const diskReadSpeed = computed(() => formatSpeed(snap.value?.disk_read_bytes_per_sec))
const diskWriteSpeed = computed(() => formatSpeed(snap.value?.disk_write_bytes_per_sec))
const docker = computed(() => telemetry.dockerCounts)
const agents = computed(() => telemetry.agentsSummary)
const svc = computed(() => telemetry.servicesCounts)
const procs = computed(() => telemetry.topProcesses)

const cpuSeries = computed(() => {
  const pts = telemetry.history.map((p) => p.cpu_percent)
  if (pts.length >= 2) return pts
  const cur = snap.value?.cpu_percent ?? 0
  return [cur, cur]
})

const memSeries = computed(() => {
  const pts = telemetry.history.map((p) => p.mem_percent)
  if (pts.length >= 2) return pts
  const cur = snap.value?.mem_percent ?? 0
  return [cur, cur]
})

const netRxSeries = computed(() => {
  const pts = telemetry.history.map((p) => p.net_rx)
  if (pts.length >= 2) return pts
  const cur = snap.value?.net_rx_bytes_per_sec ?? 0
  return [cur, cur]
})

const netTxSeries = computed(() => {
  const pts = telemetry.history.map((p) => p.net_tx)
  if (pts.length >= 2) return pts
  const cur = snap.value?.net_tx_bytes_per_sec ?? 0
  return [cur, cur]
})

let pollTimer: ReturnType<typeof setInterval> | null = null

onMounted(() => {
  if (props.type === 'docker_mini') {
    void telemetry.fetchDockerCounts()
    pollTimer = setInterval(() => {
      void telemetry.fetchDockerCounts()
    }, 30_000)
  } else if (props.type === 'agents_mini') {
    void telemetry.fetchAgentsSummary()
    pollTimer = setInterval(() => {
      void telemetry.fetchAgentsSummary()
    }, 30_000)
  } else if (props.type === 'services_mini') {
    void telemetry.fetchServicesCounts()
    pollTimer = setInterval(() => {
      void telemetry.fetchServicesCounts()
    }, 30_000)
  } else if (props.type === 'top_procs') {
    void telemetry.fetchTopProcesses()
    pollTimer = setInterval(() => {
      void telemetry.fetchTopProcesses()
    }, 10_000)
  } else if (props.type === 'weather_mini' || props.type === 'weather_card') {
    void portal.fetchWeather()
    pollTimer = setInterval(() => {
      void portal.fetchWeather()
    }, 15 * 60_000)
  }
})

onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
})
</script>

<style scoped>
.widget-title,
.widget-detail {
  font-size: 0.6875rem;
}
.widget-title {
  color: var(--my-fg-muted);
  font-weight: 500;
}
.widget-meta {
  font-size: 0.625rem;
}
/* Match the memory series without losing contrast on light glass. */
.widget-violet {
  color: light-dark(var(--color-violet-700), var(--color-violet-300));
}
</style>
