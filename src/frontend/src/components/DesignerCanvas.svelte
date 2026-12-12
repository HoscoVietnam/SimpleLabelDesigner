<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import Konva from 'konva'
  import { tokens } from '../design/tokens'
  import type { LabelElement, Template } from '../lib/types'

  interface Props {
    template: Template
    selectedId: string | null
    selectedIds?: string[]
    previewUrl: string
    previewNonce?: number
    revision: number
    showRulers?: boolean
    showGrid?: boolean
    showSnap?: boolean
    fitNonce?: number
    zoom?: number
    tool?: 'select' | 'hand' 
    onselect: (id: string | null, additive?: boolean) => void
    onselectrect?: (ids: string[], additive: boolean) => void
    onedittext?: (id: string) => void
    onedittable?: (id: string) => void
    onchange: () => void
  }

  let {
    template,
    selectedId,
    selectedIds = [],
    previewUrl,
    previewNonce = 0,
    revision,
    showRulers = true,
    showGrid = true,
    showSnap = true,
    fitNonce = 0,
    zoom = 1,
    tool = 'select',
    onselect,
    onselectrect,
    onedittext,
    onedittable,
    onchange,
  }: Props = $props()

  const BASE_PX_PER_MM = 4

  function cssVar(name: string, fallback: string): string {
    if (typeof window === 'undefined') return fallback
    return getComputedStyle(document.documentElement).getPropertyValue(name).trim() || fallback
  }

  function accentColor(): string {
    return cssVar('--accent-base', tokens.accent.base)
  }
  let host: HTMLDivElement
  let stage: Konva.Stage | undefined
  let paperGroup: Konva.Group | undefined
  let paper: Konva.Rect | undefined
  let gridGroup: Konva.Group | undefined
  let previewNode: Konva.Image | undefined
  let rulerLayer: Konva.Layer | undefined
  let overlayLayer: Konva.Layer | undefined
  let overlayGroup: Konva.Group | undefined
  let guideGroup: Konva.Group | undefined
  let resizeObserver: ResizeObserver | undefined
  let lastPreviewUrl = ''
  let loadingPreview = false
  let marquee: Konva.Rect | undefined
  let marqueeStart: { x: number; y: number } | null = null
  let marqueeAdditive = false
  let lastStructureRevision = -1
  let lastFitNonce = -1
  let lastTool = ''
  let pan = { x: 0, y: 0 }
  let panning = false
  let panStart = { x: 0, y: 0 }
  let panOrigin = { x: 0, y: 0 }

  function labelWidth() {
    return template.size.widthMm * BASE_PX_PER_MM
  }

  function labelHeight() {
    return template.size.heightMm * BASE_PX_PER_MM
  }

  function fitScale() {
    if (!stage) return 1
    const w = stage.width()
    const h = stage.height()
    const margin = 56
    const base = Math.max(0.2, Math.min((w - margin * 2) / labelWidth(), (h - margin * 2) / labelHeight(), 1.6))
    return base * Math.max(0.5, Math.min(zoom, 3))
  }

  function layout() {
    if (!stage || !paperGroup) return
    const w = host.clientWidth
    const h = host.clientHeight
    if (w < 2 || h < 2) return
    stage.width(w)
    stage.height(h)

    const scale = fitScale()
    const position = {
      x: Math.round((w - labelWidth() * scale) / 2 + pan.x),
      y: Math.round((h - labelHeight() * scale) / 2 + pan.y),
    }
    paperGroup.scale({ x: scale, y: scale })
    paperGroup.position(position)
    overlayGroup?.scale({ x: scale, y: scale })
    overlayGroup?.position(position)
    buildRulers()
    stage.batchDraw()
  }

  function buildGrid() {
    if (!paperGroup) return
    gridGroup?.destroy()
    gridGroup = undefined
    if (!showGrid) {
      paperGroup.getLayer()?.batchDraw()
      return
    }
    gridGroup = new Konva.Group({ listening: false })
    const w = labelWidth()
    const h = labelHeight()
    for (let x = 0; x <= template.size.widthMm; x += 5) {
      const major = x % 10 === 0
      gridGroup.add(
        new Konva.Line({
          points: [x * BASE_PX_PER_MM, 0, x * BASE_PX_PER_MM, h],
          stroke: major ? tokens.canvas.gridMajor : tokens.canvas.grid,
          strokeWidth: major ? 1 : 0.6,
          strokeScaleEnabled: false,
          listening: false,
        }),
      )
    }
    for (let y = 0; y <= template.size.heightMm; y += 5) {
      const major = y % 10 === 0
      gridGroup.add(
        new Konva.Line({
          points: [0, y * BASE_PX_PER_MM, w, y * BASE_PX_PER_MM],
          stroke: major ? tokens.canvas.gridMajor : tokens.canvas.grid,
          strokeWidth: major ? 1 : 0.6,
          strokeScaleEnabled: false,
          listening: false,
        }),
      )
    }
    paperGroup.add(gridGroup)
    gridGroup.moveToBottom()
    // Keep the paper below the grid, and the preview above both so the
    // transparent preview lets grid lines show through empty areas.
    paper?.moveToBottom()
  }

  function buildRulers() {
    if (!rulerLayer || !stage) return
    rulerLayer.destroyChildren()
    if (!showRulers) {
      rulerLayer.batchDraw()
      return
    }

    const scale = fitScale()
    const ox = Math.round((stage.width() - labelWidth() * scale) / 2 + pan.x)
    const oy = Math.round((stage.height() - labelHeight() * scale) / 2 + pan.y)
    const size = 20
    const width = stage.width()
    const height = stage.height()
    const pxPerMM = BASE_PX_PER_MM * scale
    const step = [10, 20, 50, 100].find((candidate) => candidate * pxPerMM >= 36) ?? 100
    const tickColor = tokens.ruler.tick
    const textColor = tokens.ruler.text
    const font = 'Segoe UI, Inter, sans-serif'

    const bgTop = new Konva.Rect({
      x: 0,
      y: 0,
      width,
      height: size,
      fill: tokens.ruler.bg,
      stroke: tokens.border.default,
      strokeWidth: 1,
      listening: false,
    })
    const bgLeft = new Konva.Rect({
      x: 0,
      y: 0,
      width: size,
      height,
      fill: tokens.ruler.bg,
      stroke: tokens.border.default,
      strokeWidth: 1,
      listening: false,
    })
    const corner = new Konva.Rect({
      x: 0,
      y: 0,
      width: size,
      height: size,
      fill: tokens.ruler.bg,
      stroke: tokens.border.default,
      strokeWidth: 1,
      listening: false,
    })
    rulerLayer.add(bgTop, bgLeft, corner)

    // Highlight the document extent on both rulers.
    rulerLayer.add(
      new Konva.Line({
        points: [ox, size - 2, ox + labelWidth() * scale, size - 2],
        stroke: accentColor(),
        strokeWidth: 2,
        opacity: 0.8,
        listening: false,
      }),
      new Konva.Line({
        points: [size - 2, oy, size - 2, oy + labelHeight() * scale],
        stroke: accentColor(),
        strokeWidth: 2,
        opacity: 0.8,
        listening: false,
      }),
    )

    const minX = Math.floor((0 - ox) / pxPerMM)
    const maxX = Math.ceil((width - ox) / pxPerMM)
    for (let mm = minX; mm <= maxX; mm++) {
      const x = ox + mm * pxPerMM
      if (x < size || x > width - 1) continue
      const major = mm % step === 0
      const mid = mm % 5 === 0
      const tick = major ? 9 : mid ? 5 : 3
      rulerLayer.add(
        new Konva.Line({
          points: [x, size, x, size - tick],
          stroke: tickColor,
          strokeWidth: 1,
          listening: false,
        }),
      )
      if (major && x < width - 16) {
        rulerLayer.add(
          new Konva.Text({
            x: x + 2,
            y: 2,
            text: String(mm),
            fontSize: 9,
            fontFamily: font,
            fill: textColor,
            listening: false,
          }),
        )
      }
    }

    const minY = Math.floor((0 - oy) / pxPerMM)
    const maxY = Math.ceil((height - oy) / pxPerMM)
    for (let mm = minY; mm <= maxY; mm++) {
      const y = oy + mm * pxPerMM
      if (y < size || y > height - 1) continue
      const major = mm % step === 0
      const mid = mm % 5 === 0
      const tick = major ? 9 : mid ? 5 : 3
      rulerLayer.add(
        new Konva.Line({
          points: [size, y, size - tick, y],
          stroke: tickColor,
          strokeWidth: 1,
          listening: false,
        }),
      )
      if (major && y < height - 16) {
        rulerLayer.add(
          new Konva.Text({
            x: 3,
            y: y + 2,
            text: String(mm),
            fontSize: 9,
            fontFamily: font,
            fill: textColor,
            rotation: -90,
            listening: false,
          }),
        )
      }
    }

    rulerLayer.add(
      new Konva.Text({
        x: 3,
        y: 3,
        text: 'mm',
        fontSize: 9,
        fontFamily: font,
        fill: textColor,
        listening: false,
      }),
    )
    rulerLayer.batchDraw()
  }

  function updatePaper() {
    if (!paper) return
    paper.width(labelWidth())
    paper.height(labelHeight())
    if (previewNode) {
      previewNode.width(labelWidth())
      previewNode.height(labelHeight())
    }
  }

  function loadPreview(overrideUrl?: string) {
    const url = overrideUrl || previewUrl
    if (!previewNode || !url || url === lastPreviewUrl) return
    lastPreviewUrl = url
    loadingPreview = true
    const img = new Image()
    img.onload = () => {
      if (!previewNode || url !== lastPreviewUrl || !paperGroup) return
      const parent = previewNode.getParent()
      previewNode.destroy()
      previewNode = new Konva.Image({
        image: img,
        width: labelWidth(),
        height: labelHeight(),
        listening: false,
      })
      parent?.add(previewNode)
      previewNode.moveToTop()
      updatePaper()
      paperGroup.getLayer()?.draw()
      stage?.draw()
      loadingPreview = false
    }
    img.onerror = () => {
      if (url === lastPreviewUrl) loadingPreview = false
    }
    img.src = url
  }

  function elementById(id: string): LabelElement | undefined {
    return template.elements.find((e) => e.id === id)
  }

  function updateFromNode(node: Konva.Rect) {
    const el = elementById(node.id())
    if (!el) return
    const minSize = el.type === 'line' ? 0 : 0.5
    let w = Math.min(template.size.widthMm, Math.max(minSize, round(node.width() / BASE_PX_PER_MM)))
    let h = Math.min(template.size.heightMm, Math.max(minSize, round(node.height() / BASE_PX_PER_MM)))
    if (el.type === 'line') {
      // The invisible hit rect is at least 1px tall; keep a horizontal or
      // vertical line exactly axis-aligned when it is only moved.
      if (w < 0.5) w = 0
      if (h < 0.5) h = 0
    }
    const cx = node.x() / BASE_PX_PER_MM
    const cy = node.y() / BASE_PX_PER_MM
    el.w = w
    el.h = h
    el.x = Math.max(0, Math.min(template.size.widthMm - w, round(cx - w / 2)))
    el.y = Math.max(0, Math.min(template.size.heightMm - h, round(cy - h / 2)))
    el.rotation = round(node.rotation())
    onchange()
  }

  const SNAP_OBJECT_MM = 1.0
  const SNAP_GRID_MM = 0.6
  const SNAP_GRID_STEP = 0.5

  function snapTargets(excluded: Set<string>): { xs: number[]; ys: number[] } {
    const xs = [0, template.size.widthMm / 2, template.size.widthMm]
    const ys = [0, template.size.heightMm / 2, template.size.heightMm]
    for (const other of template.elements) {
      if (excluded.has(other.id) || other.hidden || groupFlag(other, 'hidden')) continue
      xs.push(other.x, other.x + other.w / 2, other.x + other.w)
      ys.push(other.y, other.y + other.h / 2, other.y + other.h)
    }
    return { xs, ys }
  }

  function nearestSnap(
    edges: number[],
    targets: number[],
  ): { delta: number; line?: number } | null {
    let best: { delta: number; line: number; distance: number } | null = null
    for (const edge of edges) {
      for (const target of targets) {
        const delta = target - edge
        const distance = Math.abs(delta)
        if (distance > SNAP_OBJECT_MM) continue
        if (!best || distance < best.distance) {
          best = { delta, line: target, distance }
        }
      }
    }
    // Object/label edges win over the grid so alignment guides are stable.
    if (best) return best
    let grid: { delta: number; distance: number } | null = null
    for (const edge of edges) {
      const target = Math.round(edge / SNAP_GRID_STEP) * SNAP_GRID_STEP
      const delta = target - edge
      const distance = Math.abs(delta)
      if (distance <= SNAP_GRID_MM && (!grid || distance < grid.distance)) {
        grid = { delta, distance }
      }
    }
    return grid
  }

  function snapBox(x: number, y: number, w: number, h: number, excluded: Set<string>) {
    const { xs, ys } = snapTargets(excluded)
    const sx = nearestSnap([x, x + w / 2, x + w], xs)
    const sy = nearestSnap([y, y + h / 2, y + h], ys)
    return {
      dx: sx?.delta ?? 0,
      dy: sy?.delta ?? 0,
      v: sx?.line,
      h: sy?.line,
    }
  }

  function drawGuides(v?: number, h?: number) {
    if (!guideGroup) return
    guideGroup.destroyChildren()
    if (v != null) {
      guideGroup.add(
        new Konva.Line({
          points: [v * BASE_PX_PER_MM, -12, v * BASE_PX_PER_MM, labelHeight() + 12],
          stroke: tokens.guide.active,
          strokeWidth: 1,
          dash: [4, 3],
          strokeScaleEnabled: false,
          listening: false,
        }),
      )
    }
    if (h != null) {
      guideGroup.add(
        new Konva.Line({
          points: [-12, h * BASE_PX_PER_MM, labelWidth() + 12, h * BASE_PX_PER_MM],
          stroke: tokens.guide.active,
          strokeWidth: 1,
          dash: [4, 3],
          strokeScaleEnabled: false,
          listening: false,
        }),
      )
    }
    guideGroup.moveToTop()
    overlayLayer?.batchDraw()
  }

  function clearGuides() {
    if (!guideGroup) return
    guideGroup.destroyChildren()
    overlayLayer?.batchDraw()
  }

  interface DragGroupState {
    ids: string[]
    start: Map<string, { x: number; y: number }>
    minX: number
    maxX: number
    minY: number
    maxY: number
  }
  let dragGroup: DragGroupState | null = null

  function groupMembers(el: LabelElement): LabelElement[] {
    if (!el.groupId) return []
    return template.elements.filter((e) => e.groupId === el.groupId)
  }

  function groupFlag(el: LabelElement, key: 'locked' | 'hidden'): boolean {
    if (!el.groupId) return false
    return Boolean(template.groups?.find((g) => g.id === el.groupId)?.[key])
  }

  function beginDrag(el: LabelElement) {
    const members = groupMembers(el)
    if (members.length === 0) {
      dragGroup = null
      return
    }
    dragGroup = {
      ids: members.map((m) => m.id),
      start: new Map(members.map((m) => [m.id, { x: m.x, y: m.y }])),
      minX: Math.min(...members.map((m) => m.x)),
      maxX: Math.max(...members.map((m) => m.x + m.w)),
      minY: Math.min(...members.map((m) => m.y)),
      maxY: Math.max(...members.map((m) => m.y + m.h)),
    }
  }

  function moveDrag(el: LabelElement, node: Konva.Rect) {
    if (dragGroup) {
      const start = dragGroup.start.get(el.id)
      if (!start) return
      let dx = node.x() / BASE_PX_PER_MM - el.w / 2 - start.x
      let dy = node.y() / BASE_PX_PER_MM - el.h / 2 - start.y
      dx = Math.max(-dragGroup.minX, Math.min(template.size.widthMm - dragGroup.maxX, dx))
      dy = Math.max(-dragGroup.minY, Math.min(template.size.heightMm - dragGroup.maxY, dy))
      if (showSnap) {
        const ids = new Set(dragGroup.ids)
        const snap = snapBox(
          dragGroup.minX + dx,
          dragGroup.minY + dy,
          dragGroup.maxX - dragGroup.minX,
          dragGroup.maxY - dragGroup.minY,
          ids,
        )
        dx = Math.max(-dragGroup.minX, Math.min(template.size.widthMm - dragGroup.maxX, dx + snap.dx))
        dy = Math.max(-dragGroup.minY, Math.min(template.size.heightMm - dragGroup.maxY, dy + snap.dy))
        drawGuides(snap.v, snap.h)
      } else {
        clearGuides()
      }
      for (const id of dragGroup.ids) {
        const member = elementById(id)
        const origin = dragGroup.start.get(id)
        if (!member || !origin) continue
        member.x = round(origin.x + dx)
        member.y = round(origin.y + dy)
        if (id === el.id) continue
        const other = overlayGroup?.findOne(`#${id}`) as Konva.Rect | undefined
        other?.position({
          x: (member.x + member.w / 2) * BASE_PX_PER_MM,
          y: (member.y + member.h / 2) * BASE_PX_PER_MM,
        })
      }
      node.position({
        x: (start.x + dx + el.w / 2) * BASE_PX_PER_MM,
        y: (start.y + dy + el.h / 2) * BASE_PX_PER_MM,
      })
      overlayLayer?.batchDraw()
      return
    }
    if (!showSnap) {
      clearGuides()
      return
    }
    const x = node.x() / BASE_PX_PER_MM - el.w / 2
    const y = node.y() / BASE_PX_PER_MM - el.h / 2
    const snap = snapBox(x, y, el.w, el.h, new Set([el.id]))
    if (snap.dx !== 0 || snap.dy !== 0) {
      node.position({
        x: (x + snap.dx + el.w / 2) * BASE_PX_PER_MM,
        y: (y + snap.dy + el.h / 2) * BASE_PX_PER_MM,
      })
    }
    drawGuides(snap.v, snap.h)
  }

  function endDrag(node: Konva.Rect) {
    clearGuides()
    if (dragGroup) {
      dragGroup = null
      onchange()
      return
    }
    updateFromNode(node)
  }

  function redrawOverlay() {
    // Draw immediately and once more after the current pointer event. Some
    // WebKitGTK/XWayland builds defer a canvas repaint triggered from a
    // canvas mousedown until the next event, so a selected object can show
    // the right context label but no outline/handles.
    overlayLayer?.draw()
    stage?.draw()
    setTimeout(() => {
      overlayLayer?.draw()
      stage?.draw()
    }, 0)
  }

  function pointerClient(evt: MouseEvent | TouchEvent): { x: number; y: number } | null {
    if ('touches' in evt) {
      const touch = evt.touches[0]
      return touch ? { x: touch.clientX, y: touch.clientY } : null
    }
    return { x: evt.clientX, y: evt.clientY }
  }

  function beginPan(evt: Konva.KonvaEventObject<MouseEvent | TouchEvent>) {
    const point = pointerClient(evt.evt)
    if (!point) return
    panning = true
    panStart = point
    panOrigin = { ...pan }
    if (stage) stage.container().style.cursor = 'grabbing'
    evt.evt.preventDefault()
  }

  function endPan() {
    if (!panning) return
    panning = false
    if (stage) stage.container().style.cursor = tool === 'hand' ? 'grab' : ''
  }

  function rebuildOverlay() {
    if (!overlayLayer || !overlayGroup) return
    overlayGroup.find('.element').forEach((node) => node.destroy())

    const sorted = [...template.elements].sort((a, b) => a.z - b.z)
    for (const el of sorted) {
      if (el.hidden || groupFlag(el, 'hidden')) continue
      const selected = el.id === selectedId || selectedIds.includes(el.id)
      const nodeW = Math.max(1, el.w * BASE_PX_PER_MM)
      const nodeH = Math.max(1, el.h * BASE_PX_PER_MM)
      const node = new Konva.Rect({
        id: el.id,
        name: 'element',
        x: (el.x + el.w / 2) * BASE_PX_PER_MM,
        y: (el.y + el.h / 2) * BASE_PX_PER_MM,
        width: nodeW,
        height: nodeH,
        offsetX: nodeW / 2,
        offsetY: nodeH / 2,
        rotation: el.rotation ?? 0,
        fill: 'rgba(0,0,0,0.001)',
        stroke: selected ? accentColor() : undefined,
        strokeWidth: selected ? 1.5 : 0,
        strokeScaleEnabled: false,
        draggable: tool !== 'hand' && !el.locked && !groupFlag(el, 'locked'),
        listening: true,
      })

      // Make small objects easier to grab: expand the hit area by a few
      // screen pixels without changing the visible selection outline.
      node.hitFunc((context) => {
        const pad = 4 / Math.max(0.05, handleScale())
        context.beginPath()
        context.rect(-pad, -pad, node.width() + pad * 2, node.height() + pad * 2)
        context.closePath()
        context.fillStrokeShape(node)
      })

      node.on('mousedown touchstart', (evt) => {
        const mouse = evt.evt as MouseEvent
        if (mouse.button === 1 || tool === 'hand') {
          evt.cancelBubble = true
          node.stopDrag()
          beginPan(evt)
          return
        }
        if (evt.evt.altKey) {
          beginMarquee(evt.evt.ctrlKey || evt.evt.metaKey)
          return
        }
        onselect(el.id, evt.evt.ctrlKey || evt.evt.metaKey)
      })
      node.on('dragstart', (evt) => {
        if (marquee) {
          node.stopDrag()
          evt.cancelBubble = true
          return
        }
        onselect(el.id)
        beginDrag(el)
        clearGuides()
      })
      node.on('dragmove', () => {
        moveDrag(el, node)
        if (!dragGroup && selectedId === el.id && handlesGroup) {
          handlesGroup.position({ x: node.x(), y: node.y() })
        }
      })
      node.on('dragend', () => endDrag(node))
      node.on('dblclick dbltap', () => {
        if (tool === 'hand') return
        if (el.type === 'text' || el.type === 'richtext') onedittext?.(el.id)
        else if (el.type === 'table') onedittable?.(el.id)
      })
      overlayGroup.add(node)
    }

    rebuildHandles()
    redrawOverlay()
  }

  function refreshSelection() {
    if (!overlayGroup) return
    overlayGroup.find('.element').forEach((node) => {
      const el = elementById(node.id())
      if (!el) return
      const selected = el.id === selectedId || selectedIds.includes(el.id)
      const rect = node as Konva.Rect
      rect.stroke(selected ? accentColor() : 'rgba(0,0,0,0)')
      rect.strokeWidth(selected ? 1.5 : 0)
    })
    rebuildHandles()
    redrawOverlay()
  }

  const HANDLE_SIZE = 10
  let handlesGroup: Konva.Group | undefined
  let resizeState: {
    id: string
    name: string
    x: number
    y: number
    w: number
    h: number
    cx: number
    cy: number
    rotation: number
  } | null = null
  let rotateState: { id: string; cx: number; cy: number } | null = null

  function handleScale() {
    return Math.max(0.05, fitScale())
  }

  function rebuildHandles() {
    overlayGroup?.find('.handles').forEach((node) => node.destroy())
    handlesGroup = undefined
    if (stage) stage.container().style.cursor = tool === 'hand' ? 'grab' : ''
    if (tool === 'hand' || !overlayGroup || !selectedId || selectedIds.length > 1) return
    const el = elementById(selectedId)
    if (!el || el.locked || groupFlag(el, 'locked')) return
    const scale = handleScale()
    const size = HANDLE_SIZE / scale
    const w = el.w * BASE_PX_PER_MM
    const h = el.h * BASE_PX_PER_MM
    const group = new Konva.Group({
      name: 'handles',
      x: (el.x + el.w / 2) * BASE_PX_PER_MM,
      y: (el.y + el.h / 2) * BASE_PX_PER_MM,
      rotation: el.rotation ?? 0,
      listening: true,
    })
    const specs: Array<[string, number, number]> = [
      ['nw', -w / 2, -h / 2],
      ['n', 0, -h / 2],
      ['ne', w / 2, -h / 2],
      ['e', w / 2, 0],
      ['se', w / 2, h / 2],
      ['s', 0, h / 2],
      ['sw', -w / 2, h / 2],
      ['w', -w / 2, 0],
    ]
    for (const [name, hx, hy] of specs) {
      const handle = new Konva.Rect({
        name: 'resize-handle',
        x: hx - size / 2,
        y: hy - size / 2,
        width: size,
        height: size,
        fill: tokens.selection.handle,
        stroke: accentColor(),
        strokeWidth: 1 / scale,
        cornerRadius: 1.5 / scale,
        hitStrokeWidth: 18 / scale,
        draggable: true,
      })
      handle.setAttr('handleName', name)
      const cursors: Record<string, string> = {
        nw: 'nwse-resize',
        n: 'ns-resize',
        ne: 'nesw-resize',
        e: 'ew-resize',
        se: 'nwse-resize',
        s: 'ns-resize',
        sw: 'nesw-resize',
        w: 'ew-resize',
      }
      handle.on('mouseenter', () => {
        if (stage) stage.container().style.cursor = cursors[name] ?? 'default'
      })
      handle.on('mouseleave', () => {
        if (stage) stage.container().style.cursor = ''
      })
      handle.on('mousedown touchstart', (evt) => {
        const mouse = evt.evt as MouseEvent
        if (mouse.button === 1) {
          evt.cancelBubble = true
          handle.stopDrag()
          beginPan(evt)
          return
        }
        evt.cancelBubble = true
        resizeState = {
          id: el.id,
          name,
          x: el.x,
          y: el.y,
          w: el.w,
          h: el.h,
          cx: el.x + el.w / 2,
          cy: el.y + el.h / 2,
          rotation: el.rotation ?? 0,
        }
      })
      handle.on('dragmove', () => resizeMove(name, handle))
      handle.on('dragend', () => resizeEnd())
      group.add(handle)
    }

    const rotate = new Konva.Circle({
      name: 'rotate-handle',
      x: 0,
      y: -h / 2 - 20 / scale,
      radius: 5 / scale,
      fill: tokens.selection.handle,
      stroke: accentColor(),
      strokeWidth: 1 / scale,
      hitStrokeWidth: 16 / scale,
      draggable: true,
    })
    rotate.on('mouseenter', () => {
      if (stage) stage.container().style.cursor = 'grab'
    })
    rotate.on('mouseleave', () => {
      if (stage) stage.container().style.cursor = ''
    })
    rotate.on('mousedown touchstart', (evt) => {
      const mouse = evt.evt as MouseEvent
      if (mouse.button === 1) {
        evt.cancelBubble = true
        rotate.stopDrag()
        beginPan(evt)
        return
      }
      evt.cancelBubble = true
      rotateState = { id: el.id, cx: el.x + el.w / 2, cy: el.y + el.h / 2 }
    })
    rotate.on('dragmove', () => rotateMove())
    rotate.on('dragend', () => rotateEnd())
    group.add(rotate)

    overlayGroup.add(group)
    group.moveToTop()
    handlesGroup = group
  }

  function resizeMove(name: string, _handle: Konva.Rect) {
    const state = resizeState
    if (!state || !overlayGroup) return
    const el = elementById(state.id)
    if (!el) return
    const pointer = overlayGroup.getRelativePointerPosition()
    if (!pointer) return
    const px = pointer.x / BASE_PX_PER_MM - state.cx
    const py = pointer.y / BASE_PX_PER_MM - state.cy
    const angle = (-state.rotation * Math.PI) / 180
    const localX = px * Math.cos(angle) - py * Math.sin(angle)
    const localY = px * Math.sin(angle) + py * Math.cos(angle)
    let left = -state.w / 2
    let right = state.w / 2
    let top = -state.h / 2
    let bottom = state.h / 2
    if (name.includes('w')) left = Math.min(localX, right - 0.5)
    if (name.includes('e')) right = Math.max(localX, left + 0.5)
    if (name.includes('n')) top = Math.min(localY, bottom - 0.5)
    if (name.includes('s')) bottom = Math.max(localY, top + 0.5)

    const W = template.size.widthMm
    const H = template.size.heightMm
    if (name.includes('w')) left = Math.max(left, -state.cx)
    if (name.includes('e')) right = Math.min(right, W - state.cx)
    if (name.includes('n')) top = Math.max(top, -state.cy)
    if (name.includes('s')) bottom = Math.min(bottom, H - state.cy)

    const newW = Math.max(0.5, right - left)
    const newH = Math.max(0.5, bottom - top)
    const newCx = state.cx + (left + right) / 2
    const newCy = state.cy + (top + bottom) / 2
    el.x = round(newCx - newW / 2)
    el.y = round(newCy - newH / 2)
    el.w = round(newW)
    el.h = round(newH)

    const node = overlayGroup.findOne(`#${el.id}`) as Konva.Rect | undefined
    node?.setAttrs({
      x: (el.x + el.w / 2) * BASE_PX_PER_MM,
      y: (el.y + el.h / 2) * BASE_PX_PER_MM,
      width: el.w * BASE_PX_PER_MM,
      height: el.h * BASE_PX_PER_MM,
      offsetX: (el.w * BASE_PX_PER_MM) / 2,
      offsetY: (el.h * BASE_PX_PER_MM) / 2,
    })
    overlayLayer?.batchDraw()
  }

  function resizeEnd() {
    resizeState = null
    onchange()
    rebuildHandles()
  }

  function rotateMove() {
    if (!rotateState || !overlayGroup) return
    const el = elementById(rotateState.id)
    if (!el) return
    const pointer = overlayGroup.getRelativePointerPosition()
    if (!pointer) return
    const cx = (el.x + el.w / 2) * BASE_PX_PER_MM
    const cy = (el.y + el.h / 2) * BASE_PX_PER_MM
    const angle = (Math.atan2(pointer.y - cy, pointer.x - cx) * 180) / Math.PI + 90
    el.rotation = Math.round(angle * 10) / 10
    const node = overlayGroup.findOne(`#${el.id}`) as Konva.Rect | undefined
    node?.rotation(el.rotation)
    overlayLayer?.batchDraw()
  }

  function rotateEnd() {
    rotateState = null
    onchange()
    rebuildHandles()
  }

  function syncAll() {
    if (!stage) return
    layout()
    updatePaper()
    buildGrid()
    loadPreview()
    rebuildOverlay()
    lastStructureRevision = revision
  }

  function pointerInPaper(): { x: number; y: number } | null {
    if (!stage || !overlayGroup) return null
    const pointer = stage.getPointerPosition()
    if (!pointer) return null
    return overlayGroup.getAbsoluteTransform().copy().invert().point(pointer)
  }

  function elementAtPaperPoint(pos: { x: number; y: number }, padPx: number): LabelElement | null {
    let best: LabelElement | null = null
    for (const el of template.elements) {
      if (el.hidden || groupFlag(el, 'hidden')) continue
      const x = el.x * BASE_PX_PER_MM
      const y = el.y * BASE_PX_PER_MM
      const w = Math.max(1, el.w * BASE_PX_PER_MM)
      const h = Math.max(1, el.h * BASE_PX_PER_MM)
      if (
        pos.x >= x - padPx &&
        pos.x <= x + w + padPx &&
        pos.y >= y - padPx &&
        pos.y <= y + h + padPx &&
        (!best || el.z >= best.z)
      ) {
        best = el
      }
    }
    return best
  }

  function beginMarquee(additive: boolean) {
    const pos = pointerInPaper()
    if (!pos) return
    marqueeAdditive = additive
    marqueeStart = pos
    marquee?.destroy()
    marquee = new Konva.Rect({
      x: pos.x,
      y: pos.y,
      width: 0,
      height: 0,
      fill: cssVar('--marquee-fill', tokens.marquee.fill),
      stroke: accentColor(),
      strokeWidth: 1,
      strokeScaleEnabled: false,
      dash: [4, 3],
      listening: false,
    })
    overlayGroup?.add(marquee)
    marquee.moveToTop()
    overlayGroup?.find('.element').forEach((node) => node.draggable(false))
    if (!additive) onselectrect?.([], false)
    overlayLayer?.batchDraw()
  }

  function restoreDraggable() {
    overlayGroup?.find('.element').forEach((node) => {
      const el = elementById(node.id())
      if (!el) return
      node.draggable(!el.locked && !groupFlag(el, 'locked'))
    })
  }

  function finishMarquee() {
    if (!marquee || !marqueeStart) return
    const box = {
      x: marquee.x(),
      y: marquee.y(),
      w: marquee.width(),
      h: marquee.height(),
    }
    marquee.destroy()
    marquee = undefined
    marqueeStart = null
    restoreDraggable()
    if (box.w < 3 && box.h < 3) {
      if (!marqueeAdditive) onselectrect?.([], false)
      overlayLayer?.batchDraw()
      return
    }
    const minX = box.x / BASE_PX_PER_MM
    const minY = box.y / BASE_PX_PER_MM
    const maxX = (box.x + box.w) / BASE_PX_PER_MM
    const maxY = (box.y + box.h) / BASE_PX_PER_MM
    const hiddenGroups = new Set(
      (template.groups ?? []).filter((g) => g.hidden).map((g) => g.id),
    )
    const ids = template.elements
      .filter((el) => !el.hidden && !(el.groupId && hiddenGroups.has(el.groupId)))
      .filter(
        (el) => el.x < maxX && el.x + el.w > minX && el.y < maxY && el.y + el.h > minY,
      )
      .map((el) => el.id)
    onselectrect?.(ids, marqueeAdditive)
    overlayLayer?.batchDraw()
  }

  onMount(() => {
    stage = new Konva.Stage({
      container: host,
      width: host.clientWidth || 800,
      height: host.clientHeight || 600,
    })

    const paperLayer = new Konva.Layer()
    paperGroup = new Konva.Group()
    paper = new Konva.Rect({
      width: labelWidth(),
      height: labelHeight(),
      fill: tokens.canvas.paper,
      stroke: tokens.border.strong,
      strokeWidth: 1,
      strokeScaleEnabled: false,
      shadowColor: 'rgba(16,24,40,0.30)',
      shadowBlur: 18,
      shadowOffsetY: 6,
      shadowOpacity: 0.28,
      listening: true,
    })
    const placeholder = document.createElement('canvas')
    placeholder.width = 1
    placeholder.height = 1
    previewNode = new Konva.Image({
      image: placeholder,
      width: labelWidth(),
      height: labelHeight(),
      listening: false,
    })
    paperGroup.add(paper)
    paperGroup.add(previewNode)
    paperLayer.add(paperGroup)
    stage.add(paperLayer)

    rulerLayer = new Konva.Layer({ listening: false })
    stage.add(rulerLayer)

    overlayLayer = new Konva.Layer()
    overlayGroup = new Konva.Group()
    guideGroup = new Konva.Group({ listening: false })
    overlayGroup.add(guideGroup)
    overlayLayer.add(overlayGroup)
    stage.add(overlayLayer)

    stage.on('mousedown touchstart', (evt) => {
      const mouse = evt.evt as MouseEvent
      if (mouse.button === 1 || tool === 'hand') {
        beginPan(evt)
        return
      }
      const target = evt.target
      if (target !== stage && target !== paper) return
      // On some Linux/WebKitGTK setups a click can land a few pixels off the
      // element's hit rect. Give the click a small tolerance before treating
      // it as an empty-canvas marquee.
      const pos = pointerInPaper()
      const hit = pos ? elementAtPaperPoint(pos, 6) : null
      if (hit) {
        onselect(hit.id, evt.evt.ctrlKey || evt.evt.metaKey)
        return
      }
      beginMarquee(evt.evt.ctrlKey || evt.evt.metaKey)
    })

    stage.on('mousemove touchmove', (evt) => {
      if (panning) {
        const point = pointerClient(evt.evt)
        if (!point) return
        pan = {
          x: panOrigin.x + point.x - panStart.x,
          y: panOrigin.y + point.y - panStart.y,
        }
        layout()
        return
      }
      if (!marquee || !marqueeStart) return
      const pos = pointerInPaper()
      if (!pos) return
      marquee.setAttrs({
        x: Math.min(pos.x, marqueeStart.x),
        y: Math.min(pos.y, marqueeStart.y),
        width: Math.abs(pos.x - marqueeStart.x),
        height: Math.abs(pos.y - marqueeStart.y),
      })
      overlayLayer?.batchDraw()
    })

    stage.on('mouseup touchend', () => {
      if (panning) {
        endPan()
        return
      }
      finishMarquee()
    })

    resizeObserver = new ResizeObserver(() => layout())
    resizeObserver.observe(host)
    const onPreviewReady = (event: Event) => {
      const url = (event as CustomEvent<string>).detail
      if (url) loadPreview(url)
    }
    window.addEventListener('sld:preview', onPreviewReady)
    const endPanWindow = () => {
      if (panning) endPan()
    }
    window.addEventListener('mouseup', endPanWindow)
    window.addEventListener('touchend', endPanWindow)
    window.addEventListener('blur', endPanWindow)
    syncAll()

    return () => {
      window.removeEventListener('sld:preview', onPreviewReady)
      window.removeEventListener('mouseup', endPanWindow)
      window.removeEventListener('touchend', endPanWindow)
      window.removeEventListener('blur', endPanWindow)
      resizeObserver?.disconnect()
      stage?.destroy()
    }
  })

  $effect(() => {
    // Track props used by the scene.
    revision
    selectedId
    selectedIds
    previewUrl
    previewNonce
    showRulers
    showGrid
    fitNonce
    zoom
    tool
    template.size.widthMm
    template.size.heightMm
    if (fitNonce !== lastFitNonce) {
      lastFitNonce = fitNonce
      pan = { x: 0, y: 0 }
    }
    if (!stage) return
    untrack(() => {
      layout()
      updatePaper()
      buildGrid()
      loadPreview()
      const structureChanged = revision !== lastStructureRevision
      const toolChanged = tool !== lastTool
      if (structureChanged) {
        lastStructureRevision = revision
        rebuildOverlay()
      } else if (toolChanged) {
        rebuildOverlay()
      } else {
        refreshSelection()
      }
      lastTool = tool
      if (stage) stage.container().style.cursor = tool === 'hand' ? 'grab' : ''
    })
  })

  function round(value: number) {
    return Math.round(value * 10) / 10
  }
</script>

<div class="canvas-host" bind:this={host} aria-label="Label canvas"></div>

<style>
  .canvas-host {
    position: absolute;
    inset: 0;
    background: var(--bg-workspace);
    overflow: hidden;
  }
</style>
