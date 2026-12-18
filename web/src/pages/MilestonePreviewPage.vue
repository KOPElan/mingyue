<template>
  <div class="fluent-acrylic rounded-2xl p-8 space-y-5">
    <div class="flex items-center gap-4">
      <AppIcon :icon="meta.icon" :accent="meta.accent" size="lg" />
      <div>
        <span class="text-xs px-2.5 py-0.5 rounded-full bg-sky-400/15 text-sky-300 font-medium">
          {{ meta.milestone }}
        </span>
        <h2 class="text-2xl font-semibold text-white mt-1">{{ meta.title }}</h2>
      </div>
    </div>

    <p class="text-sm text-zinc-300 leading-relaxed max-w-2xl">
      {{ meta.description }}
    </p>

    <div class="rounded-xl bg-black/30 border border-white/8 p-4 space-y-2 text-xs text-zinc-300">
      <div class="font-medium text-white">本模块核心能力规划：</div>
      <ul class="list-disc list-inside space-y-1 text-zinc-400">
        <li v-for="pt in meta.points" :key="pt">{{ pt }}</li>
      </ul>
    </div>

    <div class="pt-2">
      <button
        type="button"
        class="px-4 py-2 rounded-xl bg-sky-500 hover:bg-sky-400 text-slate-950 text-xs font-semibold transition-colors"
        @click="router.push('/system/features')"
      >
        前往「特权与系统中心」查看模块底座状态
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppIcon from '@/components/AppIcon.vue'

const route = useRoute()
const router = useRouter()

const catalog: Record<
  string,
  {
    title: string
    milestone: string
    icon: string
    accent: string
    description: string
    points: string[]
  }
> = {
  files: {
    title: '现代流式文件管理器 & 内置 WebDAV',
    milestone: 'Milestone 2 即将解锁',
    icon: 'folder-open',
    accent: 'amber',
    description:
      '告别 Base64 内存限制，采用原生 HTTP 流式分块上传与 Range 断点流式播放，且服务运行于你的日常宿主账号下，文件属主与 SSH / Samba / Docker 100% 自然统一。',
    points: [
      'GB 级大文件流式上传与断点续传，恒定低内存占用',
      'HTTP Range 原生音视频拖动播放、图片缩略图磁盘缓存与代码高亮编辑',
      '内置零依赖 Go WebDAV (/dav)，无需装任何宿主机软件即可挂载私人网盘',
    ],
  },
  anydrop: {
    title: 'Anydrop 跨设备多媒体快传',
    milestone: 'Milestone 2 即将解锁',
    icon: 'send',
    accent: 'violet',
    description:
      '继承第一代明月最受欢迎的聊天流式快传设计，手机或电脑打开浏览器即可互传文本、富链接卡片、照片与大文件附件，数据 100% 落盘于你自己的 Linux 目录。',
    points: [
      '对话式消息流 + 图片/视频/文件独立画廊视图',
      'URL Meta 标题封面自动解析卡片与历史全文检索',
      '手机局域网扫码直连投送',
    ],
  },
  docker: {
    title: 'Docker 容器管理与一键上墙',
    milestone: 'Milestone 2 即将解锁 (受 docker 特权模块保护)',
    icon: 'box',
    accent: 'cyan',
    description:
      '通过 sudo mingyue feature enable docker 解锁 Helper 安全代理，无需将 Web 进程加入高危 docker 组，即可管理容器生命周期并一键生成门户桌面卡片。',
    points: [
      '容器状态/资源速览、启动/停止/重启与镜像拉取清理',
      '实时容器日志流与 Compose 栈状态查看',
      '自动提取容器映射端口，一键发布到个人门户桌面与 Dock 栏',
    ],
  },
  storage: {
    title: '轻 NAS 磁盘挂载与 Samba / NFS 共享中心',
    milestone: 'Milestone 3 即将解锁 (受 disk / samba / nfs 模块保护)',
    icon: 'hard-drive',
    accent: 'emerald',
    description:
      '由 CLI 自动安装 smartmontools / samba / nfs 并完成 smb.conf.d include 与 /etc/fstab 安全隔离托管块初始化，在 Web 端零门槛可视化管理。',
    points: [
      'lsblk 物理磁盘与分区树、本地/CIFS/NFS 挂载向导与 /etc/fstab 隔离托管',
      'SMART 温度寿命健康监控与 hdparm 机械盘休眠策略',
      'Samba 共享与独立账号密码可视化管理 + NFS 网段导出热重载',
    ],
  },
}

const meta = computed(() => {
  const key = String(route.params.module || 'files')
  return catalog[key] ?? catalog.files!
})
</script>
