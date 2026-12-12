export interface ThemeProfile {
  id: string
  label: string
  accent: string
  hover: string
}

export const THEME_PROFILES: ThemeProfile[] = [
  { id: 'teal', label: 'Teal', accent: '#0f766e', hover: '#0d5f59' },
  { id: 'ocean', label: 'Ocean', accent: '#2563eb', hover: '#1d4ed8' },
  { id: 'violet', label: 'Violet', accent: '#7c3aed', hover: '#6d28d9' },
  { id: 'rose', label: 'Rose', accent: '#e11d48', hover: '#be123c' },
  { id: 'amber', label: 'Amber', accent: '#b45309', hover: '#92400e' },
  { id: 'graphite', label: 'Graphite', accent: '#334155', hover: '#1e293b' },
]

export const DEFAULT_THEME = 'teal'

function rgba(hex: string, alpha: number): string {
  const value = hex.replace('#', '')
  const full = value.length === 3 ? value.split('').map((part) => part + part).join('') : value
  const number = Number.parseInt(full, 16)
  if (!Number.isFinite(number)) return hex
  const red = (number >> 16) & 255
  const green = (number >> 8) & 255
  const blue = number & 255
  return `rgba(${red}, ${green}, ${blue}, ${alpha})`
}

export function themeProfile(id: string): ThemeProfile {
  return THEME_PROFILES.find((profile) => profile.id === id) ?? THEME_PROFILES[0]
}

export function applyThemeProfile(id: string): void {
  if (typeof document === 'undefined') return
  const profile = themeProfile(id)
  const root = document.documentElement
  root.style.setProperty('--accent-base', profile.accent)
  root.style.setProperty('--accent-hover', profile.hover)
  root.style.setProperty('--accent-soft', rgba(profile.accent, 0.1))
  root.style.setProperty('--accent-contrast', '#ffffff')
  root.style.setProperty('--focus-ring', profile.accent)
  root.style.setProperty('--selection-stroke', profile.accent)
  root.style.setProperty('--selection-fill', rgba(profile.accent, 0.08))
  root.style.setProperty('--selection-handleBorder', profile.accent)
  root.style.setProperty('--marquee-stroke', profile.accent)
  root.style.setProperty('--marquee-fill', rgba(profile.accent, 0.06))
  root.style.setProperty('--tool-active', profile.accent)
  root.style.setProperty('--field-text', profile.accent)
  root.style.setProperty('--barcode-quietZone', rgba(profile.accent, 0.08))
}
