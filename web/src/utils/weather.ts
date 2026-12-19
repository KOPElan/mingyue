import {
  Cloud,
  CloudDrizzle,
  CloudFog,
  CloudLightning,
  CloudRain,
  CloudSnow,
  CloudSun,
  Moon,
  Sun,
} from 'lucide-vue-next'
import type { Component } from 'vue'
import type { MessageKey } from '@/i18n'

export interface WeatherMeta {
  icon: Component
  labelKey: MessageKey
  colorClass: string
}

/**
 * Maps Open-Meteo WMO weather interpretation codes to clean Lucide icons & i18n labels.
 */
export function resolveWeatherMeta(code: number, isDay = true): WeatherMeta {
  if (code === 0) {
    return isDay
      ? { icon: Sun, labelKey: 'weather.clear', colorClass: 'text-amber-400' }
      : { icon: Moon, labelKey: 'weather.clearNight', colorClass: 'text-indigo-300' }
  }
  if (code === 1 || code === 2) {
    return { icon: CloudSun, labelKey: 'weather.partlyCloudy', colorClass: 'text-amber-300' }
  }
  if (code === 3) {
    return { icon: Cloud, labelKey: 'weather.overcast', colorClass: 'text-zinc-300' }
  }
  if (code === 45 || code === 48) {
    return { icon: CloudFog, labelKey: 'weather.fog', colorClass: 'text-zinc-400' }
  }
  if (code >= 51 && code <= 57) {
    return { icon: CloudDrizzle, labelKey: 'weather.drizzle', colorClass: 'text-sky-300' }
  }
  if ((code >= 61 && code <= 67) || (code >= 80 && code <= 82)) {
    return { icon: CloudRain, labelKey: 'weather.rain', colorClass: 'text-sky-400' }
  }
  if ((code >= 71 && code <= 77) || code === 85 || code === 86) {
    return { icon: CloudSnow, labelKey: 'weather.snow', colorClass: 'text-cyan-200' }
  }
  if (code >= 95) {
    return { icon: CloudLightning, labelKey: 'weather.thunder', colorClass: 'text-yellow-300' }
  }
  return { icon: Cloud, labelKey: 'weather.overcast', colorClass: 'text-zinc-300' }
}
