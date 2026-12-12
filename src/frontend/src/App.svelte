<script lang="ts">
  import { onMount, tick } from 'svelte'
  import {
    AlertTriangle,
    AlignCenter,
    AlignCenterHorizontal,
    AlignLeft,
    AlignRight,
    AlignCenterVertical,
    AlignEndHorizontal,
    AlignEndVertical,
    AlignStartHorizontal,
    AlignStartVertical,
    ArrowDown,
    ArrowLeftRight,
    ArrowUpDown,
    ArrowRight,
    ArrowUp,
    Barcode,
    Circle,
    ClipboardPaste,
    Copy,
    CopyPlus,
    Diamond,
    Database,
    Eye,
    EyeOff,
    FileCode2,
    FileDown,
    FilePlus2,
    Folder,
    FolderOpen,
    Grid3X3,
    Group as GroupIcon,
    Hand,
    Hexagon,
    Highlighter,
    Image as ImageIcon,
    Layers,
    List,
    ListOrdered,
    Lock,
    Magnet,
    Maximize2,
    MousePointer2,
    Minus,
    Pentagon,
    PanelLeft,
    PanelLeftOpen,
    PanelRight,
    PanelRightOpen,
    Play,
    Power,
    Printer,
    QrCode,
    RectangleHorizontal,
    Redo2,
    RemoveFormatting,
    RotateCw,
    Ruler,
    Save,
    SaveAll,
    Scissors,
    Server,
    Settings,
    SlidersHorizontal,
    Square,
    SquareRoundCorner,
    Star,
    Strikethrough,
    Table as TableIcon,
    TextCursorInput,
    Subscript,
    Superscript,
    Trash2,
    Triangle,
    Type,
    Underline,
    Undo2,
    Ungroup,
    Unlock,
    Upload,
    Workflow,
    ZoomIn,
    ZoomOut,
  } from '@lucide/svelte'
  import Quill from 'quill'
  import 'quill/dist/quill.snow.css'
  import { marked } from 'marked'
  import helpMarkdown from './lib/help.md?raw'
  import DesignerCanvas from './components/DesignerCanvas.svelte'
  import Inspector from './components/Inspector.svelte'
  import { api, isWails } from './lib/api'
  import { BARCODE_DEFS, DEFAULT_BARCODE_IDS } from './lib/barcodes'
  import { DEFAULT_THEME, THEME_PROFILES, applyThemeProfile, themeProfile as themeProfileById } from './design/themes'
  import { deltaToRuns, normalizeColor, runsFromText, runsToDelta } from './lib/rich'
  import type {
    APIInfo,
    AppInfo,
    Connector,
    DataSource,
    DataTable,
    DocumentMetadata,
    DraftInfo,
    ElementType,
    FieldFormat,
    ImageAsset,
    LabelElement,
    LayerGroup,
    PagePreview,
    Preview,
    PrinterCodeImport,
    PrintCheck,
    BatchPrintCheck,
    PrintRecord,
    PrinterProfile,
    TableCell,
    TableSpec,
    Template,
    TemplateLibraryItem,
    TextRun,
    ValidationIssue,
  } from './lib/types'

  let template = $state<Template | null>(null)
  let selectedId = $state<string | null>(null)
  let selectedGroupId = $state<string | null>(null)
  let renamingGroupId = $state<string | null>(null)
  let renamingGroupName = $state('')
  let multiIds = $state<string[]>([])
  let preview = $state<Preview | null>(null)
  let appInfo = $state<AppInfo | null>(null)
  let revision = $state(0)
  let dirty = $state(false)
  let saving = $state(false)
  let rendering = $state(false)
  let status = $state('Loading workspace…')
  let error = $state('')
  let printers = $state<PrinterProfile[]>([])
  let printOpen = $state(false)
  let selectedPrinterId = $state('')
  let printAddress = $state('')
  let copies = $state(1)
  let printing = $state(false)
  let printError = $state('')
  let dataset = $state<DataTable | null>(null)
  let dataRowIndex = $state(0)
  let dataOpen = $state(false)
  let dataBusy = $state(false)
  let dataError = $state('')
  let dataSources = $state<DataSource[]>([])
  let apiInfo = $state<APIInfo | null>(null)
  let apiToggleBusy = $state(false)
  let fonts = $state<string[]>(['Noto Sans'])
  let newConfirmOpen = $state(false)
  let closeConfirmOpen = $state(false)
  let exportOpen = $state(false)
  let exportFormat = $state<'png' | 'jpeg' | 'svg' | 'pdf'>('pdf')
  let exportScope = $state<'current' | 'all' | 'range'>('current')
  let exportRangeStart = $state(1)
  let exportRangeEnd = $state(10)
  let exportBusy = $state(false)
  let exportError = $state('')
  let codeImportOpen = $state(false)
  let codeImportText = $state('')
  let codeImportFormat = $state('auto')
  let codeImportName = $state('')
  let codeImportBusy = $state(false)
  let codeImportError = $state('')
  let codeImportWarnings = $state<string[]>([])
  let codeImportDone = $state(false)
  let textEditorOpen = $state(false)
  let textEditorId = $state<string | null>(null)
  let editorMode = $state<'line' | 'rich'>('line')
  let textEditorAlign = $state<'left' | 'center' | 'right'>('left')
  let textEditorFamily = $state('Noto Sans')
  let textEditorSize = $state(10)
  let textEditorColor = $state('#111827')
  let textEditorHighlight = $state('#fef08a')
  let textEditorLineSpacing = $state(1)
  let editorBold = $state(false)
  let editorItalic = $state(false)
  let editorUnderline = $state(false)
  let editorStrike = $state(false)
  let editorUnordered = $state(false)
  let editorOrdered = $state(false)
  let editorHighlightActive = $state(false)
  let editorHighlightColor = $state('')
  let quillHost = $state<HTMLDivElement | null>(null)
  let quill: Quill | null = null
  let quillRange: { index: number; length: number } | null = null
  let quillFormatsReady = false
  let tableEditorOpen = $state(false)
  let tableEditorId = $state<string | null>(null)
  let tableDraft = $state<LabelElement | null>(null)
  let tableFocus = $state<{ row: number; col: number } | null>(null)
  let focusedTableCell = $derived.by(() => {
    const table = tableDraft?.table
    if (!table || !tableFocus) return null
    return table.rows[tableFocus.row]?.cells[tableFocus.col] ?? null
  })
  let connectors = $state<Connector[]>([])
  let connectorsOpen = $state(false)
  let connectorBusy = $state(false)
  let connectorError = $state('')
  let editingConnector = $state<Connector | null>(null)
  let connectorColumns = $state<string[]>([])
  let connectorFormatBusy = $state(false)
  let selectedSourceId = $state('')
  let sourceName = $state('Local SLD')
  let printScope = $state<'current' | 'all'>('current')
  let printCheck = $state<PrintCheck | null>(null)
  let batchPrintCheck = $state<BatchPrintCheck | null>(null)
  let duplicateWarning = $state(false)
  let printHistory = $state<PrintRecord[]>([])
  let pagePreviewOpen = $state(false)
  let pagePreview = $state<PagePreview | null>(null)
  let pagePreviewBusy = $state(false)
  let pagePreviewUpdating = $state(false)
  let pagePreviewError = $state('')
  let pagePreviewSeq = 0
  let validationIssues = $state<ValidationIssue[]>([])
  let validationOpen = $state(false)
  let validationSeq = 0
  let draftInfo = $state<DraftInfo | null>(null)
  let draftPromptOpen = $state(false)
  let autosaveReady = $state(false)
  let settingsOpen = $state(false)
  let templateLibraryOpen = $state(false)
  let templateLibrary = $state<TemplateLibraryItem[]>([])
  let templateLibraryBusy = $state(false)
  let templateLibraryError = $state('')
  let templateFolder = $state('')
  let templateSearch = $state('')
  let documentInfoOpen = $state(false)
  let metadataDraft = $state<DocumentMetadata | null>(null)
  let metadataTags = $state('')
  let metadataCustom = $state<Array<{ key: string; value: string }>>([])
  let helpOpen = $state(false)
  let helpZoom = $state(1)
  let helpHtml = $derived(marked.parse(helpMarkdown) as string)

  function helpZoomIn() {
    helpZoom = Math.min(2, Math.round((helpZoom + 0.1) * 10) / 10)
  }
  function helpZoomOut() {
    helpZoom = Math.max(0.7, Math.round((helpZoom - 0.1) * 10) / 10)
  }
  function helpZoomReset() {
    helpZoom = 1
  }
  let printerSettingsOpen = $state(false)
  let printerDraft = $state<PrinterProfile | null>(null)
  let printerSettingsError = $state('')
  let printerSettingsBusy = $state(false)
  let printerTestResult = $state('')
  let defaultPrinterId = $state('')
  let sqlitePath = $state('')
  let sqliteQuery = $state('SELECT * FROM cmdb_assets')
  let sqlServer = $state('127.0.0.1:1433')
  let sqlDatabase = $state('SLD_Demo')
  let sqlUser = $state('sld_reader')
  let sqlPassword = $state('')
  let sqlEncrypt = $state(true)
  let sqlQuery = $state('SELECT TOP 50 OrderNo, Customer, Address, Qty, Lot FROM dbo.Orders ORDER BY OrderNo')
  let showRulers = $state(true)
  let showGrid = $state(true)
  let showSnap = $state(true)
  const BARCODE_SETTINGS_KEY = 'sld.enabledBarcodes'
  const THEME_SETTINGS_KEY = 'sld.themeProfile'
  function loadThemeProfile(): string {
    try {
      const raw = localStorage.getItem(THEME_SETTINGS_KEY)
      if (raw && THEME_PROFILES.some((profile) => profile.id === raw)) return raw
    } catch {
      // localStorage can be unavailable in restricted webviews.
    }
    return DEFAULT_THEME
  }
  const initialTheme = loadThemeProfile()
  let themeProfile = $state(initialTheme)
  const themeLabel = $derived(themeProfileById(themeProfile).label)
  if (typeof document !== 'undefined') applyThemeProfile(initialTheme)
  function selectTheme(id: string) {
    themeProfile = id
    applyThemeProfile(id)
    revision += 1
    try {
      localStorage.setItem(THEME_SETTINGS_KEY, id)
    } catch {
      // Keep the in-memory setting if localStorage is unavailable.
    }
  }
  const tableAlignGroups = [
    { kind: 'header', label: 'Header' },
    { kind: 'data', label: 'Data' },
    { kind: 'cell', label: 'Cell' },
  ] as const
  type TableAlignKind = (typeof tableAlignGroups)[number]['kind']

  function loadEnabledBarcodes(): string[] {
    try {
      const raw = localStorage.getItem(BARCODE_SETTINGS_KEY)
      if (raw) {
        const parsed = JSON.parse(raw) as string[]
        if (Array.isArray(parsed) && parsed.length > 0) return parsed
      }
    } catch {
      // localStorage can be unavailable in restricted webviews.
    }
    return [...DEFAULT_BARCODE_IDS]
  }
  let enabledBarcodes = $state<string[]>(loadEnabledBarcodes())
  function toggleBarcodeSymbology(id: string) {
    if (enabledBarcodes.includes(id)) {
      if (enabledBarcodes.length <= 1) {
        status = 'Keep at least one barcode symbology enabled'
        return
      }
      enabledBarcodes = enabledBarcodes.filter((value) => value !== id)
    } else {
      enabledBarcodes = [...enabledBarcodes, id]
    }
    try {
      localStorage.setItem(BARCODE_SETTINGS_KEY, JSON.stringify(enabledBarcodes))
    } catch {
      // Keep the in-memory setting if localStorage is unavailable.
    }
  }
  let leftDockOpen = $state(true)
  let rightDockOpen = $state(true)
  let fitNonce = $state(0)
  let zoom = $state(1)
  let activeTool = $state<'select' | 'hand'>('select')
  let history = $state<string[]>([])
  let historyIndex = $state(-1)
  let savedHistoryIndex = $state(-1)
  let pendingAction = $state<'new' | 'open'>('new')
  const HISTORY_MAX_ENTRIES = 60
  const HISTORY_MAX_BYTES = 64 * 1024 * 1024
  let historyImages = new Map<string, string>()
  let historyImageKeys = new Map<string, string>()
  let historyImageSeq = 0
  type ElementClipboard = { elements: LabelElement[]; groups: LayerGroup[] }
  let elementClipboard = $state.raw<ElementClipboard | null>(null)
  let autosaveTimer: ReturnType<typeof setTimeout> | undefined
  let renderTimer: ReturnType<typeof setTimeout> | undefined
  let renderSeq = 0
  let previewNonce = $state(0)

  let selectedElement = $derived(
    template ? (template.elements.find((e) => e.id === selectedId) ?? null) : null,
  )
  let selectedGroup = $derived(
    template ? (template.groups?.find((g) => g.id === selectedGroupId) ?? null) : null,
  )
  let selectedGroupMembers = $derived(
    template && selectedGroup
      ? template.elements.filter((e) => e.groupId === selectedGroup.id).sort((a, b) => b.z - a.z)
      : [],
  )
  let highlightedIds = $derived(
    Array.from(
      new Set([
        ...(selectedGroup ? selectedGroupMembers.map((e) => e.id) : []),
        ...(selectedId ? [selectedId] : []),
        ...multiIds,
      ]),
    ),
  )

  type LayerRow =
    | { kind: 'group'; group: LayerGroup; members: LabelElement[]; z: number }
    | { kind: 'element'; el: LabelElement; z: number }

  let layerRows: LayerRow[] = $derived.by(() => {
    if (!template) return []
    const groups = template.groups ?? []
    const byGroup = new Map<string, LabelElement[]>()
    const ungrouped: LabelElement[] = []
    for (const el of template.elements) {
      if (el.groupId && groups.some((g) => g.id === el.groupId)) {
        const list = byGroup.get(el.groupId) ?? []
        list.push(el)
        byGroup.set(el.groupId, list)
      } else {
        ungrouped.push(el)
      }
    }
    const rows: LayerRow[] = []
    for (const group of groups) {
      const members = (byGroup.get(group.id) ?? []).sort((a, b) => b.z - a.z)
      rows.push({
        kind: 'group',
        group,
        members,
        z: members.length ? Math.max(...members.map((m) => m.z)) : 0,
      })
    }
    for (const el of ungrouped) rows.push({ kind: 'element', el, z: el.z })
    return rows.sort((a, b) => b.z - a.z)
  })
  let selectedPrinter = $derived(printers.find((p) => p.id === selectedPrinterId) ?? null)
  let currentData = $derived(dataset?.rows[dataRowIndex] ?? null)
  let selectedSource = $derived(dataSources.find((source) => source.id === selectedSourceId) ?? null)
  let filteredTemplates = $derived.by(() => {
    const q = templateSearch.trim().toLowerCase()
    if (!q) return templateLibrary
    return templateLibrary.filter((item) => `${item.name} ${item.id} ${item.path}`.toLowerCase().includes(q))
  })

  $effect(() => {
    if (!template?.name) return
    void api.SetWindowTitle(template.name + (dirty ? ' *' : ''))
  })

  function hasUnsavedChanges() {
    return dirty || (historyIndex >= 0 && historyIndex !== savedHistoryIndex && history.length > 1)
  }

  $effect(() => {
    void api.SetDirty(hasUnsavedChanges())
  })

  $effect(() => {
    const payload = template && dirty && autosaveReady ? snapshot() : null
    if (!payload) return
    if (autosaveTimer) clearTimeout(autosaveTimer)
    autosaveTimer = setTimeout(() => {
      void api.SaveDraft(payload)
    }, 1200)
    return () => {
      if (autosaveTimer) clearTimeout(autosaveTimer)
    }
  })

  async function refreshValidation() {
    const payload = snapshot()
    if (!payload) return
    const seq = ++validationSeq
    try {
      const issues = await api.ValidateTemplate(payload, currentData, dataRowIndex)
      if (seq === validationSeq) validationIssues = Array.isArray(issues) ? issues : []
    } catch {
      if (seq === validationSeq) validationIssues = []
    }
  }

  async function restoreDraft() {
    if (!draftInfo) return
    template = normalizeTemplate(draftInfo.template)
    selectedId = null
    selectedGroupId = null
    multiIds = []
    dirty = true
    revision += 1
    resetHistory()
    dirty = true
    draftPromptOpen = false
    draftInfo = null
    autosaveReady = true
    status = 'Recovered unsaved draft'
    scheduleRender()
  }

  async function discardDraft() {
    try {
      await api.ClearDraft()
    } catch {
      // Keep going; the file will be replaced by the next autosave.
    }
    draftPromptOpen = false
    draftInfo = null
    autosaveReady = true
    status = 'Draft discarded'
  }

  onMount(async () => {
    const runtime = (window as unknown as {
      runtime?: { EventsOn?: (event: string, cb: (data: unknown) => void) => void }
    }).runtime
    runtime?.EventsOn?.('sld:open-template', (data) => {
      const opened = data as Template
      template = normalizeTemplate(opened)
      resetActiveDataset()
      selectedId = null
      selectedGroupId = null
      multiIds = []
      dirty = false
      revision += 1
      status = `Opened · ${opened.name}`
      resetHistory()
      scheduleRender()
    })
    runtime?.EventsOn?.('sld:before-close', () => {
      closeConfirmOpen = true
    })
    try {
      const [info, loaded, profiles, integration, savedDefault, fontList] = await Promise.all([
        api.GetAppInfo(),
        api.GetTemplate(),
        api.GetPrinterProfiles(),
        api.GetAPIInfo(),
        api.GetDefaultPrinter(),
        api.ListFonts(),
      ])
      appInfo = info
      printers = profiles
      apiInfo = integration
      if (fontList.length > 0) fonts = Array.from(new Set(fontList.filter(Boolean)))
      defaultPrinterId =
        savedDefault && profiles.some((p) => p.id === savedDefault)
          ? savedDefault
          : (profiles[0]?.id ?? '')
      selectedPrinterId = defaultPrinterId
      const next = normalizeTemplate(loaded)
      const def = profiles.find((p) => p.id === defaultPrinterId)
      if (next.name === 'Untitled' && next.elements.length === 0 && def?.widthMm && def?.heightMm) {
        const landscape = (next.layout?.orientation ?? 'landscape') === 'landscape'
        next.size.widthMm = landscape ? Math.max(def.widthMm, def.heightMm) : def.widthMm
        next.size.heightMm = landscape ? Math.min(def.widthMm, def.heightMm) : def.heightMm
      }
      template = next
      status = isWails ? 'Ready' : 'Browser preview — Wails bindings unavailable'
      resetHistory()
      scheduleRender()
      try {
        const draft = await api.LoadDraft()
        if (draft?.template) {
          draftInfo = draft
          draftPromptOpen = true
          status = 'Unsaved draft found'
        } else {
          autosaveReady = true
        }
      } catch {
        autosaveReady = true
      }
      try {
        dataSources = await api.GetDataSources()
      } catch {
        dataSources = []
      }
      await refreshConnectors()
    } catch (err) {
      error = String(err)
      status = 'Failed to load workspace'
    }
  })

  function snapshot(): Template | null {
    return template ? ($state.snapshot(template) as Template) : null
  }

  function normalizeTemplate(t: Template): Template {
    if (!t.layout) {
      t.layout = {
        media: 'label',
        orientation: (t.size?.widthMm ?? 0) >= (t.size?.heightMm ?? 0) ? 'landscape' : 'portrait',
        mediaWidthMm: 0,
        mediaHeightMm: 0,
        margin: { top: 0, right: 0, bottom: 0, left: 0 },
        columns: 1,
        rows: 1,
        gapXMm: 0,
        gapYMm: 0,
      }
    }
    if (!t.groups) t.groups = []
    return t
  }

  function encodeHistory(payload: Template): string {
    for (const el of payload.elements) {
      if (el.type === 'image' && el.src?.startsWith('data:')) {
        el.src = historyPlaceholder(el.src)
      }
    }
    return JSON.stringify(payload)
  }

  function historyPlaceholder(src: string): string {
    let key = historyImageKeys.get(src)
    if (!key) {
      key = `sldimg:${++historyImageSeq}`
      historyImageKeys.set(src, key)
      historyImages.set(key, src)
    }
    return key
  }

  function decodeHistory(raw: string): Template {
    const parsed = JSON.parse(raw) as Template
    for (const el of parsed.elements ?? []) {
      if (el.type === 'image' && el.src?.startsWith('sldimg:')) {
        el.src = historyImages.get(el.src) ?? ''
      }
    }
    return parsed
  }

  function pruneHistoryImages() {
    const used = new Set<string>()
    for (const entry of history) {
      for (const match of entry.matchAll(/sldimg:\d+/g)) used.add(match[0])
    }
    for (const [src, key] of historyImageKeys) {
      if (!used.has(key)) {
        historyImageKeys.delete(src)
        historyImages.delete(key)
      }
    }
  }

  function historyImageBytes() {
    let total = 0
    for (const value of historyImages.values()) total += value.length
    return total
  }

  function trimHistory() {
    let textBytes = history.reduce((sum, entry) => sum + entry.length, 0)
    while (
      history.length > 1 &&
      (history.length > HISTORY_MAX_ENTRIES ||
        textBytes + historyImageBytes() > HISTORY_MAX_BYTES)
    ) {
      const removed = history.shift()
      textBytes -= removed?.length ?? 0
      pruneHistoryImages()
    }
    historyIndex = history.length - 1
    pruneHistoryImages()
  }

  function resetHistory() {
    historyImages.clear()
    historyImageKeys.clear()
    historyImageSeq = 0
    const payload = snapshot()
    if (!payload) {
      history = []
      historyIndex = -1
      savedHistoryIndex = -1
      return
    }
    history = [encodeHistory(payload)]
    historyIndex = 0
    savedHistoryIndex = 0
  }

  function pushHistory() {
    const payload = snapshot()
    if (!payload) return
    const key = encodeHistory(payload)
    if (historyIndex >= 0 && history[historyIndex] === key) return
    history = history.slice(0, historyIndex + 1)
    history.push(key)
    trimHistory()
  }

  function markDirty() {
    pushHistory()
    dirty = true
    revision += 1
    scheduleRender()
  }

  function restoreHistory(index: number) {
    const state = history[index]
    if (!state) return
    template = decodeHistory(state)
    historyIndex = index
    dirty = index !== savedHistoryIndex
    revision += 1
    status = index === 0 ? 'Undo to initial state' : 'History restored'
    scheduleRender()
  }

  function undo() {
    if (historyIndex <= 0) return
    restoreHistory(historyIndex - 1)
  }

  function redo() {
    if (historyIndex >= history.length - 1) return
    restoreHistory(historyIndex + 1)
  }

  function scheduleRender() {
    if (renderTimer) clearTimeout(renderTimer)
    renderTimer = setTimeout(renderNow, 180)
  }

  async function renderNow() {
    const payload = snapshot()
    if (!payload) return
    const seq = ++renderSeq
    rendering = true
    try {
      const next = await api.RenderPreviewAt(payload, currentData, dataRowIndex)
      if (seq !== renderSeq) return
      preview = next
      previewNonce += 1
      window.dispatchEvent(new CustomEvent('sld:preview', { detail: next.dataUrl }))
      // Nudge the canvas to rebuild/repaint after the bitmap arrives; WebKit
      // can otherwise defer the compositor update until the next input.
      revision += 1
      status = `Ready · ${next.renderMs} ms render`
      error = ''
      void refreshValidation()
    } catch (err) {
      if (seq !== renderSeq) return
      error = String(err)
      status = 'Render failed'
    } finally {
      if (seq === renderSeq) rendering = false
    }
  }

  async function save(): Promise<boolean> {
    const payload = snapshot()
    if (!payload) return false
    saving = true
    try {
      const saved = await api.SaveTemplate(payload)
      template = saved
      dirty = false
      savedHistoryIndex = historyIndex
      validationIssues = []
      await api.ClearDraft().catch(() => {})
      status = `Saved · version ${saved.version}`
      return true
    } catch (err) {
      error = String(err)
      status = 'Save failed'
      return false
    } finally {
      saving = false
    }
  }

  async function saveAs() {
    const payload = snapshot()
    if (!payload) return
    saving = true
    try {
      const result = await api.SaveTemplateAs(payload)
      if (!result) return
      template = normalizeTemplate(result.template)
      dirty = false
      revision += 1
      resetHistory()
      savedHistoryIndex = historyIndex
      await api.ClearDraft().catch(() => {})
      scheduleRender()
      status = `Saved as · ${result.path}`
      error = ''
    } catch (err) {
      error = String(err)
      status = 'Save As failed'
    } finally {
      saving = false
    }
  }

  async function refreshPagePreview(initial = false) {
    const payload = snapshot()
    if (!payload) return
    const seq = ++pagePreviewSeq
    pagePreviewError = ''
    if (initial || !pagePreview) pagePreviewBusy = true
    else pagePreviewUpdating = true
    try {
      const next = await api.RenderPagePreviewAt(payload, currentData, dataRowIndex)
      if (seq !== pagePreviewSeq) return
      // Preload the bitmap before swapping, so next/prev never blanks the
      // preview frame while the new record is rendering.
      await new Promise<void>((resolve, reject) => {
        const image = new Image()
        image.onload = () => resolve()
        image.onerror = () => reject(new Error('Could not decode preview image'))
        image.src = next.dataUrl
      })
      if (seq !== pagePreviewSeq) return
      pagePreview = next
    } catch (err) {
      if (seq === pagePreviewSeq) pagePreviewError = String(err)
    } finally {
      if (seq === pagePreviewSeq) {
        pagePreviewBusy = false
        pagePreviewUpdating = false
      }
    }
  }

  function openPagePreview() {
    pagePreviewOpen = true
    void refreshPagePreview(true)
  }

  function stepDataRecord(delta: number) {
    if (!dataset || dataset.rows.length === 0) return
    dataRowIndex = (dataRowIndex + delta + dataset.rows.length) % dataset.rows.length
    scheduleRender()
    if (pagePreviewOpen) void refreshPagePreview(false)
  }

  function stepDataRecordTo(index: number) {
    if (!dataset || dataset.rows.length === 0) return
    dataRowIndex = Math.max(0, Math.min(dataset.rows.length - 1, index))
    scheduleRender()
    if (pagePreviewOpen) void refreshPagePreview(false)
  }

  function stepPagePreview(delta: number) {
    stepDataRecord(delta)
  }

  function startPrintDialog() {
    if (!selectedPrinterId) {
      selectedPrinterId = defaultPrinterId || printers[0]?.id || ''
    }
    if (!selectedPrinterId) {
      status = 'No printer profile available'
      return
    }
    printError = ''
    copies = 1
    printScope = 'current'
    printCheck = null
    batchPrintCheck = null
    duplicateWarning = false
    printAddress =
      printers.find((printer) => printer.id === selectedPrinterId)?.address ?? '127.0.0.1:9100'
    printOpen = true
    void refreshValidation()
  }

  function choosePrinter() {
    printAddress = printers.find((p) => p.id === selectedPrinterId)?.address ?? printAddress
  }

  function openSettings() {
    settingsOpen = true
    void loadPrintHistory()
    void api.GetTemplateFolder().then((path) => (templateFolder = path)).catch(() => {})
  }

  async function openTemplateLibrary() {
    templateLibraryOpen = true
    await refreshTemplateLibrary()
  }

  async function refreshTemplateLibrary() {
    templateLibraryBusy = true
    templateLibraryError = ''
    try {
      templateFolder = await api.GetTemplateFolder()
      templateLibrary = await api.ListTemplateLibrary()
    } catch (err) {
      templateLibraryError = String(err)
    } finally {
      templateLibraryBusy = false
    }
  }

  async function chooseTemplateFolder() {
    try {
      const path = await api.BrowseTemplateFolder()
      if (!path) return
      templateFolder = path
      await refreshTemplateLibrary()
      status = `Template folder · ${path}`
    } catch (err) {
      templateLibraryError = String(err)
    }
  }

  async function openLibraryTemplate(item: TemplateLibraryItem) {
    if (!item.path) return
    if (hasUnsavedChanges()) {
      status = 'Save or discard changes before opening another template'
      return
    }
    try {
      const opened = await api.OpenTemplatePath(item.path)
      if (!opened) return
      template = normalizeTemplate(opened)
      resetActiveDataset()
      selectedId = null
      selectedGroupId = null
      multiIds = []
      dirty = false
      revision += 1
      resetHistory()
      scheduleRender()
      templateLibraryOpen = false
      status = `Opened ${opened.name}`
    } catch (err) {
      templateLibraryError = String(err)
    }
  }

  async function toggleIntegrationAPI(enabled: boolean) {
    apiToggleBusy = true
    try {
      await api.SetAPIEnabled(enabled)
      apiInfo = await api.GetAPIInfo()
      status = enabled ? 'Integration API enabled' : 'Integration API disabled'
      error = ''
    } catch (err) {
      error = String(err)
      status = enabled ? 'Could not enable Integration API' : 'Could not disable Integration API'
      try {
        apiInfo = await api.GetAPIInfo()
      } catch {
        // Keep the previous info.
      }
    } finally {
      apiToggleBusy = false
    }
  }

  function openDocumentInfo() {
    if (!template) return
    const m = template.metadata ?? {}
    metadataDraft = {
      ...m,
      tags: [...(m.tags ?? [])],
      custom: { ...(m.custom ?? {}) },
    }
    metadataTags = (m.tags ?? []).join(', ')
    metadataCustom = Object.entries(m.custom ?? {}).map(([key, value]) => ({ key, value }))
    documentInfoOpen = true
  }

  function addMetadataCustom() {
    metadataCustom = [...metadataCustom, { key: '', value: '' }]
  }

  function removeMetadataCustom(index: number) {
    metadataCustom = metadataCustom.filter((_, i) => i !== index)
  }

  function applyDocumentInfo() {
    if (!template || !metadataDraft) return
    const tags = metadataTags
      .split(',')
      .map((tag) => tag.trim())
      .filter(Boolean)
    const custom: Record<string, string> = {}
    for (const entry of metadataCustom) {
      const key = entry.key.trim()
      if (key) custom[key] = entry.value
    }
    template.metadata = { ...metadataDraft, tags, custom }
    documentInfoOpen = false
    markDirty()
    status = 'Document information updated'
  }

  function formatMetadataDate(value?: string): string {
    if (!value) return '—'
    const date = new Date(value)
    return Number.isNaN(date.getTime()) ? value : date.toLocaleString()
  }

  function openPrinterSettings() {
    printerSettingsOpen = true
    printerSettingsError = ''
    printerTestResult = ''
    const current = printers.find((p) => p.id === selectedPrinterId) ?? printers[0] ?? null
    printerDraft = current ? { ...current } : null
  }

  function choosePrinterDraft(id: string) {
    const found = printers.find((p) => p.id === id)
    printerDraft = found ? { ...found } : null
    printerTestResult = ''
  }

  function printerLanguage(profile: PrinterProfile): 'zpl' | 'tspl' | 'raster' {
    return profile.mode === 'raster' ? 'raster' : profile.protocol
  }

  function setPrinterLanguage(profile: PrinterProfile, value: string) {
    if (value === 'raster') {
      profile.protocol = 'zpl'
      profile.mode = 'raster'
    } else if (value === 'tspl') {
      profile.protocol = 'tspl'
      profile.mode = 'native'
    } else {
      profile.protocol = 'zpl'
      profile.mode = 'native'
    }
  }

  function addPrinterDraft() {
    const base = printers.find((p) => p.id === 'zebra-zpl-203') ?? printers[0]
    if (!base) return
    printerDraft = {
      ...base,
      id: `prn_${Date.now()}`,
      name: 'New printer',
      address: '127.0.0.1:9100',
      protocol: 'zpl',
      mode: 'native',
      builtIn: false,
    }
    printerTestResult = ''
    printerSettingsError = ''
  }

  async function savePrinterDraft() {
    if (!printerDraft) return
    printerSettingsBusy = true
    printerSettingsError = ''
    try {
      const saved = await api.SavePrinterProfile($state.snapshot(printerDraft) as PrinterProfile)
      printers = printers.some((p) => p.id === saved.id)
        ? printers.map((p) => (p.id === saved.id ? saved : p))
        : [...printers, saved]
      printerDraft = { ...saved }
      status = `Saved printer · ${saved.name}`
    } catch (err) {
      printerSettingsError = String(err)
    } finally {
      printerSettingsBusy = false
    }
  }

  async function deletePrinterDraft() {
    if (!printerDraft || printerDraft.builtIn) return
    if (!window.confirm(`Delete printer “${printerDraft.name}”?`)) return
    printerSettingsBusy = true
    printerSettingsError = ''
    try {
      await api.DeletePrinterProfile(printerDraft.id)
      printers = printers.filter((p) => p.id !== printerDraft?.id)
      if (defaultPrinterId === printerDraft.id) {
        defaultPrinterId = printers[0]?.id ?? ''
      }
      if (selectedPrinterId === printerDraft.id) {
        selectedPrinterId = defaultPrinterId || printers[0]?.id || ''
      }
      printerDraft = printers[0] ? { ...printers[0] } : null
      printerTestResult = ''
      status = 'Printer deleted'
    } catch (err) {
      printerSettingsError = String(err)
    } finally {
      printerSettingsBusy = false
    }
  }

  async function resetPrinterDraft() {
    if (!printerDraft) return
    printerSettingsBusy = true
    printerSettingsError = ''
    try {
      const def = await api.ResetPrinterProfile(printerDraft.id)
      printers = printers.map((p) => (p.id === def.id ? def : p))
      printerDraft = { ...def }
      printerTestResult = ''
      status = `Reset printer · ${def.name}`
    } catch (err) {
      printerSettingsError = String(err)
    } finally {
      printerSettingsBusy = false
    }
  }

  async function testPrinterDraft() {
    if (!printerDraft) return
    printerSettingsBusy = true
    printerTestResult = ''
    try {
      await api.TestPrinterConnection(printerDraft.address)
      printerTestResult = `Connected to ${printerDraft.address}`
    } catch (err) {
      printerTestResult = `Failed: ${String(err)}`
    } finally {
      printerSettingsBusy = false
    }
  }

  async function makeDefaultPrinter(id: string) {
    try {
      await api.SetDefaultPrinter(id)
      defaultPrinterId = id
      selectedPrinterId = id
      status = `Default printer set · ${printers.find((p) => p.id === id)?.name ?? id}`
    } catch (err) {
      error = String(err)
    }
  }

  async function openConfigFolder() {
    try {
      await api.OpenConfigFolder()
    } catch (err) {
      error = String(err)
    }
  }

  async function checkPrintDuplicates(payload: Template): Promise<boolean> {
    duplicateWarning = false
    printCheck = null
    batchPrintCheck = null
    try {
      if (printScope === 'all' && dataset && dataset.rows.length > 0) {
        const check = await api.CheckPrintBatch(payload, dataset.rows)
        batchPrintCheck = check
        duplicateWarning = check.duplicateCount > 0 || check.printedCount > 0
      } else {
        const check = await api.CheckPrintAt(payload, currentData, dataRowIndex)
        printCheck = check
        duplicateWarning = check.duplicate
      }
    } catch (err) {
      printError = String(err)
    }
    return duplicateWarning
  }

  async function doPrint(force = false) {
    const payload = snapshot()
    if (!payload || !selectedPrinterId) return
    printError = ''
    if (!force && (await checkPrintDuplicates(payload))) return
    printing = true
    try {
      if (printScope === 'all' && dataset && dataset.rows.length > 0) {
        const res = await api.PrintBatch(payload, selectedPrinterId, printAddress, copies, dataset.rows)
        status = res.cancelled
          ? `Cancelled after ${res.jobs} labels · ${res.bytes} bytes`
          : `Sent ${res.jobs} records · ${res.bytes} bytes · ${selectedPrinter?.protocol.toUpperCase() ?? ''} · ${printAddress}`
      } else {
        const res = await api.PrintTemplateAt(payload, selectedPrinterId, printAddress, copies, currentData, dataRowIndex)
        status = `Sent ${res.bytes} bytes · ${res.protocol.toUpperCase()} · ${res.address}`
      }
      printOpen = false
      duplicateWarning = false
    } catch (err) {
      printError = String(err)
    } finally {
      printing = false
    }
  }

  async function cancelPrint() {
    try {
      await api.CancelPrint()
      status = 'Cancel requested; stopping after the current label'
    } catch (err) {
      printError = String(err)
    }
  }

  async function loadPrintHistory() {
    try {
      printHistory = await api.GetPrintHistory()
    } catch {
      printHistory = []
    }
  }

  async function clearPrintHistory() {
    try {
      await api.ClearPrintHistory()
      printHistory = []
      status = 'Print history cleared'
    } catch (err) {
      error = String(err)
    }
  }

  async function openTemplateFile() {
    try {
      const loaded = await api.OpenTemplateFile()
      if (!loaded) return
      template = normalizeTemplate(loaded)
      resetActiveDataset()
      selectedId = null
      selectedGroupId = null
      multiIds = []
      dirty = false
      revision += 1
      status = `Opened · ${loaded.name}`
      await api.ClearDraft().catch(() => {})
      resetHistory()
      scheduleRender()
    } catch (err) {
      error = String(err)
      status = 'Open failed'
    }
  }

  function openCodeImport() {
    codeImportOpen = true
    codeImportText = ''
    codeImportFormat = 'auto'
    codeImportName = ''
    codeImportBusy = false
    codeImportError = ''
    codeImportWarnings = []
    codeImportDone = false
  }

  function closeCodeImport() {
    codeImportOpen = false
    codeImportDone = false
  }

  async function pickPrinterCodeFile() {
    codeImportError = ''
    try {
      const file = await api.ReadPrinterCodeFile()
      if (!file) return
      codeImportText = file.code
      codeImportFormat = file.format || 'auto'
      codeImportName = file.name
      codeImportDone = false
      codeImportWarnings = []
      status = `Loaded printer code · ${file.name}`
    } catch (err) {
      codeImportError = String(err)
    }
  }

  async function importPrinterCode() {
    if (!codeImportText.trim()) {
      codeImportError = 'Paste or load ZPL/EPL/TSPL code first.'
      return
    }
    codeImportBusy = true
    codeImportError = ''
    try {
      const result: PrinterCodeImport = await api.ParsePrinterCode(codeImportText, codeImportFormat)
      template = normalizeTemplate(result.template)
      resetActiveDataset()
      selectedId = null
      selectedGroupId = null
      multiIds = []
      dirty = false
      revision += 1
      resetHistory()
      scheduleRender()
      codeImportWarnings = result.warnings ?? []
      codeImportDone = true
      const suffix = codeImportWarnings.length > 0 ? ` · ${codeImportWarnings.length} warning(s)` : ''
      status = `Imported ${result.format.toUpperCase()} label${suffix}`
      if (codeImportWarnings.length === 0) closeCodeImport()
    } catch (err) {
      codeImportError = String(err)
    } finally {
      codeImportBusy = false
    }
  }

  function openExportDialog() {
    exportError = ''
    exportBusy = false
    const total = dataset?.rows.length ?? 0
    if (total === 0) {
      exportScope = 'current'
      exportRangeStart = 1
    } else {
      exportRangeStart = Math.max(1, Math.min(total, Math.trunc(exportRangeStart) || 1))
      exportRangeEnd = Math.max(exportRangeStart, Math.min(total, Math.trunc(exportRangeEnd) || exportRangeStart))
    }
    exportOpen = true
  }

  function normalizedExportRange() {
    const total = dataset?.rows.length ?? 0
    if (total === 0) return { start: 1, end: 0 }
    const start = Math.max(1, Math.min(total, Math.trunc(exportRangeStart) || 1))
    const end = Math.max(start, Math.min(total, Math.trunc(exportRangeEnd) || start))
    return { start, end }
  }

  function selectExportRange() {
    if (!dataset || dataset.rows.length === 0) return
    exportScope = 'range'
    const range = normalizedExportRange()
    exportRangeStart = range.start
    exportRangeEnd = range.end
  }

  async function runExport() {
    const payload = snapshot()
    if (!payload) return
    if (exportScope !== 'current' && (!dataset || dataset.rows.length === 0)) {
      exportError = 'No data records loaded'
      return
    }
    exportBusy = true
    exportError = ''
    try {
      let path: string
      let scopeLabel: string
      if (exportScope === 'all') {
        path = await api.ExportPages(payload, dataset!.rows, exportFormat)
        scopeLabel = 'all records'
      } else if (exportScope === 'range') {
        const range = normalizedExportRange()
        exportRangeStart = range.start
        exportRangeEnd = range.end
        path = await api.ExportPagesRange(payload, dataset!.rows, exportFormat, range.start, range.end)
        scopeLabel = `records ${range.start}–${range.end}`
      } else {
        path = await api.ExportPageAt(payload, currentData, exportFormat, dataRowIndex)
        scopeLabel = 'current record'
      }
      if (!path) return
      status = `Exported ${exportFormat.toUpperCase()} (${scopeLabel}) · ${path}`
      exportOpen = false
    } catch (err) {
      exportError = String(err)
    } finally {
      exportBusy = false
    }
  }

  async function saveAndClose() {
    if (await save()) {
      closeConfirmOpen = false
      await api.ConfirmClose()
    }
  }

  async function closeWithoutSaving() {
    closeConfirmOpen = false
    autosaveReady = false
    await api.ClearDraft()
    await api.ConfirmClose()
  }

  function openData() {
    dataError = ''
    dataOpen = true
  }

  async function importData() {
    dataBusy = true
    dataError = ''
    try {
      const table = await api.ImportDataFile()
      if (!table) return
      dataset = table
      dataRowIndex = 0
      status = `Data loaded · ${table.rows.length} records · ${table.name}`
      scheduleRender()
    } catch (err) {
      dataError = String(err)
    } finally {
      dataBusy = false
    }
  }

  async function pickSQLiteFile() {
    dataError = ''
    try {
      const path = await api.PickSQLiteFile()
      if (path) sqlitePath = path
    } catch (err) {
      dataError = String(err)
    }
  }

  async function loadSQLite() {
    dataBusy = true
    dataError = ''
    try {
      const table = await api.QuerySQLite(sqlitePath, sqliteQuery)
      dataset = table
      dataRowIndex = 0
      status = `SQLite loaded · ${table.rows.length} records · ${table.name}`
      scheduleRender()
    } catch (err) {
      dataError = String(err)
    } finally {
      dataBusy = false
    }
  }

  async function loadSQL() {
    dataBusy = true
    dataError = ''
    try {
      const saved = dataSources.find((source) => source.id === selectedSourceId)
      const useSaved =
        Boolean(saved?.hasPassword) &&
        !sqlPassword &&
        saved!.server === sqlServer &&
        saved!.database === sqlDatabase &&
        saved!.username === sqlUser &&
        Boolean(saved!.encrypt) === sqlEncrypt
      const table = useSaved
        ? await api.QuerySavedSQLServer(selectedSourceId, sqlQuery)
        : await api.QuerySQLServer(sqlServer, sqlDatabase, sqlUser, sqlPassword, sqlQuery, sqlEncrypt)
      dataset = table
      dataRowIndex = 0
      status = `Data loaded · ${table.rows.length} records · ${table.name}`
      scheduleRender()
    } catch (err) {
      dataError = String(err)
    } finally {
      dataBusy = false
    }
  }

  function newConnector(): Connector {
    return {
      id: '',
      name: 'New automation',
      kind: 'file',
      enabled: false,
      template: template?.name ?? '',
      printerId: selectedPrinterId || 'zebra-zpl-203',
      address: '',
      intervalSeconds: 30,
      path: '',
      sourceId: '',
      query: '',
      lastRun: '',
      lastStatus: '',
      watermarkColumn: '',
      watermark: '',
      formats: {},
    }
  }

  function cloneConnector(c: Connector): Connector {
    return { ...c, formats: JSON.parse(JSON.stringify(c.formats ?? {})) as Record<string, FieldFormat> }
  }

  function connectorFormat(column: string): FieldFormat {
    return editingConnector?.formats?.[column] ?? {}
  }

  function updateConnectorFormat(column: string, patch: Partial<FieldFormat>) {
    if (!editingConnector) return
    const formats = { ...(editingConnector.formats ?? {}) }
    const current = formats[column] ?? {}
    const next: FieldFormat = { ...current, ...patch }
    if (!next.type) {
      delete formats[column]
    } else {
      formats[column] = next
    }
    editingConnector = { ...editingConnector, formats }
  }

  function setConnectorFormatType(column: string, type: string) {
    if (!type) {
      if (!editingConnector) return
      const formats = { ...(editingConnector.formats ?? {}) }
      delete formats[column]
      editingConnector = { ...editingConnector, formats }
      return
    }
    updateConnectorFormat(column, { type: type as FieldFormat['type'] })
  }

  async function loadConnectorColumns() {
    if (!editingConnector || editingConnector.kind !== 'sql' || !editingConnector.sourceId) {
      connectorError = 'Choose a saved SQL connection first'
      return
    }
    connectorFormatBusy = true
    connectorError = ''
    try {
      const query = (editingConnector.query || '').replace(/'?\{\{watermark\}\}'?/g, 'NULL')
      const table = await api.QuerySavedSQLServer(editingConnector.sourceId, query)
      connectorColumns = Array.from(new Set([...table.columns, ...Object.keys(editingConnector.formats ?? {})]))
      status = `Loaded ${table.columns.length} columns for data formats`
    } catch (err) {
      connectorError = String(err)
    } finally {
      connectorFormatBusy = false
    }
  }

  function setConnectorFormatDecimals(column: string, raw: string) {
    const value = raw.trim()
    updateConnectorFormat(column, { decimals: value === '' ? undefined : Math.max(0, Math.min(10, Number(value))) })
  }

  function setConnectorFormatFields(column: string, raw: string) {
    updateConnectorFormat(column, {
      fields: raw.split(',').map((value) => value.trim()).filter(Boolean),
    })
  }

  async function refreshConnectors() {
    try {
      connectors = await api.GetConnectors()
    } catch (err) {
      connectorError = String(err)
    }
  }

  function selectConnector(c: Connector) {
    editingConnector = cloneConnector(c)
    connectorColumns = Object.keys(c.formats ?? {})
  }

  function startNewConnector() {
    editingConnector = newConnector()
    connectorColumns = []
  }

  async function openConnectors() {
    connectorsOpen = true
    connectorError = ''
    await refreshConnectors()
    if (!editingConnector) {
      if (connectors.length) selectConnector(connectors[0])
      else startNewConnector()
    }
  }

  async function saveConnector() {
    if (!editingConnector) return
    connectorBusy = true
    connectorError = ''
    try {
      const saved = await api.SaveConnector($state.snapshot(editingConnector) as Connector)
      editingConnector = saved
      await refreshConnectors()
      status = `Saved automation · ${saved.name}`
    } catch (err) {
      connectorError = String(err)
    } finally {
      connectorBusy = false
    }
  }

  async function deleteConnector(id: string) {
    try {
      await api.DeleteConnector(id)
      if (editingConnector?.id === id) startNewConnector()
      await refreshConnectors()
    } catch (err) {
      connectorError = String(err)
    }
  }

  async function toggleConnector(c: Connector) {
    try {
      const next = { ...c, enabled: !c.enabled }
      const saved = await api.SaveConnector(next)
      if (editingConnector?.id === saved.id) editingConnector = saved
      await refreshConnectors()
    } catch (err) {
      connectorError = String(err)
    }
  }

  async function runConnectorNow(id: string) {
    connectorBusy = true
    connectorError = ''
    try {
      const result = await api.RunConnectorNow(id)
      status = `Automation: ${result || 'done'}`
      await refreshConnectors()
    } catch (err) {
      connectorError = String(err)
    } finally {
      connectorBusy = false
    }
  }

  async function refreshDataSources() {
    try {
      dataSources = await api.GetDataSources()
    } catch (err) {
      dataError = String(err)
    }
  }

  function loadDataSource(ds: DataSource) {
    selectedSourceId = ds.id
    sourceName = ds.name
    sqlServer = ds.server
    sqlDatabase = ds.database
    sqlUser = ds.username
    sqlQuery = ds.query
    sqlEncrypt = Boolean(ds.encrypt)
    sqlPassword = ''
    dataError = ''
  }

  async function saveDataSource() {
    if (!sourceName.trim()) {
      dataError = 'Connection name is required'
      return
    }
    try {
      const saved = await api.SaveSQLServerSource(
        selectedSourceId,
        sourceName,
        sqlServer,
        sqlDatabase,
        sqlUser,
        sqlPassword,
        sqlQuery,
        sqlEncrypt,
      )
      selectedSourceId = saved.id
      await refreshDataSources()
      status = saved.hasPassword
        ? `Saved connection · ${sourceName} · password encrypted`
        : `Saved connection · ${sourceName}`
    } catch (err) {
      dataError = String(err)
    }
  }

  async function deleteDataSource(id: string) {
    try {
      await api.DeleteDataSource(id)
      await refreshDataSources()
    } catch (err) {
      dataError = String(err)
    }
  }

  async function copyText(value: string, label: string) {
    try {
      await navigator.clipboard.writeText(value)
      status = `${label} copied`
    } catch {
      status = `Could not copy ${label.toLowerCase()}`
    }
  }

  function resetActiveDataset() {
    dataset = null
    dataRowIndex = 0
  }

  function selectDataRow(index: number) {
    dataRowIndex = index
    scheduleRender()
  }

  function useDataRecord() {
    dataOpen = false
    scheduleRender()
    if (dataset) status = `Using record ${dataRowIndex + 1} / ${dataset.rows.length}`
  }

  function requestNew() {
    if (hasUnsavedChanges()) {
      pendingAction = 'new'
      newConfirmOpen = true
      return
    }
    void createNew(false)
  }

  function requestOpen() {
    if (hasUnsavedChanges()) {
      pendingAction = 'open'
      newConfirmOpen = true
      return
    }
    void openTemplateFile()
  }

  async function continuePending(saveFirst: boolean) {
    newConfirmOpen = false
    if (saveFirst) {
      const ok = await save()
      if (!ok) return
    } else {
      autosaveReady = false
      await api.ClearDraft()
    }
    if (pendingAction === 'open') {
      await openTemplateFile()
    } else {
      await createNew(false)
    }
    autosaveReady = true
  }

  async function createNew(saveFirst: boolean) {
    newConfirmOpen = false
    if (saveFirst) {
      const ok = await save()
      if (!ok) return
    }
    try {
      const next = normalizeTemplate(await api.NewTemplate())
      const def = printers.find((p) => p.id === defaultPrinterId)
      if (def?.widthMm && def?.heightMm) {
        const landscape = (next.layout?.orientation ?? 'landscape') === 'landscape'
        next.size.widthMm = landscape ? Math.max(def.widthMm, def.heightMm) : def.widthMm
        next.size.heightMm = landscape ? Math.min(def.widthMm, def.heightMm) : def.heightMm
      }
      template = next
      resetActiveDataset()
      selectedId = null
      selectedGroupId = null
      multiIds = []
      dirty = false
      revision += 1
      status = 'New label created'
      await api.ClearDraft().catch(() => {})
      resetHistory()
      scheduleRender()
    } catch (err) {
      error = String(err)
      status = 'Could not create label'
    }
  }

  let idSeq = 0

  function nextId(prefix: string) {
    idSeq += 1
    return `${prefix}_${Date.now().toString(36)}_${idSeq.toString(36)}`
  }

  function nextZ() {
    return template ? Math.max(0, ...template.elements.map((e) => e.z)) + 1 : 1
  }

  function addTable(rows = 3, cols = 3) {
    if (!template) return
    const colWidth = 20
    const rowHeight = 10
    const table: TableSpec = {
      columns: Array.from({ length: cols }, () => colWidth),
      rows: Array.from({ length: rows }, (_, ri) => ({
        heightMm: rowHeight,
        cells: Array.from({ length: cols }, (_, ci) => ({
          text: ri === 0 ? `Header ${ci + 1}` : '',
          bold: ri === 0,
          fill: ri === 0 ? '#eef2f7' : '',
        })),
      })),
      borderColor: '#111827',
      borderWidthMm: 0.2,
      cellPaddingMm: 1,
      headerRows: 1,
    }
    const el: LabelElement = {
      id: nextId('table'),
      type: 'table',
      name: 'Table',
      x: 10,
      y: 10,
      w: cols * colWidth,
      h: rows * rowHeight,
      rotation: 0,
      z: nextZ(),
      style: { fontFamily: 'Noto Sans', fontSizePt: 8, color: '#111827' },
      table,
    }
    template.elements.push(el)
    selectedId = el.id
    markDirty()
  }

  function addShape(shape: string) {
    if (!template) return
    const names: Record<string, string> = {
      rect: 'Rectangle',
      roundRect: 'Rounded rectangle',
      ellipse: 'Ellipse',
      triangle: 'Triangle',
      rightTriangle: 'Right triangle',
      diamond: 'Diamond',
      pentagon: 'Pentagon',
      hexagon: 'Hexagon',
      octagon: 'Octagon',
      star: 'Star',
      arrowRight: 'Arrow',
      arrowLeft: 'Arrow left',
      arrowUp: 'Arrow up',
      arrowDown: 'Arrow down',
      parallelogram: 'Parallelogram',
      trapezoid: 'Trapezoid',
      cross: 'Cross',
      cylinder: 'Cylinder',
    }
    const el: LabelElement = {
      id: nextId('shape'),
      type: 'rect',
      name: names[shape] ?? 'Shape',
      shape,
      x: 10,
      y: 10,
      w: 35,
      h: 22,
      rotation: 0,
      z: nextZ(),
      style: {
        fill: '#ffffff',
        stroke: '#111827',
        strokeWidthMm: 0.3,
        cornerRadiusMm: shape === 'roundRect' ? 3 : 0,
      },
    }
    template.elements.push(el)
    selectedId = el.id
    markDirty()
  }

  function addElement(type: ElementType) {
    if (!template) return
    const base: Omit<LabelElement, 'id' | 'type' | 'z'> = {
      name: type === 'barcode' ? 'Barcode' : type === 'richtext' ? 'Rich text' : type === 'text' ? 'Text' : 'Shape',
      x: 10,
      y: 10,
      w: 40,
      h: 12,
      rotation: 0,
      style: { color: '#111827' },
    }
    let el: LabelElement
    switch (type) {
      case 'text':
        el = {
          ...base,
          id: nextId('text'),
          type,
          z: nextZ(),
          w: 50,
          h: 10,
          text: 'New text',
          style: {
            fontFamily: 'Noto Sans',
            fontSizePt: 10,
            color: '#111827',
            align: 'left',
            verticalAlign: 'top',
          },
        }
        break
      case 'richtext':
        el = {
          ...base,
          id: nextId('richtext'),
          type,
          z: nextZ(),
          w: 50,
          h: 22,
          text: 'New text',
          style: {
            fontFamily: 'Noto Sans',
            fontSizePt: 10,
            color: '#111827',
            align: 'left',
            verticalAlign: 'top',
          },
        }
        break
      case 'barcode':
        el = {
          ...base,
          id: nextId('barcode'),
          type,
          z: nextZ(),
          w: 50,
          h: 18,
          name: 'Barcode',
          barcode: { symbology: 'code128', data: '000123', showText: true },
          style: { color: '#000000' },
        }
        break
      case 'rect':
        el = {
          ...base,
          id: nextId('rect'),
          type,
          z: nextZ(),
          w: 35,
          h: 20,
          style: { fill: '#ffffff', stroke: '#111827', strokeWidthMm: 0.3 },
        }
        break
      case 'line':
        el = {
          ...base,
          id: nextId('line'),
          type,
          name: 'Line',
          z: nextZ(),
          w: 30,
          h: 0,
          style: { stroke: '#111827', strokeWidthMm: 0.3 },
        }
        break
      case 'ellipse':
        el = {
          ...base,
          id: nextId('ellipse'),
          type,
          z: nextZ(),
          w: 20,
          h: 20,
          style: { fill: '#ffffff', stroke: '#111827', strokeWidthMm: 0.3 },
        }
        break
      default:
        return
    }
    template.elements.push(el)
    selectedId = el.id
    markDirty()
  }

  async function pickImage() {
    try {
      const asset = await api.ImportImageFile()
      if (asset) addImageAsset(asset)
    } catch (err) {
      error = String(err)
      status = 'Image import failed'
    }
  }

  async function replaceSelectedImage() {
    if (!selectedElement) return
    try {
      const asset = await api.ImportImageFile()
      if (!asset) return
      selectedElement.src = asset.dataUrl
      markDirty()
      status = `Replaced image · ${asset.name}`
    } catch (err) {
      error = String(err)
      status = 'Image import failed'
    }
  }

  function addImageAsset(asset: ImageAsset) {
    if (!template) return
    const maxW = Math.max(6, Math.min(45, template.size.widthMm - 10))
    const maxH = Math.max(6, Math.min(35, template.size.heightMm - 10))
    let w = maxW
    let h = (maxW * asset.height) / Math.max(1, asset.width)
    if (h > maxH) {
      h = maxH
      w = (maxH * asset.width) / Math.max(1, asset.height)
    }
    const el: LabelElement = {
      id: nextId('image'),
      type: 'image',
      name: asset.name.replace(/\.[^.]+$/, '') || 'Image',
      x: 5,
      y: 5,
      w: round1(w),
      h: round1(h),
      rotation: 0,
      z: nextZ(),
      src: asset.dataUrl,
      style: { imageFit: 'contain' },
    }
    template.elements.push(el)
    selectedId = el.id
    markDirty()
    status = `Added image · ${asset.name}`
  }

  function round1(value: number) {
    return Math.round(value * 10) / 10
  }

  function addQr() {
    if (!template) return
    const el: LabelElement = {
      id: nextId('qr'),
      type: 'barcode',
      name: 'QR Code',
      x: 10,
      y: 10,
      w: 30,
      h: 30,
      rotation: 0,
      z: nextZ(),
      barcode: { symbology: 'qr', data: 'https://sld.local/o/000123', errorCorrection: 'M' },
      style: { color: '#000000' },
    }
    template.elements.push(el)
    selectedId = el.id
    markDirty()
  }

  function deleteSelected() {
    if (!template) return
    if (multiIds.length > 0) {
      const ids = new Set(multiIds)
      template.elements = template.elements.filter((e) => !ids.has(e.id))
      template.groups = (template.groups ?? []).filter((g) =>
        template!.elements.some((e) => e.groupId === g.id),
      )
      selectedId = null
      selectedGroupId = null
      multiIds = []
      markDirty()
      return
    }
    if (selectedGroupId) {
      const id = selectedGroupId
      template.elements = template.elements.filter((e) => e.groupId !== id)
      template.groups = (template.groups ?? []).filter((g) => g.id !== id)
      selectedGroupId = null
      selectedId = null
      multiIds = []
      markDirty()
      return
    }
    if (!selectedId) return
    template.elements = template.elements.filter((e) => e.id !== selectedId)
    template.groups = (template.groups ?? []).filter((g) =>
      template!.elements.some((e) => e.groupId === g.id),
    )
    selectedId = null
    markDirty()
  }

  function moveLayer(direction: -1 | 1) {
    if (!template || !selectedElement) return
    const ordered = [...template.elements].sort((a, b) => a.z - b.z)
    const index = ordered.findIndex((e) => e.id === selectedElement!.id)
    const target = ordered[index + direction]
    if (!target) return
    const z = selectedElement.z
    selectedElement.z = target.z
    target.z = z
    markDirty()
  }

  function toggleHidden(el: LabelElement) {
    el.hidden = !el.hidden
    markDirty()
  }

  function toggleLocked(el: LabelElement) {
    el.locked = !el.locked
    pushHistory()
    revision += 1
  }

  function selectElement(id: string | null, additive = false) {
    if (!id) {
      selectedId = null
      selectedGroupId = null
      multiIds = []
      return
    }
    if (additive) {
      const base =
        multiIds.length === 0 && selectedId && selectedId !== id ? [selectedId] : multiIds
      multiIds = base.includes(id)
        ? base.filter((x) => x !== id)
        : [...base, id]
      selectedId = id
      selectedGroupId = null
      return
    }
    multiIds = []
    const el = template?.elements.find((e) => e.id === id)
    if (el?.groupId && template?.groups?.some((g) => g.id === el.groupId)) {
      selectedGroupId = el.groupId
      selectedId = null
      return
    }
    selectedId = id
    selectedGroupId = null
  }

  function selectLayerElement(id: string, additive = false) {
    if (additive) {
      selectElement(id, true)
      return
    }
    multiIds = []
    selectedId = id
    selectedGroupId = null
  }

  function selectGroup(id: string) {
    selectedGroupId = id
    selectedId = null
    multiIds = []
  }

  function selectRect(ids: string[], additive: boolean) {
    selectedGroupId = null
    if (additive) {
      multiIds = Array.from(new Set([...multiIds, ...ids]))
      selectedId = null
    } else {
      multiIds = ids
      selectedId = ids.length === 1 ? ids[0] : null
    }
  }

  function togglePick(id: string, additive: boolean) {
    if (!additive) {
      multiIds = []
      selectLayerElement(id)
      return
    }
    const base =
      multiIds.length === 0 && selectedId && selectedId !== id ? [selectedId] : multiIds
    multiIds = base.includes(id)
      ? base.filter((x) => x !== id)
      : [...base, id]
    selectedId = null
    selectedGroupId = null
  }

  function groupPicked() {
    if (!template || multiIds.length < 1) return
    if (!template.groups) template.groups = []
    const id = nextId('group')
    const group: LayerGroup = { id, name: `Group ${template.groups.length + 1}` }
    template.groups.push(group)
    for (const el of template.elements) {
      if (multiIds.includes(el.id)) el.groupId = id
    }
    template.groups = template.groups.filter(
      (g) => g.id === id || template!.elements.some((e) => e.groupId === g.id),
    )
    multiIds = []
    selectedGroupId = id
    selectedId = null
    markDirty()
  }

  function ungroupGroup(id: string) {
    if (!template) return
    for (const el of template.elements) {
      if (el.groupId === id) el.groupId = undefined
    }
    template.groups = (template.groups ?? []).filter((g) => g.id !== id)
    if (selectedGroupId === id) selectedGroupId = null
    markDirty()
  }

  function ungroupSelected() {
    if (selectedGroupId) ungroupGroup(selectedGroupId)
  }

  function toggleGroupHidden(group: LayerGroup) {
    group.hidden = !group.hidden
    markDirty()
  }

  function toggleGroupLocked(group: LayerGroup) {
    group.locked = !group.locked
    pushHistory()
    revision += 1
  }

  function toggleGroupCollapsed(group: LayerGroup) {
    group.collapsed = !group.collapsed
    revision += 1
  }

  function alignSelectedGroup(mode: 'left' | 'center' | 'right' | 'top' | 'middle' | 'bottom') {
    if (!template || !selectedGroup || selectedGroup.locked || selectedGroupMembers.length === 0) return
    const W = template.size.widthMm
    const H = template.size.heightMm
    const minX = Math.min(...selectedGroupMembers.map((e) => e.x))
    const maxX = Math.max(...selectedGroupMembers.map((e) => e.x + e.w))
    const minY = Math.min(...selectedGroupMembers.map((e) => e.y))
    const maxY = Math.max(...selectedGroupMembers.map((e) => e.y + e.h))
    const groupW = maxX - minX
    const groupH = maxY - minY
    let dx = 0
    let dy = 0
    if (mode === 'left') dx = -minX
    if (mode === 'center') dx = (W - groupW) / 2 - minX
    if (mode === 'right') dx = W - groupW - minX
    if (mode === 'top') dy = -minY
    if (mode === 'middle') dy = (H - groupH) / 2 - minY
    if (mode === 'bottom') dy = H - groupH - minY
    dx = Math.max(-minX, Math.min(W - maxX, dx))
    dy = Math.max(-minY, Math.min(H - maxY, dy))
    for (const el of selectedGroupMembers) {
      el.x += dx
      el.y += dy
    }
    markDirty()
  }

  function startGroupRename(group: LayerGroup) {
    renamingGroupId = group.id
    renamingGroupName = group.name
    void tick().then(() => {
      const input = document.querySelector<HTMLInputElement>('.layer-rename-input')
      input?.focus()
      input?.select()
    })
  }

  function cancelGroupRename() {
    renamingGroupId = null
    renamingGroupName = ''
  }

  function commitGroupRename() {
    if (!template || !renamingGroupId) return
    const group = template.groups?.find((item) => item.id === renamingGroupId)
    const name = renamingGroupName.trim()
    renamingGroupId = null
    renamingGroupName = ''
    if (!group || !name || group.name === name) return
    group.name = name
    markDirty()
    status = 'Group renamed'
  }

  function moveGroupInLayers(groupId: string, direction: -1 | 1) {
    if (!template) return
    const rows = [...layerRows]
    const index = rows.findIndex((row) => row.kind === 'group' && row.group.id === groupId)
    const target = index + direction
    if (index < 0 || target < 0 || target >= rows.length) return
    ;[rows[index], rows[target]] = [rows[target], rows[index]]
    let z = 1
    // Rows are listed front-to-back; assign z back-to-front so the visible
    // order matches the new list while preserving order inside each group.
    for (let i = rows.length - 1; i >= 0; i--) {
      const row = rows[i]
      if (row.kind === 'group') {
        // row.members is already front-to-back; assign back-to-front z so the
        // visible order inside the group is preserved.
        const members = [...row.members].reverse()
        for (const member of members) member.z = z++
      } else {
        row.el.z = z++
      }
    }
    selectedGroupId = groupId
    selectedId = null
    multiIds = []
    markDirty()
    status = direction < 0 ? 'Group moved up' : 'Group moved down'
  }

  function moveGroupLayer(front: boolean) {
    if (!template || selectedGroupMembers.length === 0) return
    const ids = new Set(selectedGroupMembers.map((e) => e.id))
    const others = template.elements.filter((e) => !ids.has(e.id))
    if (others.length === 0) return
    const ordered = [...selectedGroupMembers].sort((a, b) => a.z - b.z)
    if (front) {
      const base = Math.max(...others.map((e) => e.z)) + 1
      ordered.forEach((el, i) => (el.z = base + i))
    } else {
      const base = Math.min(...others.map((e) => e.z)) - ordered.length
      ordered.forEach((el, i) => (el.z = base + i))
    }
    markDirty()
  }

  function fitView() {
    zoom = 1
    fitNonce += 1
  }

  function zoomIn() {
    zoom = Math.min(3, Math.round((zoom + 0.25) * 100) / 100)
  }

  function zoomOut() {
    zoom = Math.max(0.5, Math.round((zoom - 0.25) * 100) / 100)
  }

  function alignSelected(mode: 'left' | 'center' | 'right' | 'top' | 'middle' | 'bottom') {
    if (!template) return
    const W = template.size.widthMm
    const H = template.size.heightMm
    const targets =
      multiIds.length > 0
        ? template.elements.filter((e) => multiIds.includes(e.id))
        : selectedElement
          ? [selectedElement]
          : []
    if (targets.length === 0) return

    if (targets.length > 1) {
      const minX = Math.min(...targets.map((e) => e.x))
      const maxX = Math.max(...targets.map((e) => e.x + e.w))
      const minY = Math.min(...targets.map((e) => e.y))
      const maxY = Math.max(...targets.map((e) => e.y + e.h))
      for (const el of targets) {
        if (mode === 'left') el.x = minX
        if (mode === 'center') el.x = (minX + maxX) / 2 - el.w / 2
        if (mode === 'right') el.x = maxX - el.w
        if (mode === 'top') el.y = minY
        if (mode === 'middle') el.y = (minY + maxY) / 2 - el.h / 2
        if (mode === 'bottom') el.y = maxY - el.h
        el.x = Math.max(0, Math.min(W - el.w, el.x))
        el.y = Math.max(0, Math.min(H - el.h, el.y))
      }
    } else {
      const el = targets[0]
      if (mode === 'left') el.x = 0
      if (mode === 'center') el.x = (W - el.w) / 2
      if (mode === 'right') el.x = W - el.w
      if (mode === 'top') el.y = 0
      if (mode === 'middle') el.y = (H - el.h) / 2
      if (mode === 'bottom') el.y = H - el.h
      el.x = Math.max(0, Math.min(W - el.w, el.x))
      el.y = Math.max(0, Math.min(H - el.h, el.y))
    }
    markDirty()
  }

  function copySelected(): boolean {
    if (!template) return false
    let elements: LabelElement[] = []
    if (selectedGroup && selectedGroupMembers.length > 0) {
      elements = selectedGroupMembers
    } else if (multiIds.length > 0) {
      const ids = new Set(multiIds)
      elements = template.elements.filter((e) => ids.has(e.id))
    } else if (selectedElement) {
      elements = [selectedElement]
    }
    if (elements.length === 0) return false
    const groupIds = new Set(elements.map((e) => e.groupId).filter(Boolean) as string[])
    const groups = (template.groups ?? []).filter((g) => groupIds.has(g.id))
    elementClipboard = {
      elements: structuredClone($state.snapshot(elements)) as LabelElement[],
      groups: structuredClone($state.snapshot(groups)) as LayerGroup[],
    }
    status = `Copied ${elements.length} object${elements.length === 1 ? '' : 's'}`
    return true
  }

  function cutSelected() {
    if (copySelected()) deleteSelected()
  }

  function pasteClipboard() {
    if (!template || !elementClipboard || elementClipboard.elements.length === 0) return
    const sourceGroups = elementClipboard.groups ?? []
    const groupMap = new Map<string, string>()
    if (!template.groups) template.groups = []
    for (const group of sourceGroups) {
      const id = nextId('group')
      groupMap.set(group.id, id)
      template.groups.push({ ...group, id, name: `${group.name} copy` })
    }
    const baseZ = nextZ()
    const pasted: LabelElement[] = []
    for (const [index, source] of elementClipboard.elements.entries()) {
      const copy = structuredClone(source)
      copy.id = nextId(copy.type)
      copy.name = `${copy.name || typeLabel(copy.type)} copy`
      if (copy.groupId && groupMap.has(copy.groupId)) copy.groupId = groupMap.get(copy.groupId)
      copy.x = Math.max(0, Math.min(template.size.widthMm - copy.w, copy.x + 2))
      copy.y = Math.max(0, Math.min(template.size.heightMm - copy.h, copy.y + 2))
      copy.z = baseZ + index
      template.elements.push(copy)
      pasted.push(copy)
    }
    selectedGroupId = groupMap.size === 1 ? (Array.from(groupMap.values())[0] ?? null) : null
    selectedId = selectedGroupId ? null : (pasted[0]?.id ?? null)
    multiIds = selectedGroupId || pasted.length < 2 ? [] : pasted.map((e) => e.id)
    status = `Pasted ${pasted.length} object${pasted.length === 1 ? '' : 's'}`
    markDirty()
  }

  function duplicateSelected() {
    if (!template) return
    if (selectedGroup && selectedGroupMembers.length > 0) {
      if (!template.groups) template.groups = []
      const id = nextId('group')
      template.groups.push({ id, name: `${selectedGroup.name} copy` })
      const ids = new Set(selectedGroupMembers.map((e) => e.id))
      const sources = template.elements
        .filter((e) => ids.has(e.id))
        .map((e) => structuredClone($state.snapshot(e)) as LabelElement)
      const baseZ = nextZ()
      sources.forEach((copy, index) => {
        copy.id = nextId(copy.type)
        copy.groupId = id
        copy.name = `${copy.name || typeLabel(copy.type)} copy`
        copy.x = Math.min(template!.size.widthMm - copy.w, copy.x + 2)
        copy.y = Math.min(template!.size.heightMm - copy.h, copy.y + 2)
        copy.z = baseZ + index
        template!.elements.push(copy)
      })
      selectedGroupId = id
      selectedId = null
      markDirty()
      return
    }
    if (multiIds.length > 1) {
      const ids = new Set(multiIds)
      const copies = template.elements
        .filter((e) => ids.has(e.id))
        .map((e) => structuredClone($state.snapshot(e)) as LabelElement)
      const baseZ = nextZ()
      copies.forEach((copy, index) => {
        copy.id = nextId(copy.type)
        copy.name = `${copy.name || typeLabel(copy.type)} copy`
        copy.x = Math.min(template!.size.widthMm - copy.w, copy.x + 2)
        copy.y = Math.min(template!.size.heightMm - copy.h, copy.y + 2)
        copy.z = baseZ + index
        template!.elements.push(copy)
      })
      selectedId = copies[0]?.id ?? null
      multiIds = copies.map((c) => c.id)
      selectedGroupId = null
      markDirty()
      return
    }
    if (!selectedElement) return
    const copy = structuredClone($state.snapshot(selectedElement)) as LabelElement
    copy.id = nextId(copy.type)
    copy.name = `${copy.name || typeLabel(copy.type)} copy`
    copy.x = Math.min(template.size.widthMm - copy.w, copy.x + 2)
    copy.y = Math.min(template.size.heightMm - copy.h, copy.y + 2)
    copy.z = nextZ()
    template.elements.push(copy)
    selectedId = copy.id
    markDirty()
  }

  function iconFor(el: LabelElement) {
    if (el.type === 'text' || el.type === 'richtext') return Type
    if (el.type === 'barcode') return Barcode
    if (el.type === 'image') return ImageIcon
    if (el.type === 'table') return TableIcon
    if (el.type === 'line') return Minus
    switch (el.shape) {
      case 'roundRect':
        return SquareRoundCorner
      case 'ellipse':
        return Circle
      case 'triangle':
      case 'rightTriangle':
        return Triangle
      case 'diamond':
        return Diamond
      case 'pentagon':
        return Pentagon
      case 'hexagon':
      case 'octagon':
        return Hexagon
      case 'star':
        return Star
      case 'arrowRight':
      case 'arrowLeft':
      case 'arrowUp':
      case 'arrowDown':
        return ArrowRight
      default:
        return Square
    }
  }

  function typeLabel(type: ElementType) {
    if (type === 'text') return 'Text'
    if (type === 'richtext') return 'Rich text'
    if (type === 'barcode') return 'Barcode'
    if (type === 'rect') return 'Rectangle'
    if (type === 'ellipse') return 'Ellipse'
    if (type === 'line') return 'Line'
    if (type === 'image') return 'Image'
    if (type === 'table') return 'Table'
    return 'Object'
  }

  function selectedColorValue() {
    if (!selectedElement) return '#111827'
    const s = selectedElement.style
    return s.color || s.stroke || s.fill || '#111827'
  }

  function setSelectedColor(value: string) {
    if (!selectedElement) return
    const s = selectedElement.style
    if (selectedElement.type === 'line') s.stroke = value
    else if (selectedElement.type === 'rect' || selectedElement.type === 'ellipse') s.fill = value
    else s.color = value
    markDirty()
  }

  function setSelectedNumber(key: 'rotation', value: number) {
    if (!selectedElement || Number.isNaN(value)) return
    selectedElement[key] = value
    markDirty()
  }

  function toggleFlip(axis: 'x' | 'y') {
    if (!selectedElement) return
    if (axis === 'x') selectedElement.flipX = !selectedElement.flipX
    else selectedElement.flipY = !selectedElement.flipY
    markDirty()
  }

  function moveSelection(dx: number, dy: number) {
    if (!template) return
    const targets =
      multiIds.length > 0
        ? template.elements.filter((e) => multiIds.includes(e.id))
        : selectedGroup
          ? selectedGroupMembers
          : selectedElement
            ? [selectedElement]
            : []
    if (targets.length === 0) return
    const W = template.size.widthMm
    const H = template.size.heightMm
    const minX = Math.min(...targets.map((e) => e.x))
    const maxX = Math.max(...targets.map((e) => e.x + e.w))
    const minY = Math.min(...targets.map((e) => e.y))
    const maxY = Math.max(...targets.map((e) => e.y + e.h))
    dx = Math.max(-minX, Math.min(W - maxX, dx))
    dy = Math.max(-minY, Math.min(H - maxY, dy))
    if (dx === 0 && dy === 0) return
    for (const el of targets) {
      el.x = round1(el.x + dx)
      el.y = round1(el.y + dy)
    }
    markDirty()
  }

  // ---- Text editor (Quill-backed) ---------------------------------------

  function registerQuillFormats() {
    const Q = Quill as unknown as { import: (name: string) => any; register: (mod: any, path?: boolean) => void }
    const Font = Q.import('attributors/style/font')
    Font.whitelist = fonts.length > 0 ? fonts : ['Noto Sans']
    Q.register(Font, true)
    const Size = Q.import('attributors/style/size')
    Size.whitelist = [
      '6pt', '7pt', '8pt', '9pt', '10pt', '11pt', '12pt', '14pt',
      '16pt', '18pt', '20pt', '24pt', '28pt', '32pt', '36pt', '48pt', '72pt',
    ]
    Q.register(Size, true)
    Q.register(Q.import('attributors/style/color'), true)
    Q.register(Q.import('attributors/style/background'), true)
    quillFormatsReady = true
  }

  function quillFontList() {
    return fonts.length > 0 ? fonts : ['Noto Sans']
  }

  function initQuill(el: LabelElement) {
    const host = quillHost
    if (!host) return
    if (!quillFormatsReady) registerQuillFormats()
    // Fonts may finish loading after the first editor open; keep the
    // whitelist in sync so system fonts can be applied by name.
    const Q = Quill as unknown as { import: (name: string) => any; register: (mod: any, path?: boolean) => void }
    const Font = Q.import('attributors/style/font')
    Font.whitelist = quillFontList()
    Q.register(Font, true)

    host.innerHTML = ''
    const q = new Quill(host, { theme: 'snow', modules: { toolbar: false }, placeholder: 'Type text…' })
    quill = q
    const base = el.style
    q.root.style.fontFamily = base.fontFamily || 'Noto Sans'
    q.root.style.fontSize = `${base.fontSizePt || 10}pt`
    q.root.style.color = base.color || '#111827'
    q.root.style.lineHeight = String(textEditorLineSpacing)
    q.root.style.textAlign = textEditorAlign

    const runs = el.runs && el.runs.length > 0 ? el.runs : runsFromText(el.text ?? '', base)
    q.setContents(runsToDelta(runs) as any, 'silent')
    quillRange = null
    q.on('selection-change', (range: any) => {
      if (range) quillRange = range
      updateEditorState()
    })
    q.on('text-change', () => updateEditorState())
    if (editorMode === 'line') {
      q.root.addEventListener('keydown', (event: KeyboardEvent) => {
        if (event.key === 'Enter') {
          event.preventDefault()
          event.stopPropagation()
        }
      })
    }
    q.focus()
    q.setSelection(0, Math.max(0, q.getLength() - 1))
    updateEditorState()
  }

  function ensureQuillRange(): { index: number; length: number } | null {
    const q = quill
    if (!q) return null
    if (!q.hasFocus()) q.focus()
    let range = q.getSelection()
    if (!range && quillRange) {
      q.setSelection(quillRange.index, quillRange.length, 'silent')
      range = quillRange
    }
    if (range) quillRange = range
    return range
  }

  function updateEditorState() {
    const q = quill
    if (!q) return
    const range = q.getSelection() ?? quillRange
    if (!range) return
    const format = q.getFormat(range) as Record<string, unknown>
    editorBold = Boolean(format.bold)
    editorItalic = Boolean(format.italic)
    editorUnderline = Boolean(format.underline)
    editorStrike = Boolean(format.strike)
    editorUnordered = format.list === 'bullet'
    editorOrdered = format.list === 'ordered'
    const background = normalizeColor(format.background)
    editorHighlightActive = Boolean(background)
    if (background) {
      editorHighlightColor = background
      textEditorHighlight = background
    }
    const color = normalizeColor(format.color)
    if (color) textEditorColor = color
    const family = typeof format.font === 'string' ? format.font.replace(/^["']|["']$/g, '') : ''
    if (family) textEditorFamily = family
    const size = typeof format.size === 'string' ? Number.parseFloat(format.size) : Number.NaN
    if (Number.isFinite(size) && size > 0) textEditorSize = Math.round(size * 10) / 10
  }

  function toggleQuill(format: string) {
    const q = quill
    if (!q) return
    const range = ensureQuillRange()
    if (!range) return
    const current = q.getFormat(range)[format]
    q.format(format, !current, 'user')
    updateEditorState()
  }

  function formatQuillInline(name: string, value: string | false) {
    const q = quill
    if (!q) return
    const range = ensureQuillRange()
    if (!range) return
    if (range.length === 0) {
      // With no selection, a font/size/colour choice applies to the whole
      // object instead of silently changing only future typing.
      q.formatText(0, Math.max(0, q.getLength() - 1), name, value, 'user')
    } else {
      q.format(name, value, 'user')
    }
    updateEditorState()
  }

  function toggleEditorBold() {
    toggleQuill('bold')
  }

  function toggleEditorItalic() {
    toggleQuill('italic')
  }

  function toggleEditorUnderline() {
    toggleQuill('underline')
  }

  function toggleEditorStrike() {
    toggleQuill('strike')
  }

  function highlightEditorSelection(color: string) {
    const active = editorHighlightActive && editorHighlightColor.toLowerCase() === color.toLowerCase()
    textEditorHighlight = color
    formatQuillInline('background', active ? false : color)
    editorHighlightActive = !active
    editorHighlightColor = active ? '' : color
  }

  function clearEditorFormatting() {
    const q = quill
    if (!q) return
    const range = ensureQuillRange()
    if (!range) return
    const index = range.length === 0 ? 0 : range.index
    const length = range.length === 0 ? Math.max(0, q.getLength() - 1) : range.length
    q.removeFormat(index, length, 'user')
    updateEditorState()
  }

  function wheelAdjust(
    event: WheelEvent,
    current: number,
    min: number,
    max: number,
    step: number,
    apply: (value: number) => void,
  ) {
    event.preventDefault()
    const direction = event.deltaY < 0 ? 1 : -1
    const next = Math.min(max, Math.max(min, Math.round((current + direction * step) * 10) / 10))
    apply(next)
  }

  function adjustEditorFontSize(delta: number) {
    textEditorSize = Math.max(4, Math.round((textEditorSize + delta) * 10) / 10)
    formatQuillInline('size', `${textEditorSize}pt`)
  }

  function toggleEditorScript(kind: 'sub' | 'super') {
    const q = quill
    if (!q) return
    const range = ensureQuillRange()
    if (!range) return
    const current = q.getFormat(range).script
    q.format('script', current === kind ? false : kind, 'user')
    updateEditorState()
  }

  function insertEditorField(field: string) {
    const q = quill
    if (!q || !field) return
    const range = ensureQuillRange()
    const index = range?.index ?? q.getLength()
    const previous = index > 0 ? q.getText(index - 1, 1) : ''
    const separator = !range?.length && index > 0 && !/\s/.test(previous) ? ' ' : ''
    const token = `${separator}{{${field}}}`
    if (range && range.length > 0) q.deleteText(range.index, range.length, 'user')
    q.insertText(index, token, 'user')
    q.setSelection(index + token.length, 0, 'user')
    q.focus()
    updateEditorState()
  }

  function toggleEditorList(kind: 'bullet' | 'number') {
    const q = quill
    if (!q) return
    const range = ensureQuillRange()
    if (!range) return
    const value = kind === 'bullet' ? 'bullet' : 'ordered'
    const current = q.getFormat(range).list
    q.format('list', current === value ? false : value, 'user')
    updateEditorState()
  }

  function setEditorAlign(align: 'left' | 'center' | 'right') {
    textEditorAlign = align
    if (quill) quill.root.style.textAlign = align
  }

  function setEditorLineSpacing(value: number) {
    textEditorLineSpacing = value
    if (quill) quill.root.style.lineHeight = String(value)
  }

  function openTextEditor(id: string) {
    const el = template?.elements.find(
      (element) => element.id === id && (element.type === 'text' || element.type === 'richtext'),
    )
    if (!el) return
    textEditorId = id
    const legacyMultiline =
      (el.text ?? '').includes('\n') || (el.runs ?? []).some((run) => run.text.includes('\n'))
    editorMode = el.type === 'richtext' || legacyMultiline ? 'rich' : 'line'
    textEditorAlign = (el.style.align ?? 'left') as 'left' | 'center' | 'right'
    textEditorFamily = el.style.fontFamily || el.runs?.[0]?.fontFamily || 'Noto Sans'
    textEditorSize = el.style.fontSizePt || el.runs?.[0]?.fontSizePt || 10
    textEditorColor = el.style.color || el.runs?.[0]?.color || '#111827'
    textEditorHighlight = el.style.highlight || '#fef08a'
    textEditorLineSpacing = el.style.lineSpacing || 1
    editorBold = Boolean(el.style.bold)
    editorItalic = Boolean(el.style.italic)
    editorUnderline = Boolean(el.style.underline)
    editorStrike = Boolean(el.style.strikethrough)
    editorUnordered = false
    editorOrdered = false
    editorHighlightActive = Boolean(el.style.highlight)
    editorHighlightColor = el.style.highlight || ''
    quillRange = null
    textEditorOpen = true
    void tick().then(() => initQuill(el))
  }

  function closeTextEditor() {
    quill = null
    quillRange = null
    textEditorOpen = false
    textEditorId = null
  }

  function currentEditorElement(): LabelElement | null {
    return template?.elements.find((element) => element.id === textEditorId) ?? null
  }

  async function applyTextEditor() {
    const el = currentEditorElement()
    if (!el) return
    if (quill) {
      const content = deltaToRuns(quill.getContents() as any)
      if (editorMode === 'rich') {
        el.runs = content.runs
        el.text = content.text
        el.style.align = textEditorAlign
        el.style.lineSpacing = textEditorLineSpacing
      } else {
        el.text = content.text.replace(/\n+/g, ' ').trim()
        el.runs = []
        el.style.fontFamily = textEditorFamily
        el.style.fontSizePt = textEditorSize
        el.style.color = textEditorColor
        el.style.bold = editorBold
        el.style.italic = editorItalic
        el.style.underline = editorUnderline
        el.style.strikethrough = editorStrike
        el.style.align = textEditorAlign
        el.style.highlight = editorHighlightActive ? editorHighlightColor : ''
      }
    }
    await tick()
    closeTextEditor()
    await tick()
    markDirty()
    status = 'Text updated'
    // Safety net: render once more after the reactive graph settles.
    setTimeout(() => {
      void renderNow()
    }, 250)
  }

  function openTableEditor(id: string) {
    const el = template?.elements.find((e) => e.id === id && e.type === 'table')
    if (!el || !el.table) return
    tableEditorId = id
    tableDraft = structuredClone($state.snapshot(el)) as LabelElement
    tableFocus = null
    tableEditorOpen = true
  }

  function closeTableEditor() {
    tableEditorOpen = false
    tableEditorId = null
    tableDraft = null
    tableFocus = null
  }

  function insertTableField(field: string) {
    const table = tableDraft?.table
    if (!table || !tableFocus || !field) return
    const cell = table.rows[tableFocus.row]?.cells[tableFocus.col]
    if (!cell) return
    const current = cell.text ?? ''
    const separator = current && !/\s$/.test(current) ? ' ' : ''
    cell.text = `${current}${separator}{{${field}}}`
    cell.binding = undefined
  }

  function syncTableSize() {
    const table = tableDraft?.table
    if (!tableDraft || !table) return
    tableDraft.w = table.columns.reduce((sum, value) => sum + value, 0)
    tableDraft.h = table.rows.reduce((sum, row) => sum + row.heightMm, 0)
  }

  function addTableRow() {
    const table = tableDraft?.table
    if (!table) return
    table.rows.push({
      heightMm: 10,
      cells: Array.from({ length: table.columns.length }, () => ({ text: '' })),
    })
    syncTableSize()
  }

  function removeTableRow() {
    const table = tableDraft?.table
    if (!table || table.rows.length <= 1) return
    table.rows.pop()
    syncTableSize()
  }

  function addTableColumn() {
    const table = tableDraft?.table
    if (!table) return
    table.columns.push(20)
    for (const row of table.rows) row.cells.push({ text: '' })
    syncTableSize()
  }

  function removeTableColumn() {
    const table = tableDraft?.table
    if (!table || table.columns.length <= 1) return
    table.columns.pop()
    for (const row of table.rows) row.cells.pop()
    syncTableSize()
  }

  function setTableDefaultAlign(
    kind: 'header' | 'data',
    axis: 'horizontal' | 'vertical',
    value: string,
  ) {
    const table = tableDraft?.table
    if (!table) return
    const next = value || undefined
    if (kind === 'header') {
      if (axis === 'horizontal') table.headerAlign = next as typeof table.headerAlign
      else table.headerVerticalAlign = next as typeof table.headerVerticalAlign
    } else {
      if (axis === 'horizontal') table.dataAlign = next as typeof table.dataAlign
      else table.dataVerticalAlign = next as typeof table.dataVerticalAlign
    }
  }

  function setTableCellAlign(axis: 'horizontal' | 'vertical', value: string) {
    if (!focusedTableCell) return
    const next = value || undefined
    if (axis === 'horizontal') focusedTableCell.align = next as TableCell['align']
    else focusedTableCell.verticalAlign = next as TableCell['verticalAlign']
  }

  function tableAlignValue(kind: TableAlignKind, axis: 'horizontal' | 'vertical'): string {
    if (kind === 'cell') {
      return axis === 'horizontal' ? (focusedTableCell?.align ?? '') : (focusedTableCell?.verticalAlign ?? '')
    }
    const table = tableDraft?.table
    if (!table) return ''
    if (kind === 'header') {
      return axis === 'horizontal' ? (table.headerAlign ?? '') : (table.headerVerticalAlign ?? '')
    }
    return axis === 'horizontal' ? (table.dataAlign ?? '') : (table.dataVerticalAlign ?? '')
  }

  function setTableAlign(kind: TableAlignKind, axis: 'horizontal' | 'vertical', value: string) {
    if (kind === 'cell') {
      setTableCellAlign(axis, value)
      return
    }
    setTableDefaultAlign(kind, axis, value)
  }

  function applyCellAlignToAll() {
    const table = tableDraft?.table
    if (!table || !focusedTableCell) return
    for (const row of table.rows) {
      for (const cell of row.cells) {
        cell.align = focusedTableCell.align
        cell.verticalAlign = focusedTableCell.verticalAlign
      }
    }
  }

  function tableCellText(cell: TableCell): string {
    if (cell.runs?.length) return cell.runs.map((run) => run.text).join('')
    return cell.text ?? ''
  }

  function wrapTextLines(ctx: CanvasRenderingContext2D, text: string, maxWidth: number): number {
    let lines = 0
    for (const paragraph of text.split('\n')) {
      const words = paragraph.trim().split(/\s+/).filter(Boolean)
      if (words.length === 0) {
        lines++
        continue
      }
      let current = ''
      let count = 1
      for (const word of words) {
        const next = current ? `${current} ${word}` : word
        if (ctx.measureText(next).width <= maxWidth || !current) {
          current = next
        } else {
          count++
          current = word
        }
      }
      lines += count
    }
    return Math.max(1, lines)
  }

  function fitTableRows() {
    const table = tableDraft?.table
    if (!table) return
    const canvas = document.createElement('canvas')
    const ctx = canvas.getContext('2d')
    if (!ctx) return
    const mmToPx = 96 / 25.4
    const ptToPx = 96 / 72
    const padValue = table.cellPaddingMm ?? 1
    const pad = padValue > 0 ? padValue : 1
    table.rows.forEach((row, ri) => {
      let height = 3
      for (let ci = 0; ci < table.columns.length; ci++) {
        const cell = row.cells[ci]
        if (!cell) continue
        const text = tableCellText(cell).trim()
        if (!text) continue
        const header = ri < (table.headerRows ?? 0)
        const sizePt = cell.fontSizePt ?? tableDraft?.style.fontSizePt ?? 8
        const family = cell.fontFamily ?? tableDraft?.style.fontFamily ?? 'Noto Sans'
        ctx.font = `${cell.bold || header ? '600 ' : ''}${sizePt * ptToPx}px "${family}", sans-serif`
        const contentMm = Math.max(1, table.columns[ci] - 2 * pad)
        const lines = wrapTextLines(ctx, text, contentMm * mmToPx)
        const textH = lines * sizePt * ptToPx * 1.28
        const total = textH / mmToPx + 2 * pad + 0.4
        height = Math.max(height, total)
      }
      row.heightMm = Math.ceil(height * 10) / 10
    })
    syncTableSize()
  }

  function setTableCellFont(family: string) {
    if (!focusedTableCell) return
    focusedTableCell.fontFamily = family || undefined
  }

  function setTableCellFontSize(size: number) {
    if (!focusedTableCell || !Number.isFinite(size)) return
    focusedTableCell.fontSizePt = Math.max(4, Math.round(size * 10) / 10)
  }

  function adjustTableCellFont(delta: number) {
    const current =
      focusedTableCell?.fontSizePt ??
      tableDraft?.style.fontSizePt ??
      8
    setTableCellFontSize(current + delta)
  }

  function applyCellFontToAll() {
    const table = tableDraft?.table
    if (!table || !focusedTableCell) return
    for (const row of table.rows) {
      for (const cell of row.cells) {
        cell.fontFamily = focusedTableCell.fontFamily
        cell.fontSizePt = focusedTableCell.fontSizePt
      }
    }
  }

  function tableCellTextAlign(rowIndex: number, cell: TableCell): string {
    const table = tableDraft?.table
    if (!table) return 'left'
    const header = rowIndex < (table.headerRows ?? 0)
    return (
      cell.align ||
      (header ? table.headerAlign : table.dataAlign) ||
      tableDraft?.style.align ||
      'left'
    )
  }

  async function applyTableEditor() {
    const el = template?.elements.find((e) => e.id === tableEditorId && e.type === 'table')
    if (!el || !tableDraft?.table) return
    el.table = structuredClone($state.snapshot(tableDraft.table)) as TableSpec
    el.w = tableDraft.w
    el.h = tableDraft.h
    closeTableEditor()
    markDirty()
    status = 'Table updated'
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === 'F1') {
      event.preventDefault()
      helpOpen = true
      return
    }
    // While the rich-text editor is open, let the editor own editing
    // shortcuts (select-all, undo, arrows, delete, ...); only Escape is
    // handled by the dialog.
    if (textEditorOpen && event.key !== 'Escape') return
    const target = event.target as HTMLElement | null
    const inTextField = Boolean(
      target && (['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName) || target.isContentEditable),
    )
    const meta = event.ctrlKey || event.metaKey
    if (!meta && !inTextField && !helpOpen && event.key.toLowerCase() === 'v') {
      activeTool = 'select'
      return
    }
    if (!meta && !inTextField && !helpOpen && event.key.toLowerCase() === 'h') {
      activeTool = 'hand'
      return
    }
    if (meta && event.key.toLowerCase() === 's' && event.shiftKey) {
      event.preventDefault()
      void saveAs()
      return
    }
    if (meta && event.key.toLowerCase() === 's') {
      event.preventDefault()
      void save()
    }
    if (meta && event.key.toLowerCase() === 'n') {
      event.preventDefault()
      requestNew()
      return
    }
    if (meta && event.key.toLowerCase() === 'o') {
      event.preventDefault()
      void requestOpen()
    }
    if (meta && event.key.toLowerCase() === 'p' && !inTextField) {
      event.preventDefault()
      startPrintDialog()
      return
    }
    if (meta && event.key.toLowerCase() === 'i' && !inTextField) {
      event.preventDefault()
      openDocumentInfo()
      return
    }
    if (pagePreviewOpen && (event.key === 'ArrowLeft' || event.key === 'ArrowRight')) {
      event.preventDefault()
      stepPagePreview(event.key === 'ArrowLeft' ? -1 : 1)
      return
    }
    if (meta && event.key.toLowerCase() === 'c' && !inTextField) {
      event.preventDefault()
      copySelected()
      return
    }
    if (meta && event.key.toLowerCase() === 'x' && !inTextField) {
      event.preventDefault()
      cutSelected()
      return
    }
    if (meta && event.key.toLowerCase() === 'v' && !inTextField) {
      event.preventDefault()
      pasteClipboard()
      return
    }
    if (meta && event.key.toLowerCase() === 'd' && !inTextField) {
      event.preventDefault()
      duplicateSelected()
      return
    }
    if (meta && event.key.toLowerCase() === 'a' && !inTextField && template) {
      event.preventDefault()
      selectedGroupId = null
      selectedId = null
      multiIds = template.elements.filter((e) => !e.hidden).map((e) => e.id)
      return
    }
    const arrows: Record<string, [number, number]> = {
      ArrowLeft: [-1, 0],
      ArrowRight: [1, 0],
      ArrowUp: [0, -1],
      ArrowDown: [0, 1],
    }
    if (arrows[event.key] && !inTextField) {
      event.preventDefault()
      const step = event.shiftKey ? 5 : 1
      const [dx, dy] = arrows[event.key]
      moveSelection(dx * step, dy * step)
      return
    }
    if (meta && event.key.toLowerCase() === 'z' && !inTextField) {
      event.preventDefault()
      if (event.shiftKey) redo()
      else undo()
    }
    if (meta && event.key.toLowerCase() === 'y' && !inTextField) {
      event.preventDefault()
      redo()
    }
    if (helpOpen && meta && event.key === '0') {
      event.preventDefault()
      helpZoomReset()
      return
    }
    if (helpOpen && meta && (event.key === '+' || event.key === '=')) {
      event.preventDefault()
      helpZoomIn()
      return
    }
    if (helpOpen && meta && event.key === '-') {
      event.preventDefault()
      helpZoomOut()
      return
    }
    if (meta && event.key === '0') {
      event.preventDefault()
      fitView()
    }
    if (meta && (event.key === '+' || event.key === '=')) {
      event.preventDefault()
      zoomIn()
    }
    if (meta && event.key === '-') {
      event.preventDefault()
      zoomOut()
    }
    if (event.key === 'Escape') {
      if (textEditorOpen) {
        closeTextEditor()
        return
      }
      if (tableEditorOpen) {
        closeTableEditor()
        return
      }
      if (helpOpen) {
        helpOpen = false
        return
      }
      if (codeImportOpen) {
        closeCodeImport()
        return
      }
      if (closeConfirmOpen) {
        closeConfirmOpen = false
        return
      }
      if (newConfirmOpen) {
        newConfirmOpen = false
        return
      }
      if (documentInfoOpen) {
        documentInfoOpen = false
        return
      }
      if (settingsOpen) {
        settingsOpen = false
        return
      }
      if (printerSettingsOpen) {
        printerSettingsOpen = false
        return
      }
      if (connectorsOpen) {
        connectorsOpen = false
        return
      }
      if (pagePreviewOpen) {
        pagePreviewOpen = false
        return
      }
      if (printOpen) {
        printOpen = false
        return
      }
      selectedId = null
      selectedGroupId = null
      multiIds = []
    }
    if ((event.key === 'Delete' || event.key === 'Backspace') && (selectedId || selectedGroupId || multiIds.length > 0)) {
      if (target && ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName)) return
      deleteSelected()
    }
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="app">
  <div class="toolbar" role="toolbar" aria-label="Main toolbar">
    <div class="toolbar-row primary-row">
      <div class="tb-group">
        <button class="tb-btn" title="New blank label" onclick={requestNew}>
          <FilePlus2 size={16} />
          <span>New</span>
        </button>
        <button class="tb-btn" title="Open .sld template (Ctrl+O)" onclick={requestOpen}>
          <FolderOpen size={16} />
          <span>Open</span>
        </button>
        <button class="tb-btn" title="Save (Ctrl+S)" onclick={save} disabled={saving || !template}>
          <Save size={16} />
          <span>{saving ? 'Saving…' : 'Save'}</span>
        </button>
        <button class="tb-btn" title="Save As (Ctrl+Shift+S)" onclick={saveAs} disabled={saving || !template}>
          <SaveAll size={16} />
          <span>Save As</span>
        </button>
        <button class="tb-btn" title="Import ZPL / EPL / TSPL printer code" onclick={openCodeImport}>
          <FileCode2 size={16} />
          <span>Import code</span>
        </button>
        <button class="tb-btn" title="Export image or PDF" onclick={openExportDialog}>
          <FileDown size={16} />
          <span>Export</span>
        </button>
        <button class="tb-btn" title="Preview media page" onclick={openPagePreview} disabled={!template}>
          <Eye size={16} />
          <span>Preview</span>
        </button>
        <button
          class="tb-btn primary"
          title="Print label (Ctrl+P)"
          onclick={startPrintDialog}
        >
          <Printer size={16} />
          <span>Print</span>
        </button>
      </div>

      <div class="tb-sep"></div>

      <div class="tb-group">
        <button class="tb-btn icon-only" title="Undo (Ctrl+Z)" onclick={undo} disabled={historyIndex <= 0}>
          <Undo2 size={16} />
        </button>
        <button class="tb-btn icon-only" title="Redo (Ctrl+Shift+Z)" onclick={redo} disabled={historyIndex >= history.length - 1}>
          <Redo2 size={16} />
        </button>
        <button class="tb-btn icon-only" title="Copy (Ctrl+C)" onclick={copySelected} disabled={!selectedElement && multiIds.length === 0 && !selectedGroupId}>
          <Copy size={16} />
        </button>
        <button class="tb-btn icon-only" title="Cut (Ctrl+X)" onclick={cutSelected} disabled={!selectedElement && multiIds.length === 0 && !selectedGroupId}>
          <Scissors size={16} />
        </button>
        <button class="tb-btn icon-only" title="Paste (Ctrl+V)" onclick={pasteClipboard} disabled={!elementClipboard}>
          <ClipboardPaste size={16} />
        </button>
        <button class="tb-btn icon-only" title="Duplicate selected (Ctrl+D)" onclick={duplicateSelected} disabled={!selectedElement && multiIds.length === 0 && !selectedGroupId}>
          <CopyPlus size={16} />
        </button>
        <button class="tb-btn icon-only" title="Delete selected" onclick={deleteSelected} disabled={!selectedElement}>
          <Trash2 size={16} />
        </button>
      </div>

      <div class="tb-sep"></div>

      <div class="tb-group">
        <button class="tb-btn" title="Data sources" onclick={openData}>
          <Database size={16} />
          <span>Data</span>
        </button>
        <button class="tb-btn" title="Automations" onclick={openConnectors}>
          <Workflow size={16} />
          <span>Automations</span>
        </button>
      </div>

      <div class="tb-sep"></div>

      <div class="tb-group">
        <button
          class:active={leftDockOpen}
          class="tb-btn icon-only"
          title="Toggle left panel"
          aria-pressed={leftDockOpen}
          onclick={() => (leftDockOpen = !leftDockOpen)}
        >
          <PanelLeft size={16} />
        </button>
        <button
          class:active={rightDockOpen}
          class="tb-btn icon-only"
          title="Toggle right panel"
          aria-pressed={rightDockOpen}
          onclick={() => (rightDockOpen = !rightDockOpen)}
        >
          <PanelRight size={16} />
        </button>
      </div>

      <div class="tb-spacer"></div>

      <div class="tb-group">
        <button class="tb-btn icon-only" title="Template library" onclick={openTemplateLibrary}>
          <Grid3X3 size={16} />
        </button>
        <button class="tb-btn icon-only" title="App settings" onclick={openSettings}>
          <Settings size={16} />
        </button>
        <button class="tb-btn icon-only" title="Printer settings" onclick={openPrinterSettings}>
          <Printer size={16} />
        </button>
      </div>
    </div>

    <div class="toolbar-row context-row">
      <div
        class="context-label"
        title={selectedGroup
          ? 'Tools for the selected group'
          : selectedElement
            ? 'Tools for the selected object'
            : 'Canvas view tools'}
      >
        {#if selectedGroup}
          <Folder size={14} />
          <strong>{selectedGroup.name}</strong>
          <span>{selectedGroupMembers.length} objects</span>
        {:else if multiIds.length > 1}
          <GroupIcon size={14} />
          <strong>{multiIds.length} objects</strong>
          <span>multi-selection</span>
        {:else if selectedElement}
          {#if selectedElement.type === 'text' || selectedElement.type === 'richtext'}
            <Type size={14} />
          {:else if selectedElement.type === 'barcode'}
            <Barcode size={14} />
          {:else if selectedElement.type === 'image'}
            <ImageIcon size={14} />
          {:else}
            <Square size={14} />
          {/if}
          <strong>{typeLabel(selectedElement.type)}</strong>
          <span>{selectedElement.name || selectedElement.id}</span>
        {:else}
          <Layers size={14} />
          <strong>Canvas</strong>
          <span>view &amp; layout</span>
        {/if}
      </div>

      <div class="tb-sep"></div>

      {#if selectedGroup}
        <label class="tb-inline" title="Group name">
          <input
            class="tb-name"
            value={selectedGroup.name}
            oninput={(e) => {
              if (!selectedGroup) return
              selectedGroup.name = e.currentTarget.value
              markDirty()
            }}
          />
        </label>
        <button class="tb-btn" title="Ungroup objects" onclick={ungroupSelected}>
          <Ungroup size={15} />
          <span>Ungroup</span>
        </button>

        <div class="tb-sep"></div>

        <div class="tb-group" role="group" aria-label="Align group to label">
          <button class="tb-btn icon-only" title="Align group left" onclick={() => alignSelectedGroup('left')}>
            <AlignStartVertical size={16} />
          </button>
          <button class="tb-btn icon-only" title="Align group horizontal centre" onclick={() => alignSelectedGroup('center')}>
            <AlignCenterVertical size={16} />
          </button>
          <button class="tb-btn icon-only" title="Align group right" onclick={() => alignSelectedGroup('right')}>
            <AlignEndVertical size={16} />
          </button>
          <button class="tb-btn icon-only" title="Align group top" onclick={() => alignSelectedGroup('top')}>
            <AlignStartHorizontal size={16} />
          </button>
          <button class="tb-btn icon-only" title="Align group vertical centre" onclick={() => alignSelectedGroup('middle')}>
            <AlignCenterHorizontal size={16} />
          </button>
          <button class="tb-btn icon-only" title="Align group bottom" onclick={() => alignSelectedGroup('bottom')}>
            <AlignEndHorizontal size={16} />
          </button>
        </div>

        <div class="tb-sep"></div>

        <div class="tb-group">
          <button class="tb-btn icon-only" title="Send group to back" onclick={() => moveGroupLayer(false)}>
            <ArrowDown size={16} />
          </button>
          <button class="tb-btn icon-only" title="Bring group to front" onclick={() => moveGroupLayer(true)}>
            <ArrowUp size={16} />
          </button>
          <button
            class="tb-btn icon-only"
            title={selectedGroup.locked ? 'Unlock group' : 'Lock group'}
            onclick={() => toggleGroupLocked(selectedGroup!)}
          >
            {#if selectedGroup.locked}<Lock size={16} />{:else}<Unlock size={16} />{/if}
          </button>
          <button
            class="tb-btn icon-only"
            title={selectedGroup.hidden ? 'Show group' : 'Hide group'}
            onclick={() => toggleGroupHidden(selectedGroup!)}
          >
            {#if selectedGroup.hidden}<EyeOff size={16} />{:else}<Eye size={16} />{/if}
          </button>
          <button class="tb-btn icon-only danger" title="Delete group and objects" onclick={deleteSelected}>
            <Trash2 size={16} />
          </button>
        </div>
      {:else if multiIds.length > 1}
        <div class="tb-group" role="group" aria-label="Align selection">
          <button class="tb-btn icon-only" title="Align selection left" onclick={() => alignSelected('left')}>
            <AlignStartVertical size={16} />
          </button>
          <button class="tb-btn icon-only" title="Align selection horizontal centre" onclick={() => alignSelected('center')}>
            <AlignCenterVertical size={16} />
          </button>
          <button class="tb-btn icon-only" title="Align selection right" onclick={() => alignSelected('right')}>
            <AlignEndVertical size={16} />
          </button>
          <button class="tb-btn icon-only" title="Align selection top" onclick={() => alignSelected('top')}>
            <AlignStartHorizontal size={16} />
          </button>
          <button class="tb-btn icon-only" title="Align selection vertical centre" onclick={() => alignSelected('middle')}>
            <AlignCenterHorizontal size={16} />
          </button>
          <button class="tb-btn icon-only" title="Align selection bottom" onclick={() => alignSelected('bottom')}>
            <AlignEndHorizontal size={16} />
          </button>
        </div>
        <div class="tb-sep"></div>
        <button class="tb-btn" title="Group selected objects" onclick={groupPicked}>
          <GroupIcon size={15} />
          <span>Group</span>
        </button>
        <button class="tb-btn" title="Duplicate selection" onclick={duplicateSelected}>
          <CopyPlus size={15} />
          <span>Duplicate</span>
        </button>
        <button class="tb-btn danger" title="Delete selection" onclick={deleteSelected}>
          <Trash2 size={15} />
          <span>Delete</span>
        </button>
      {:else if selectedElement}
        {#if selectedElement.type === 'table'}
          <button class="tb-btn" title="Edit table cells" onclick={() => openTableEditor(selectedElement!.id)}>
            <TableIcon size={15} />
            <span>Edit table</span>
          </button>
          <div class="tb-sep"></div>
        {/if}
        {#if selectedElement.type === 'text' || selectedElement.type === 'richtext'}
          <button class="tb-btn icon-only" title={selectedElement.type === 'richtext' ? 'Edit rich text' : 'Edit text'} onclick={() => openTextEditor(selectedElement!.id)}>
            <TextCursorInput size={15} />
          </button>
          <label class="tb-inline" title="Font family">
            <select
              class="tb-select tb-font"
              value={selectedElement.style.fontFamily ?? 'Noto Sans'}
              onchange={(e) => {
                selectedElement!.style.fontFamily = e.currentTarget.value
                markDirty()
              }}
            >
              {#each fonts as font}
                <option value={font}>{font}</option>
              {/each}
            </select>
          </label>
          <label class="tb-inline" title="Font size (pt)">
            <span class="tb-inline-label">Pt</span>
            <input
              class="tb-number"
              type="number"
              min="4"
              step="0.5"
              value={selectedElement.style.fontSizePt ?? 10}
              oninput={(e) => {
                selectedElement!.style.fontSizePt = Number(e.currentTarget.value)
                markDirty()
              }}
            />
          </label>
          <button
            class="tb-btn icon-only"
            class:active={selectedElement.style.bold}
            title="Bold"
            onclick={() => {
              selectedElement!.style.bold = !selectedElement!.style.bold
              markDirty()
            }}
          >
            <span class="bold-glyph">B</span>
          </button>
          <div class="tb-group" role="group" aria-label="Text alignment">
            {#each ['left', 'center', 'right'] as align (align)}
              <button
                class="tb-btn icon-only"
                class:active={selectedElement.style.align === align}
                title={`Text align ${align}`}
                onclick={() => {
                  selectedElement!.style.align = align as 'left' | 'center' | 'right'
                  markDirty()
                }}
              >
                <span class="align-glyph">{align === 'left' ? 'L' : align === 'center' ? 'C' : 'R'}</span>
              </button>
            {/each}
          </div>
          <button
            class="tb-btn icon-only"
            class:active={selectedElement.style.subscript}
            title="Subscript"
            onclick={() => {
              selectedElement!.style.subscript = !selectedElement!.style.subscript
              if (selectedElement!.style.subscript) selectedElement!.style.superscript = false
              markDirty()
            }}
          >
            <Subscript size={15} />
          </button>
          <button
            class="tb-btn icon-only"
            class:active={selectedElement.style.superscript}
            title="Superscript"
            onclick={() => {
              selectedElement!.style.superscript = !selectedElement!.style.superscript
              if (selectedElement!.style.superscript) selectedElement!.style.subscript = false
              markDirty()
            }}
          >
            <Superscript size={15} />
          </button>
          <div class="tb-sep"></div>
        {/if}

        <label class="tb-inline" title="Colour">
          <input
            class="tb-color"
            type="color"
            value={selectedColorValue()}
            oninput={(e) => setSelectedColor(e.currentTarget.value)}
          />
        </label>

        <label class="tb-inline" title="Rotation (degrees)">
          <RotateCw size={13} />
          <input
            class="tb-number"
            type="number"
            step="1"
            value={selectedElement.rotation ?? 0}
            oninput={(e) => setSelectedNumber('rotation', Number(e.currentTarget.value))}
          />
          <span class="tb-inline-label">°</span>
        </label>

        <button
          class="tb-btn icon-only"
          class:active={selectedElement.flipX}
          title="Flip horizontal"
          onclick={() => toggleFlip('x')}
        >
          <ArrowLeftRight size={16} />
        </button>
        <button
          class="tb-btn icon-only"
          class:active={selectedElement.flipY}
          title="Flip vertical"
          onclick={() => toggleFlip('y')}
        >
          <ArrowUpDown size={16} />
        </button>

        {#if selectedElement.type === 'barcode'}
          <button
            class="tb-btn"
            class:active={selectedElement.barcode?.showText}
            title="Show human-readable text"
            onclick={() => {
              if (!selectedElement?.barcode) return
              selectedElement.barcode.showText = !selectedElement.barcode.showText
              markDirty()
            }}
          >
            <span class="align-glyph">T</span>
            <span>Text</span>
          </button>
        {/if}

        {#if selectedElement.type === 'image'}
          <button class="tb-btn" title="Replace image" onclick={replaceSelectedImage}>
            <ImageIcon size={15} />
            <span>Replace</span>
          </button>
          <label class="tb-inline" title="Image fit">
            <select
              class="tb-select"
              value={selectedElement.style.imageFit ?? 'contain'}
              onchange={(e) => {
                selectedElement!.style.imageFit = e.currentTarget.value as 'contain' | 'cover' | 'stretch'
                markDirty()
              }}
            >
              <option value="contain">Contain</option>
              <option value="cover">Cover</option>
              <option value="stretch">Stretch</option>
            </select>
          </label>
        {/if}

        <div class="tb-sep"></div>

        <div class="tb-group" role="group" aria-label="Align to label">
          <button class="tb-btn icon-only" title="Align left" onclick={() => alignSelected('left')}>
            <AlignStartVertical size={16} />
          </button>
          <button class="tb-btn icon-only" title="Align horizontal centre" onclick={() => alignSelected('center')}>
            <AlignCenterVertical size={16} />
          </button>
          <button class="tb-btn icon-only" title="Align right" onclick={() => alignSelected('right')}>
            <AlignEndVertical size={16} />
          </button>
          <button class="tb-btn icon-only" title="Align top" onclick={() => alignSelected('top')}>
            <AlignStartHorizontal size={16} />
          </button>
          <button class="tb-btn icon-only" title="Align vertical centre" onclick={() => alignSelected('middle')}>
            <AlignCenterHorizontal size={16} />
          </button>
          <button class="tb-btn icon-only" title="Align bottom" onclick={() => alignSelected('bottom')}>
            <AlignEndHorizontal size={16} />
          </button>
        </div>

        <div class="tb-sep"></div>

        <div class="tb-group">
          <button class="tb-btn icon-only" title="Send backward" onclick={() => moveLayer(-1)}>
            <ArrowDown size={16} />
          </button>
          <button class="tb-btn icon-only" title="Bring forward" onclick={() => moveLayer(1)}>
            <ArrowUp size={16} />
          </button>
          <button
            class="tb-btn icon-only"
            title={selectedElement.locked ? 'Unlock' : 'Lock'}
            onclick={() => toggleLocked(selectedElement!)}
          >
            {#if selectedElement.locked}<Lock size={16} />{:else}<Unlock size={16} />{/if}
          </button>
          <button
            class="tb-btn icon-only"
            title={selectedElement.hidden ? 'Show' : 'Hide'}
            onclick={() => toggleHidden(selectedElement!)}
          >
            {#if selectedElement.hidden}<EyeOff size={16} />{:else}<Eye size={16} />{/if}
          </button>
        </div>
      {:else}
        <div class="tb-group">
          <button
            class:active={showRulers}
            class="tb-btn"
            title="Toggle rulers"
            aria-pressed={showRulers}
            onclick={() => (showRulers = !showRulers)}
          >
            <Ruler size={16} />
            <span>Rulers</span>
          </button>
          <button
            class:active={showGrid}
            class="tb-btn"
            title="Toggle grid"
            aria-pressed={showGrid}
            onclick={() => (showGrid = !showGrid)}
          >
            <Grid3X3 size={16} />
            <span>Grid</span>
          </button>
          <button
            class:active={showSnap}
            class="tb-btn"
            title="Snap to grid, object edges and label centre"
            aria-pressed={showSnap}
            onclick={() => (showSnap = !showSnap)}
          >
            <Magnet size={16} />
            <span>Snap</span>
          </button>
        </div>

        <div class="tb-sep"></div>

        <div class="tb-group">
          <button
            class="tb-btn icon-only"
            class:active={activeTool === 'select'}
            title="Select tool (V)"
            aria-pressed={activeTool === 'select'}
            onclick={() => (activeTool = 'select')}
          >
            <MousePointer2 size={16} />
          </button>
          <button
            class="tb-btn icon-only"
            class:active={activeTool === 'hand'}
            title="Hand tool (H) · middle-drag pans in any tool"
            aria-pressed={activeTool === 'hand'}
            onclick={() => (activeTool = 'hand')}
          >
            <Hand size={16} />
          </button>
        </div>

        <div class="tb-sep"></div>

        <div class="tb-group">
          <button class="tb-btn icon-only" title="Zoom out (Ctrl+-)" onclick={zoomOut}>
            <ZoomOut size={16} />
          </button>
          <span class="zoom-label" title="Zoom relative to fit">{Math.round(zoom * 100)}%</span>
          <button class="tb-btn icon-only" title="Zoom in (Ctrl++)" onclick={zoomIn}>
            <ZoomIn size={16} />
          </button>
          <button class="tb-btn" title="Fit label (Ctrl+0)" onclick={fitView}>
            <Maximize2 size={16} />
            <span>Fit</span>
          </button>
        </div>

        <span class="context-hint">
          {#if activeTool === 'hand'}
            Hand tool · drag to pan · middle-drag pans in any tool · V select
          {:else}
            Ctrl-click to add · drag empty area or Alt-drag to box-select · middle-drag to pan
          {/if}
        </span>
      {/if}
    </div>
  </div>

  <div
    class="workspace"
    style="grid-template-columns: {leftDockOpen ? '224px' : '38px'} minmax(0, 1fr) {rightDockOpen ? '320px' : '38px'};"
  >
    {#if leftDockOpen}
      <aside class="left-rail">
        <div class="panel-head">
          <Layers size={14} />
          Objects
        </div>
        <div class="toolbox">
          <div class="toolbox-title">Text &amp; data</div>
          <button class="tool" onclick={() => addElement('text')}><Type size={17} /><span>Text</span></button>
          <button class="tool" onclick={() => addElement('richtext')}><TextCursorInput size={17} /><span>Rich text</span></button>
          <button class="tool" onclick={() => addElement('barcode')}><Barcode size={17} /><span>Barcode</span></button>
          <button class="tool" onclick={addQr}><QrCode size={17} /><span>QR Code</span></button>
          <button class="tool" title="Insert image (PNG, JPEG, GIF, SVG)" onclick={pickImage}><ImageIcon size={17} /><span>Image</span></button>
          <button class="tool" title="Insert table" onclick={() => addTable()}><TableIcon size={17} /><span>Table</span></button>

          <div class="toolbox-title">Shapes</div>
          <button class="tool" onclick={() => addShape('rect')}><Square size={17} /><span>Rectangle</span></button>
          <button class="tool" onclick={() => addShape('roundRect')}><SquareRoundCorner size={17} /><span>Rounded</span></button>
          <button class="tool" onclick={() => addShape('ellipse')}><Circle size={17} /><span>Ellipse</span></button>
          <button class="tool" onclick={() => addShape('triangle')}><Triangle size={17} /><span>Triangle</span></button>
          <button class="tool" onclick={() => addShape('diamond')}><Diamond size={17} /><span>Diamond</span></button>
          <button class="tool" onclick={() => addShape('pentagon')}><Pentagon size={17} /><span>Pentagon</span></button>
          <button class="tool" onclick={() => addShape('hexagon')}><Hexagon size={17} /><span>Hexagon</span></button>
          <button class="tool" onclick={() => addShape('star')}><Star size={17} /><span>Star</span></button>
          <button class="tool" onclick={() => addShape('arrowRight')}><ArrowRight size={17} /><span>Arrow</span></button>
          <button class="tool" onclick={() => addElement('line')}><Minus size={17} /><span>Line</span></button>
        </div>

        <div class="panel-head context-head">Context</div>
        <div class="context-body">
          {#if selectedElement}
            <div class="context-title">
              <span class="context-type">{typeLabel(selectedElement.type)}</span>
              <strong>{selectedElement.name || selectedElement.id}</strong>
            </div>
            <div class="context-grid">
              <span>X</span><strong>{selectedElement.x.toFixed(1)} mm</strong>
              <span>Y</span><strong>{selectedElement.y.toFixed(1)} mm</strong>
              <span>W</span><strong>{selectedElement.w.toFixed(1)} mm</strong>
              <span>H</span><strong>{selectedElement.h.toFixed(1)} mm</strong>
              <span>Layer</span><strong>{selectedElement.z}</strong>
            </div>
            <div class="context-actions">
              <button class="mini-action" title="Move backward" onclick={() => moveLayer(-1)}><ArrowDown size={14} /></button>
              <button class="mini-action" title="Move forward" onclick={() => moveLayer(1)}><ArrowUp size={14} /></button>
              <button class="mini-action" title={selectedElement.hidden ? 'Show' : 'Hide'} onclick={() => toggleHidden(selectedElement!)}>
                {#if selectedElement.hidden}<EyeOff size={14} />{:else}<Eye size={14} />{/if}
              </button>
              <button class="mini-action" title={selectedElement.locked ? 'Unlock' : 'Lock'} onclick={() => toggleLocked(selectedElement!)}>
                {#if selectedElement.locked}<Lock size={14} />{:else}<Unlock size={14} />{/if}
              </button>
              <button class="mini-action danger" title="Delete" onclick={deleteSelected}><Trash2 size={14} /></button>
            </div>
          {:else}
            <p class="hint">Select an object to see its context here. Full properties live in the right dock.</p>
          {/if}
        </div>
      </aside>
    {:else}
      <aside class="rail-collapsed" aria-label="Collapsed objects dock">
        <button class="rail-btn" title="Open Objects dock" onclick={() => (leftDockOpen = true)}>
          <PanelLeftOpen size={16} />
        </button>
        <div class="rail-stack">
          <button class="rail-btn" title="Add text" onclick={() => addElement('text')}><Type size={16} /></button>
          <button class="rail-btn" title="Add barcode" onclick={() => addElement('barcode')}><Barcode size={16} /></button>
          <button class="rail-btn" title="Add QR code" onclick={addQr}><QrCode size={16} /></button>
          <button class="rail-btn" title="Add shape" onclick={() => addElement('rect')}><Square size={16} /></button>
          <button class="rail-btn" title="Insert image" onclick={pickImage}><ImageIcon size={16} /></button>
        </div>
      </aside>
    {/if}

    <main class="canvas-panel">
      {#if template}
        <DesignerCanvas
          {template}
          {selectedId}
          selectedIds={highlightedIds}
          {revision}
          {showRulers}
          {showGrid}
          {showSnap}
          {fitNonce}
          {zoom}
          tool={activeTool}
          previewUrl={preview?.dataUrl ?? ''}
          {previewNonce}
          onselect={selectElement}
          onselectrect={selectRect}
          onedittext={openTextEditor}
          onedittable={openTableEditor}
          onchange={markDirty}
        />
        {#if rendering}
          <div class="render-pill">Rendering…</div>
        {/if}
      {:else}
        <div class="loading">Loading label…</div>
      {/if}
    </main>

    {#if template}
      {#if rightDockOpen}
        <aside class="right-dock">
          <div class="properties-dock">
            <Inspector
              {template}
              {selectedId}
              {fonts}
              group={selectedGroup}
              columns={dataset?.columns ?? []}
              barcodes={enabledBarcodes}
              record={currentData}
              onselect={selectElement}
              onchange={markDirty}
              onungroup={ungroupSelected}
              ontableedit={openTableEditor}
              ontextedit={openTextEditor}
              ondocumentinfo={openDocumentInfo}
            />
          </div>
          <section class="layers-dock">
            <div class="panel-head">
              <Layers size={14} />
              Layers
            </div>
            <div class="layers">
              <div class="layers-tools">
                <span class="layers-hint">Ctrl/⌘ click to multi-select</span>
                <button
                  class="mini-btn text-btn"
                  title="Group selected layers"
                  onclick={groupPicked}
                  disabled={multiIds.length < 1}
                >
                  <GroupIcon size={13} />
                  Group
                </button>
              </div>

              {#each layerRows as row (row.kind === 'group' ? `g:${row.group.id}` : `e:${row.el.id}`)}
                {#if row.kind === 'group'}
                  <div class="layer-group-row" class:selected={selectedGroupId === row.group.id}>
                    <button
                      class="group-toggle"
                      title={row.group.collapsed ? 'Expand group' : 'Collapse group'}
                      onclick={() => toggleGroupCollapsed(row.group)}
                    >
                      {row.group.collapsed ? '▸' : '▾'}
                    </button>
                    <span class="layer-icon"><Folder size={14} /></span>
                    {#if renamingGroupId === row.group.id}
                      <input
                        class="layer-rename-input"
                        value={renamingGroupName}
                        oninput={(e) => (renamingGroupName = e.currentTarget.value)}
                        onblur={commitGroupRename}
                        onkeydown={(e) => {
                          if (e.key === 'Enter') {
                            e.preventDefault()
                            commitGroupRename()
                          } else if (e.key === 'Escape') {
                            e.preventDefault()
                            cancelGroupRename()
                          }
                        }}
                      />
                    {:else}
                      <button
                        class="layer-name group-name"
                        title="Click to select · double-click to rename"
                        onclick={() => selectGroup(row.group.id)}
                        ondblclick={(e) => {
                          e.stopPropagation()
                          startGroupRename(row.group)
                        }}
                      >
                        {row.group.name}
                      </button>
                    {/if}
                    <span class="layer-count">{row.members.length}</span>
                    <span class="layer-actions">
                      <button
                        class="mini-btn"
                        title="Move group up in layer order"
                        onclick={(e) => {
                          e.stopPropagation()
                          moveGroupInLayers(row.group.id, -1)
                        }}
                      >
                        <ArrowUp size={13} />
                      </button>
                      <button
                        class="mini-btn"
                        title="Move group down in layer order"
                        onclick={(e) => {
                          e.stopPropagation()
                          moveGroupInLayers(row.group.id, 1)
                        }}
                      >
                        <ArrowDown size={13} />
                      </button>
                      <button
                        class="mini-btn"
                        title={row.group.hidden ? 'Show group' : 'Hide group'}
                        onclick={(e) => {
                          e.stopPropagation()
                          toggleGroupHidden(row.group)
                        }}
                      >
                        {#if row.group.hidden}<EyeOff size={13} />{:else}<Eye size={13} />{/if}
                      </button>
                      <button
                        class="mini-btn"
                        title={row.group.locked ? 'Unlock group' : 'Lock group'}
                        onclick={(e) => {
                          e.stopPropagation()
                          toggleGroupLocked(row.group)
                        }}
                      >
                        {#if row.group.locked}<Lock size={13} />{:else}<Unlock size={13} />{/if}
                      </button>
                      <button
                        class="mini-btn"
                        title="Ungroup"
                        onclick={(e) => {
                          e.stopPropagation()
                          ungroupGroup(row.group.id)
                        }}
                      >
                        <Ungroup size={13} />
                      </button>
                    </span>
                  </div>

                  {#if !row.group.collapsed}
                    {#each row.members as el (el.id)}
                      {@const Icon = iconFor(el)}
                      <div
                        class:selected={selectedId === el.id}
                        class:picked={multiIds.includes(el.id)}
                        class="layer-row indented"
                        role="button"
                        tabindex="0"
                        onclick={(e) => togglePick(el.id, e.ctrlKey || e.metaKey)}
                        onkeydown={(e) => {
                          if (e.key === 'Enter' || e.key === ' ') selectLayerElement(el.id)
                        }}
                      >
                        <input
                          class="layer-check"
                          type="checkbox"
                          checked={multiIds.includes(el.id)}
                          title="Select for grouping"
                          onclick={(e) => e.stopPropagation()}
                          onchange={() => togglePick(el.id, true)}
                        />
                        <span class="layer-icon"><Icon size={14} /></span>
                        <span class="layer-name">{el.name || el.type}</span>
                        <span class="layer-actions">
                          <button
                            class="mini-btn"
                            title={el.hidden ? 'Show' : 'Hide'}
                            onclick={(e) => {
                              e.stopPropagation()
                              toggleHidden(el)
                            }}
                          >
                            {#if el.hidden}<EyeOff size={13} />{:else}<Eye size={13} />{/if}
                          </button>
                          <button
                            class="mini-btn"
                            title={el.locked ? 'Unlock' : 'Lock'}
                            onclick={(e) => {
                              e.stopPropagation()
                              toggleLocked(el)
                            }}
                          >
                            {#if el.locked}<Lock size={13} />{:else}<Unlock size={13} />{/if}
                          </button>
                        </span>
                      </div>
                    {/each}
                  {/if}
                {:else}
                  {@const Icon = iconFor(row.el)}
                  <div
                    class:selected={selectedId === row.el.id}
                    class:picked={multiIds.includes(row.el.id)}
                    class="layer-row"
                    role="button"
                    tabindex="0"
                    onclick={(e) => togglePick(row.el.id, e.ctrlKey || e.metaKey)}
                    onkeydown={(e) => {
                      if (e.key === 'Enter' || e.key === ' ') selectLayerElement(row.el.id)
                    }}
                  >
                    <input
                      class="layer-check"
                      type="checkbox"
                      checked={multiIds.includes(row.el.id)}
                      title="Select for grouping"
                      onclick={(e) => e.stopPropagation()}
                      onchange={() => togglePick(row.el.id, true)}
                    />
                    <span class="layer-icon"><Icon size={14} /></span>
                    <span class="layer-name">{row.el.name || row.el.type}</span>
                    <span class="layer-actions">
                      <button
                        class="mini-btn"
                        title={row.el.hidden ? 'Show' : 'Hide'}
                        onclick={(e) => {
                          e.stopPropagation()
                          toggleHidden(row.el)
                        }}
                      >
                        {#if row.el.hidden}<EyeOff size={13} />{:else}<Eye size={13} />{/if}
                      </button>
                      <button
                        class="mini-btn"
                        title={row.el.locked ? 'Unlock' : 'Lock'}
                        onclick={(e) => {
                          e.stopPropagation()
                          toggleLocked(row.el)
                        }}
                      >
                        {#if row.el.locked}<Lock size={13} />{:else}<Unlock size={13} />{/if}
                      </button>
                    </span>
                  </div>
                {/if}
              {/each}

              {#if layerRows.length === 0}
                <p class="hint">Add an object to start designing.</p>
              {/if}
            </div>
          </section>
        </aside>
      {:else}
        <aside class="rail-collapsed right" aria-label="Collapsed properties dock">
          <button class="rail-btn" title="Open Properties and Layers" onclick={() => (rightDockOpen = true)}>
            <PanelRightOpen size={16} />
          </button>
          <div class="rail-stack">
            <button class="rail-btn" title="Properties" onclick={() => (rightDockOpen = true)}><SlidersHorizontal size={16} /></button>
            <button class="rail-btn" title="Layers" onclick={() => (rightDockOpen = true)}><Layers size={16} /></button>
          </div>
        </aside>
      {/if}
    {/if}
  </div>

  <footer class="statusbar">
    <span class="status-item">Version {appInfo?.version ?? '—'}</span>
    <span class="status-sep"></span>
    <span class="status-item">Product of {appInfo?.company ?? 'CORESYSTEM VN'}</span>
    <span class="status-sep"></span>
    <span class="status-item">{template ? `${template.size.widthMm} × ${template.size.heightMm} mm` : '—'}</span>
    <span class="status-item">{template?.dpi ?? '—'} dpi</span>
    {#if appInfo?.storage}<span class="status-item">{appInfo.storage}</span>{/if}
    {#if selectedElement}
      <span class="status-sep"></span>
      <span class="status-item">{selectedElement.name || selectedElement.id} · {selectedElement.x.toFixed(1)}, {selectedElement.y.toFixed(1)} mm</span>
    {/if}
    {#if dataset}
      <span class="status-sep"></span>
      <span class="status-item record-nav">
        <button
          class="status-nav edge"
          type="button"
          title="First record"
          onclick={() => stepDataRecordTo(0)}
          disabled={(dataset?.rows.length ?? 0) < 2}
        >{'<<'}</button>
        <button
          class="status-nav"
          type="button"
          title="Previous record"
          onclick={() => stepDataRecord(-1)}
          disabled={(dataset?.rows.length ?? 0) < 2}
        >‹</button>
        <span>Data: {dataset.name} · {dataRowIndex + 1}/{dataset.rows.length}</span>
        <button
          class="status-nav"
          type="button"
          title="Next record"
          onclick={() => stepDataRecord(1)}
          disabled={(dataset?.rows.length ?? 0) < 2}
        >›</button>
        <button
          class="status-nav edge"
          type="button"
          title="Last record"
          onclick={() => stepDataRecordTo((dataset?.rows.length ?? 1) - 1)}
          disabled={(dataset?.rows.length ?? 0) < 2}
        >{'>>'}</button>
      </span>
    {/if}
    <span class="status-spacer"></span>
    {#if !isWails}<span class="status-item mock">Browser preview</span>{/if}
    {#if validationIssues.length > 0}
      <button
        class="status-warning"
        class:error={validationIssues.some((issue) => issue.severity === 'error')}
        type="button"
        title="Review validation warnings"
        onclick={() => (validationOpen = true)}
      >
        <AlertTriangle size={12} />
        {validationIssues.length} issue{validationIssues.length === 1 ? '' : 's'}
      </button>
    {/if}
    <button class="status-help" type="button" title="Open help (F1)" onclick={() => (helpOpen = true)}>F1 · Help</button>
    <span class="status-item">{status}</span>
  </footer>

  {#if textEditorOpen}
    <div class="modal-backdrop">
      <div class="modal text-editor-modal" role="dialog" aria-modal="true" aria-label="Edit text" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>{editorMode === 'rich' ? 'Edit rich text' : 'Edit text'}</h2>
            <p>
              {editorMode === 'rich'
                ? 'Select part of the text, then format it. Lists apply only to the selected lines.'
                : 'Single-line text object. Enter is disabled; use Rich text for multiple lines.'}
            </p>
          </div>
          <button class="modal-close" title="Close" onclick={closeTextEditor}>×</button>
        </header>
        <div
          class="text-editor-toolbar"
          role="toolbar"
          aria-label="Text formatting"
          tabindex="0"
          onmousedown={(e) => {
            if ((e.target as HTMLElement).closest('button')) e.preventDefault()
          }}
        >
          <button class="tb-btn icon-only" class:active={editorBold} title="Bold" onclick={toggleEditorBold}>
            <span class="bold-glyph">B</span>
          </button>
          <button class="tb-btn icon-only" class:active={editorItalic} title="Italic" onclick={toggleEditorItalic}>
            <span class="italic-glyph">I</span>
          </button>
          <button class="tb-btn icon-only" class:active={editorUnderline} title="Underline" onclick={toggleEditorUnderline}>
            <Underline size={15} />
          </button>
          <button class="tb-btn icon-only" class:active={editorStrike} title="Strikethrough" onclick={toggleEditorStrike}>
            <Strikethrough size={15} />
          </button>
          <label class="tb-inline" title="Font family">
            <select
              class="tb-select tb-font"
              value={textEditorFamily}
              onchange={(e) => {
                textEditorFamily = e.currentTarget.value
                formatQuillInline('font', textEditorFamily)
              }}
            >
              {#each fonts as font}
                <option value={font}>{font}</option>
              {/each}
            </select>
          </label>
          <label class="tb-inline" title="Font size (pt)">
            <span class="tb-inline-label">Pt</span>
            <input
              class="tb-number"
              type="number"
              min="4"
              step="0.5"
              value={textEditorSize}
              oninput={(e) => (textEditorSize = Number(e.currentTarget.value))}
              onchange={() => formatQuillInline('size', `${textEditorSize}pt`)}
              onwheel={(e) =>
                wheelAdjust(e, textEditorSize, 4, 200, 0.5, (value) => {
                  textEditorSize = value
                  formatQuillInline('size', `${value}pt`)
                })}
            />
          </label>
          <label class="tb-inline" title="Insert data field">
            <span class="tb-inline-label">Field</span>
            <select
              class="tb-select tb-field-select"
              value=""
              disabled={!dataset?.columns.length}
              onchange={(e) => {
                const field = e.currentTarget.value
                e.currentTarget.value = ''
                if (field) insertEditorField(field)
              }}
            >
              <option value="">{dataset?.columns.length ? 'Insert…' : 'No data'}</option>
              {#each dataset?.columns ?? [] as column (column)}
                <option value={column}>{column}</option>
              {/each}
            </select>
          </label>
          <label class="tb-inline" title="Insert serial, date or time">
            <span class="tb-inline-label">Token</span>
            <select
              class="tb-select"
              value=""
              onchange={(e) => {
                const token = e.currentTarget.value
                e.currentTarget.value = ''
                if (token) insertEditorField(token)
              }}
            >
              <option value="">Insert…</option>
              <option value="serial">serial</option>
              <option value="date">date</option>
              <option value="time">time</option>
              <option value="datetime">datetime</option>
            </select>
          </label>
          <label class="tb-inline" title="Text colour">
            <input
              class="tb-color"
              type="color"
              value={textEditorColor}
              onchange={(e) => {
                textEditorColor = e.currentTarget.value
                formatQuillInline('color', textEditorColor)
              }}
            />
          </label>
          <button class="tb-btn icon-only" title="Subscript" onclick={() => toggleEditorScript('sub')}>
            <Subscript size={15} />
          </button>
          <button class="tb-btn icon-only" title="Superscript" onclick={() => toggleEditorScript('super')}>
            <Superscript size={15} />
          </button>
          <label class="tb-inline" title="Highlight">
            <Highlighter size={14} />
            <input
              class="tb-color"
              type="color"
              value={textEditorHighlight}
              onchange={(e) => highlightEditorSelection(e.currentTarget.value)}
            />
          </label>
          <button class="tb-btn icon-only" title="Clear formatting" onclick={clearEditorFormatting}>
            <RemoveFormatting size={15} />
          </button>
          <button class="tb-btn icon-only" title="Grow font" onclick={() => adjustEditorFontSize(1)}>
            <span class="align-glyph">A+</span>
          </button>
          <button class="tb-btn icon-only" title="Shrink font" onclick={() => adjustEditorFontSize(-1)}>
            <span class="align-glyph">A−</span>
          </button>
          {#if editorMode === 'rich'}
            <button class="tb-btn icon-only" class:active={editorUnordered} title="Bulleted list" onclick={() => toggleEditorList('bullet')}>
              <List size={15} />
            </button>
            <button class="tb-btn icon-only" class:active={editorOrdered} title="Numbered list" onclick={() => toggleEditorList('number')}>
              <ListOrdered size={15} />
            </button>
            <label class="tb-inline" title="Line spacing">
              <select
                class="tb-select"
                value={textEditorLineSpacing}
                onchange={(e) => setEditorLineSpacing(Number(e.currentTarget.value))}
              >
                <option value={0.8}>0.8</option>
                <option value={1}>1.0</option>
                <option value={1.2}>1.2</option>
                <option value={1.5}>1.5</option>
                <option value={2}>2.0</option>
              </select>
            </label>
          {/if}
          <div class="tb-sep"></div>
          <div class="tb-group" role="group" aria-label="Text alignment">
            {#each ['left', 'center', 'right'] as align (align)}
              <button
                class="tb-btn icon-only"
                class:active={textEditorAlign === align}
                title={`Align ${align}`}
                onclick={() => setEditorAlign(align as 'left' | 'center' | 'right')}
              >
                <span class="align-glyph">{align === 'left' ? 'L' : align === 'center' ? 'C' : 'R'}</span>
              </button>
            {/each}
          </div>
        </div>
        <div class="modal-body text-editor-body">
          <div class="rich-quill" bind:this={quillHost}></div>
        </div>
        <footer class="modal-foot">
          <button class="btn" onclick={closeTextEditor}>Cancel</button>
          <button class="btn primary" onclick={applyTextEditor}>Apply</button>
        </footer>
      </div>
    </div>
  {/if}

  {#if codeImportOpen}
    <div class="modal-backdrop">
      <div class="modal code-import-modal" role="dialog" aria-modal="true" aria-label="Import printer code" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>Import printer code</h2>
            <p>Paste ZPL, EPL or TSPL commands, or load a file. The code is converted into editable label objects.</p>
          </div>
          <button class="modal-close" title="Close" onclick={closeCodeImport}>×</button>
        </header>
        <div class="modal-body">
          <div class="field-row">
            <label class="field">
              <span>Format</span>
              <select class="select" bind:value={codeImportFormat} disabled={codeImportDone}>
                <option value="auto">Auto-detect</option>
                <option value="zpl">ZPL</option>
                <option value="epl">EPL</option>
                <option value="tspl">TSPL</option>
              </select>
            </label>
            <label class="field">
              <span>Source file</span>
              <button class="btn" type="button" onclick={pickPrinterCodeFile} disabled={codeImportBusy || codeImportDone}>
                Choose file…
              </button>
            </label>
          </div>
          {#if codeImportName}
            <p class="print-hint">Loaded from <strong>{codeImportName}</strong></p>
          {/if}
          <label class="field">
            <span>Code</span>
            <textarea
              class="textarea code-textarea"
              rows="13"
              spellcheck="false"
              bind:value={codeImportText}
              disabled={codeImportDone}
              placeholder="^XA&#10;^FO24,24^A0N,40,40^FDHello^FS&#10;^XZ"
            ></textarea>
          </label>
          {#if codeImportError}
            <p class="print-error">{codeImportError}</p>
          {/if}
          {#if codeImportWarnings.length > 0}
            <div class="code-warnings">
              <strong>{codeImportWarnings.length} command warning(s)</strong>
              <ul>
                {#each codeImportWarnings as warning (warning)}
                  <li>{warning}</li>
                {/each}
              </ul>
            </div>
          {/if}
        </div>
        <footer class="modal-foot">
          {#if codeImportDone}
            <button class="btn primary" onclick={closeCodeImport}>Close</button>
          {:else}
            <button class="btn" onclick={closeCodeImport}>Cancel</button>
            <button class="btn primary" onclick={importPrinterCode} disabled={codeImportBusy || !codeImportText.trim()}>
              {codeImportBusy ? 'Importing…' : 'Import'}
            </button>
          {/if}
        </footer>
      </div>
    </div>
  {/if}

  {#if tableEditorOpen && tableDraft?.table}
    <div class="modal-backdrop">
      <div class="modal table-editor-modal" role="dialog" aria-modal="true" aria-label="Edit table" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>Edit table</h2>
            <p>Edit cell text and table dimensions. Use Field or type <code>&lbrace;&lbrace;column&rbrace;&rbrace;</code> to bind a cell. Header rows are bold and shaded.</p>
          </div>
          <button class="modal-close" title="Close" onclick={closeTableEditor}>×</button>
        </header>
        <div class="table-editor-toolbar">
          <button class="btn" onclick={addTableRow}>+ Row</button>
          <button class="btn" onclick={removeTableRow}>− Row</button>
          <button class="btn" onclick={addTableColumn}>+ Column</button>
          <button class="btn" onclick={removeTableColumn}>− Column</button>
          <label class="tb-inline" title="Insert field into the focused cell">
            <span class="tb-inline-label">Field</span>
            <select
              class="tb-select tb-field-select"
              value=""
              disabled={!tableFocus || !dataset?.columns.length}
              onchange={(e) => {
                const field = e.currentTarget.value
                e.currentTarget.value = ''
                if (field) insertTableField(field)
              }}
            >
              <option value="">{dataset?.columns.length ? 'Insert…' : 'No data'}</option>
              {#each dataset?.columns ?? [] as column (column)}
                <option value={column}>{column}</option>
              {/each}
            </select>
          </label>
          <label class="tb-inline" title="Insert serial, date or time into the focused cell">
            <span class="tb-inline-label">Token</span>
            <select
              class="tb-select"
              value=""
              disabled={!tableFocus}
              onchange={(e) => {
                const token = e.currentTarget.value
                e.currentTarget.value = ''
                if (token) insertTableField(token)
              }}
            >
              <option value="">Insert…</option>
              <option value="serial">serial</option>
              <option value="date">date</option>
              <option value="time">time</option>
              <option value="datetime">datetime</option>
            </select>
          </label>
          <label class="tb-inline" title="Header rows">
            <span class="tb-inline-label">Header rows</span>
            <input
              class="tb-number"
              type="number"
              min="0"
              max={tableDraft.table.rows.length}
              value={tableDraft.table.headerRows ?? 0}
              oninput={(e) => {
                if (tableDraft?.table) tableDraft.table.headerRows = Math.max(0, Number(e.currentTarget.value))
              }}
            />
          </label>
          <label class="tb-inline" title="Border width (mm)">
            <span class="tb-inline-label">Border</span>
            <input
              class="tb-number"
              type="number"
              min="0.05"
              step="0.05"
              value={tableDraft.table.borderWidthMm ?? 0.2}
              oninput={(e) => {
                if (tableDraft?.table) tableDraft.table.borderWidthMm = Number(e.currentTarget.value)
              }}
            />
          </label>
          <label class="tb-inline" title="Cell padding (mm)">
            <span class="tb-inline-label">Padding</span>
            <input
              class="tb-number"
              type="number"
              min="0"
              step="0.1"
              value={tableDraft.table.cellPaddingMm ?? 1}
              oninput={(e) => {
                if (tableDraft?.table) tableDraft.table.cellPaddingMm = Number(e.currentTarget.value)
              }}
            />
          </label>
        </div>
        <div class="table-editor-toolbar table-align-toolbar">
          {#each tableAlignGroups as group (group.kind)}
            <span class="tb-inline-label">{group.label}</span>
            <div class="tb-align-group">
              <button
                class="tb-btn icon-only"
                class:active={tableAlignValue(group.kind, 'horizontal') === 'left'}
                disabled={group.kind === 'cell' && !focusedTableCell}
                title="{group.label}: align left"
                onclick={() => setTableAlign(group.kind, 'horizontal', 'left')}
              ><AlignLeft size={14} /></button>
              <button
                class="tb-btn icon-only"
                class:active={tableAlignValue(group.kind, 'horizontal') === 'center'}
                disabled={group.kind === 'cell' && !focusedTableCell}
                title="{group.label}: align center"
                onclick={() => setTableAlign(group.kind, 'horizontal', 'center')}
              ><AlignCenter size={14} /></button>
              <button
                class="tb-btn icon-only"
                class:active={tableAlignValue(group.kind, 'horizontal') === 'right'}
                disabled={group.kind === 'cell' && !focusedTableCell}
                title="{group.label}: align right"
                onclick={() => setTableAlign(group.kind, 'horizontal', 'right')}
              ><AlignRight size={14} /></button>
            </div>
            <div class="tb-align-group">
              <button
                class="tb-btn icon-only"
                class:active={tableAlignValue(group.kind, 'vertical') === 'top'}
                disabled={group.kind === 'cell' && !focusedTableCell}
                title="{group.label}: align top"
                onclick={() => setTableAlign(group.kind, 'vertical', 'top')}
              ><AlignStartVertical size={14} /></button>
              <button
                class="tb-btn icon-only"
                class:active={tableAlignValue(group.kind, 'vertical') === 'middle'}
                disabled={group.kind === 'cell' && !focusedTableCell}
                title="{group.label}: align middle"
                onclick={() => setTableAlign(group.kind, 'vertical', 'middle')}
              ><AlignCenterVertical size={14} /></button>
              <button
                class="tb-btn icon-only"
                class:active={tableAlignValue(group.kind, 'vertical') === 'bottom'}
                disabled={group.kind === 'cell' && !focusedTableCell}
                title="{group.label}: align bottom"
                onclick={() => setTableAlign(group.kind, 'vertical', 'bottom')}
              ><AlignEndVertical size={14} /></button>
            </div>
            <button
              class="tb-btn icon-only"
              disabled={group.kind === 'cell' && !focusedTableCell}
              title="{group.label}: inherit element alignment"
              onclick={() => {
                setTableAlign(group.kind, 'horizontal', '')
                setTableAlign(group.kind, 'vertical', '')
              }}
            >↺</button>
            <div class="tb-sep"></div>
          {/each}
          <button class="tb-btn" title="Apply focused cell alignment to every cell" onclick={applyCellAlignToAll} disabled={!focusedTableCell}>
            All cells
          </button>
          <button class="tb-btn" title="Grow row heights so text is not clipped" onclick={fitTableRows}>
            Fit rows
          </button>
          <div class="tb-sep"></div>
          <span class="tb-inline-label">Font</span>
          <select
            class="tb-select"
            title="Focused cell font family"
            value={focusedTableCell?.fontFamily ?? tableDraft.style.fontFamily ?? 'Noto Sans'}
            disabled={!focusedTableCell}
            onchange={(e) => setTableCellFont(e.currentTarget.value)}
          >
            {#each fonts as font}
              <option value={font}>{font}</option>
            {/each}
          </select>
          <label class="tb-inline" title="Focused cell font size (pt)">
            <span class="tb-inline-label">Pt</span>
            <input
              class="tb-number"
              type="number"
              min="4"
              step="0.5"
              value={focusedTableCell?.fontSizePt ?? tableDraft.style.fontSizePt ?? 8}
              disabled={!focusedTableCell}
              onchange={(e) => setTableCellFontSize(Number(e.currentTarget.value))}
              onwheel={(e) =>
                wheelAdjust(e, focusedTableCell?.fontSizePt ?? tableDraft?.style.fontSizePt ?? 8, 4, 200, 0.5, (value) =>
                  setTableCellFontSize(value),
                )}
            />
          </label>
          <button class="tb-btn icon-only" title="Increase cell font" onclick={() => adjustTableCellFont(1)} disabled={!focusedTableCell}>
            A+
          </button>
          <button class="tb-btn icon-only" title="Decrease cell font" onclick={() => adjustTableCellFont(-1)} disabled={!focusedTableCell}>
            A−
          </button>
          <button class="tb-btn" title="Apply this cell's font to all cells" onclick={applyCellFontToAll} disabled={!focusedTableCell}>
            All fonts
          </button>
        </div>
        <div class="modal-body table-editor-body">
          <table class="table-editor-grid">
            <thead>
              <tr>
                <th class="size-head">mm</th>
                {#each tableDraft.table.columns as col, ci (ci)}
                  <th>
                    <input
                      class="tb-number grid-size"
                      type="number"
                      min="3"
                      step="0.5"
                      value={col}
                      title="Column {ci + 1} width (mm)"
                      oninput={(e) => {
                        if (!tableDraft?.table) return
                        tableDraft.table.columns[ci] = Math.max(3, Number(e.currentTarget.value) || 3)
                        syncTableSize()
                      }}
                    />
                  </th>
                {/each}
              </tr>
            </thead>
            <tbody>
              {#each tableDraft.table.rows as row, ri (ri)}
                <tr>
                  <th>
                    <input
                      class="tb-number grid-size"
                      type="number"
                      min="3"
                      step="0.5"
                      value={row.heightMm}
                      title="Row {ri + 1} height (mm)"
                      oninput={(e) => {
                        if (!tableDraft?.table) return
                        tableDraft.table.rows[ri].heightMm = Math.max(3, Number(e.currentTarget.value) || 3)
                        syncTableSize()
                      }}
                    />
                  </th>
                  {#each row.cells as cell, ci (ci)}
                    <td class:header={ri < (tableDraft.table.headerRows ?? 0)}>
                      <textarea
                        rows="2"
                        value={cell.text ?? ''}
                        style="text-align: {tableCellTextAlign(ri, cell)}"
                        onfocus={() => (tableFocus = { row: ri, col: ci })}
                        oninput={(e) => {
                          if (!tableDraft?.table) return
                          const target = tableDraft.table.rows[ri].cells[ci]
                          target.text = e.currentTarget.value
                          target.binding = undefined
                        }}
                      ></textarea>
                    </td>
                  {/each}
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
        <footer class="modal-foot">
          <button class="btn" onclick={closeTableEditor}>Cancel</button>
          <button class="btn primary" onclick={applyTableEditor}>Apply</button>
        </footer>
      </div>
    </div>
  {/if}

  {#if closeConfirmOpen}
    <div class="modal-backdrop">
      <div class="modal new-confirm-modal" role="dialog" aria-modal="true" aria-label="Unsaved changes" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>Save before closing?</h2>
            <p>Your label has unsaved changes.</p>
          </div>
          <button class="modal-close" title="Cancel" onclick={() => (closeConfirmOpen = false)}>×</button>
        </header>
        <div class="modal-body">
          <p class="print-hint">Current label: <strong>{template?.name ?? 'Untitled'}</strong></p>
        </div>
        <footer class="modal-foot">
          <button class="btn" onclick={() => (closeConfirmOpen = false)}>Cancel</button>
          <button class="btn" onclick={closeWithoutSaving}>Don't save</button>
          <button class="btn primary" onclick={saveAndClose}>Save &amp; close</button>
        </footer>
      </div>
    </div>
  {/if}

  {#if newConfirmOpen}
    <div class="modal-backdrop">
      <div class="modal new-confirm-modal" role="dialog" aria-modal="true" aria-label="Unsaved changes" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>Unsaved changes</h2>
            <p>Save the current label before {pendingAction === 'open' ? 'opening another template' : 'starting a new one'}?</p>
          </div>
          <button class="modal-close" title="Close" onclick={() => (newConfirmOpen = false)}>×</button>
        </header>
        <div class="modal-body">
          <p class="print-hint">Current label: <strong>{template?.name ?? 'Untitled'}</strong></p>
        </div>
        <footer class="modal-foot">
          <button class="btn" onclick={() => (newConfirmOpen = false)}>Cancel</button>
          <button class="btn" onclick={() => continuePending(false)}>Don't save</button>
          <button class="btn primary" onclick={() => continuePending(true)}>Save &amp; continue</button>
        </footer>
      </div>
    </div>
  {/if}

  {#if helpOpen}
    <div class="modal-backdrop">
      <div class="modal help-modal" role="dialog" aria-modal="true" aria-label="SLD help" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>SLD quick help</h2>
            <p>Basic workflow, data fields, preview/print and shortcuts. Press Esc to close.</p>
          </div>
          <button class="modal-close" title="Close" onclick={() => (helpOpen = false)}>×</button>
        </header>
        <div class="modal-body help-body">
          <article class="help-markdown" style="zoom: {helpZoom}">{@html helpHtml}</article>
        </div>
        <footer class="modal-foot">
          <div class="help-zoom" role="group" aria-label="Help zoom">
            <button class="btn" type="button" title="Zoom out (Ctrl+-)" onclick={helpZoomOut}>−</button>
            <button class="btn" type="button" title="Reset zoom (Ctrl+0)" onclick={helpZoomReset}>{Math.round(helpZoom * 100)}%</button>
            <button class="btn" type="button" title="Zoom in (Ctrl++)" onclick={helpZoomIn}>+</button>
          </div>
          <button class="btn primary" onclick={() => (helpOpen = false)}>Close</button>
        </footer>
      </div>
    </div>
  {/if}

  {#if validationOpen}
    <div class="modal-backdrop">
      <div class="modal validation-modal" role="dialog" aria-modal="true" aria-label="Validation" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>Validation</h2>
            <p>Checks use the currently selected data record.</p>
          </div>
          <button class="modal-close" title="Close" onclick={() => (validationOpen = false)}>×</button>
        </header>
        <div class="modal-body">
          {#if validationIssues.length === 0}
            <p class="print-hint">No issues found.</p>
          {:else}
            <div class="validation-list">
              {#each validationIssues as issue, index (issue.elementId + issue.code + index)}
                <button
                  class="validation-row"
                  class:error={issue.severity === 'error'}
                  type="button"
                  onclick={() => {
                    selectElement(issue.elementId)
                    validationOpen = false
                  }}
                >
                  <span class="validation-severity">{issue.severity}</span>
                  <span class="validation-text">
                    <strong>{issue.elementName || issue.elementId}</strong>
                    {issue.message}
                  </span>
                </button>
              {/each}
            </div>
          {/if}
        </div>
        <footer class="modal-foot">
          <button class="btn" onclick={refreshValidation}>Re-check</button>
          <button class="btn primary" onclick={() => (validationOpen = false)}>Close</button>
        </footer>
      </div>
    </div>
  {/if}

  {#if draftPromptOpen && draftInfo}
    <div class="modal-backdrop">
      <div class="modal new-confirm-modal" role="dialog" aria-modal="true" aria-label="Recover unsaved draft" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>Recover unsaved changes?</h2>
            <p>SLD found an autosaved draft from an earlier session.</p>
          </div>
        </header>
        <div class="modal-body">
          <p class="print-hint">
            Draft saved at <strong>{new Date(draftInfo.savedAt).toLocaleString()}</strong> · <strong>{draftInfo.template.name || 'Untitled'}</strong>
          </p>
          <p class="print-hint">Restore it, or discard it and keep the last saved template.</p>
        </div>
        <footer class="modal-foot">
          <button class="btn" onclick={discardDraft}>Discard draft</button>
          <button class="btn primary" onclick={restoreDraft}>Restore draft</button>
        </footer>
      </div>
    </div>
  {/if}

  {#if documentInfoOpen && metadataDraft}
    <div class="modal-backdrop">
      <div class="modal document-info-modal" role="dialog" aria-modal="true" aria-label="Document information" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>Document information</h2>
            <p>Optional metadata stored in the .sld file. It is not printed unless you add it as text.</p>
          </div>
          <button class="modal-close" title="Close" onclick={() => (documentInfoOpen = false)}>×</button>
        </header>
        <div class="modal-body">
          <label class="field">
            <span>Template ID</span>
            <div class="id-copy">
              <code>{template?.id || 'not saved'}</code>
              {#if template?.id}
                <button class="btn" type="button" onclick={() => copyText(template!.id, 'Template ID')}>Copy</button>
              {/if}
            </div>
          </label>
          <label class="field">
            <span>Description</span>
            <input class="input" bind:value={metadataDraft.description} placeholder="IT asset label for the Hanoi office" />
          </label>
          <div class="field-row">
            <label class="field">
              <span>Author</span>
              <input class="input" bind:value={metadataDraft.author} placeholder="Nguyễn Văn A" />
            </label>
            <label class="field">
              <span>Company</span>
              <input class="input" bind:value={metadataDraft.company} placeholder="CORESYSTEM VN" />
            </label>
          </div>
          <div class="field-row">
            <label class="field">
              <span>Department</span>
              <input class="input" bind:value={metadataDraft.department} placeholder="IT" />
            </label>
            <label class="field">
              <span>Revision</span>
              <input class="input" bind:value={metadataDraft.revision} placeholder="A" />
            </label>
          </div>
          <label class="field">
            <span>Tags</span>
            <input class="input" bind:value={metadataTags} placeholder="asset, it, a7" />
          </label>
          <label class="field">
            <span>Notes</span>
            <textarea class="textarea" rows="3" bind:value={metadataDraft.notes} placeholder="Internal notes about this template"></textarea>
          </label>

          <div class="metadata-dates">
            <span>Created: <strong>{formatMetadataDate(metadataDraft.createdAt)}</strong></span>
            <span>Modified: <strong>{formatMetadataDate(metadataDraft.modifiedAt)}</strong></span>
          </div>

          <div class="metadata-custom">
            <div class="metadata-custom-head">
              <strong>Custom fields</strong>
              <button class="btn" type="button" onclick={addMetadataCustom}>+ Add field</button>
            </div>
            {#if metadataCustom.length === 0}
              <p class="print-hint">Use custom fields for customer, PO number, project code, etc.</p>
            {:else}
              {#each metadataCustom as entry, index (index)}
                <div class="metadata-custom-row">
                  <input class="input" placeholder="Key" bind:value={entry.key} />
                  <input class="input" placeholder="Value" bind:value={entry.value} />
                  <button class="btn danger" type="button" title="Remove field" onclick={() => removeMetadataCustom(index)}>×</button>
                </div>
              {/each}
            {/if}
          </div>
        </div>
        <footer class="modal-foot">
          <button class="btn" onclick={() => (documentInfoOpen = false)}>Cancel</button>
          <button class="btn primary" onclick={applyDocumentInfo}>Apply</button>
        </footer>
      </div>
    </div>
  {/if}

  {#if exportOpen}
    <div class="modal-backdrop">
      <div class="modal export-modal" role="dialog" aria-modal="true" aria-label="Export" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>Export</h2>
            <p>Choose a range and output format.</p>
          </div>
          <button class="modal-close" title="Close" onclick={() => (exportOpen = false)}>×</button>
        </header>
        <div class="modal-body">
          <section class="export-section">
            <h3>Range</h3>
            <div class="export-choice-grid ranges">
              <button
                class="export-choice"
                class:selected={exportScope === 'current'}
                type="button"
                onclick={() => (exportScope = 'current')}
              >
                <strong>Current record</strong>
                <span>{dataset ? `Record ${dataRowIndex + 1} of ${dataset.rows.length}` : 'Current label'}</span>
              </button>
              <button
                class="export-choice"
                class:selected={exportScope === 'range'}
                type="button"
                onclick={selectExportRange}
                disabled={!dataset || dataset.rows.length === 0}
              >
                <strong>Record range</strong>
                <span>
                  {dataset
                    ? `Records ${normalizedExportRange().start}–${normalizedExportRange().end} of ${dataset.rows.length}`
                    : 'Load data first'}
                </span>
              </button>
              <button
                class="export-choice"
                class:selected={exportScope === 'all'}
                type="button"
                onclick={() => (exportScope = 'all')}
                disabled={!dataset || dataset.rows.length === 0}
              >
                <strong>All records</strong>
                <span>{dataset ? `${dataset.rows.length} records` : 'Load data first'}</span>
              </button>
            </div>
            {#if exportScope === 'range' && dataset && dataset.rows.length > 0}
              <div class="export-range-editor">
                <label class="field">
                  <span>From record</span>
                  <input
                    class="input"
                    type="number"
                    min="1"
                    max={dataset.rows.length}
                    bind:value={exportRangeStart}
                  />
                </label>
                <span class="export-range-sep">→</span>
                <label class="field">
                  <span>To record</span>
                  <input
                    class="input"
                    type="number"
                    min="1"
                    max={dataset.rows.length}
                    bind:value={exportRangeEnd}
                  />
                </label>
                <span class="export-range-summary">
                  {Math.max(0, normalizedExportRange().end - normalizedExportRange().start + 1)} records
                </span>
              </div>
            {/if}
          </section>

          <section class="export-section">
            <h3>Format</h3>
            <div class="export-choice-grid formats">
              {#each [
                { id: 'pdf', label: 'PDF', detail: 'vector document' },
                { id: 'svg', label: 'SVG', detail: 'vector image' },
                { id: 'png', label: 'PNG', detail: 'raster image' },
                { id: 'jpeg', label: 'JPEG', detail: 'raster image' },
              ] as item (item.id)}
                <button
                  class="export-choice"
                  class:selected={exportFormat === item.id}
                  type="button"
                  onclick={() => (exportFormat = item.id as 'png' | 'jpeg' | 'svg' | 'pdf')}
                >
                  <strong>{item.label}</strong>
                  <span>{item.detail}</span>
                </button>
              {/each}
            </div>
            <p class="print-hint">
              {exportScope === 'all'
                ? exportFormat === 'pdf'
                  ? 'One multi-page PDF.'
                  : 'A ZIP archive with one file per record. The default name includes the range and format, e.g. label-all-svg.zip.'
                : exportScope === 'range'
                  ? exportFormat === 'pdf'
                    ? `One multi-page PDF for records ${normalizedExportRange().start}–${normalizedExportRange().end}.`
                    : `A ZIP archive with one file per record. The default name includes the range and format, e.g. label-${normalizedExportRange().start}-${normalizedExportRange().end}-${exportFormat}.zip.`
                  : 'One file for the current record.'}
            </p>
          </section>
          {#if exportError}<p class="print-error">{exportError}</p>{/if}
        </div>
        <footer class="modal-foot">
          <button class="btn" onclick={() => (exportOpen = false)}>Cancel</button>
          <button class="btn primary" onclick={runExport} disabled={exportBusy}>
            {exportBusy ? 'Exporting…' : 'Export'}
          </button>
        </footer>
      </div>
    </div>
  {/if}

  {#if templateLibraryOpen}
    <div class="modal-backdrop">
      <div class="modal template-library-modal" role="dialog" aria-modal="true" aria-label="Template library" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>Templates</h2>
            <p>Open a saved <code>.sld</code> template by name or ID.</p>
          </div>
          <button class="modal-close" title="Close" onclick={() => (templateLibraryOpen = false)}>×</button>
        </header>
        <div class="modal-body">
          <div class="template-library-toolbar">
            <input class="input" bind:value={templateSearch} placeholder="Search templates by name, ID or path…" />
            <button class="btn" onclick={chooseTemplateFolder}>Change folder</button>
            <button class="btn" onclick={refreshTemplateLibrary} disabled={templateLibraryBusy}>Refresh</button>
          </div>
          <p class="print-hint template-folder">{templateFolder || 'No template folder configured'}</p>
          {#if templateLibraryError}<p class="print-error">{templateLibraryError}</p>{/if}
          {#if templateLibraryBusy}
            <p class="print-hint">Scanning templates…</p>
          {:else if filteredTemplates.length === 0}
            <p class="print-hint">No .sld templates found. Use Change folder or save a template into this folder.</p>
          {:else}
            <div class="template-grid">
              {#each filteredTemplates as item (item.path)}
                <button class="template-card" type="button" title={item.path} onclick={() => openLibraryTemplate(item)}>
                  <div class="template-thumb">
                    {#if item.thumbnail}
                      <img src={item.thumbnail} alt={item.name} />
                    {:else}
                      <Grid3X3 size={34} />
                    {/if}
                  </div>
                  <div class="template-card-body">
                    <strong>{item.name}</strong>
                    <code>{item.id || 'no id'}</code>
                    <span>{item.widthMm.toFixed(1)} × {item.heightMm.toFixed(1)} mm · {item.dpi} dpi</span>
                    {#if item.error}<span class="template-error">{item.error}</span>{/if}
                  </div>
                </button>
              {/each}
            </div>
          {/if}
        </div>
        <footer class="modal-foot">
          <button class="btn" onclick={refreshTemplateLibrary}>Refresh</button>
          <button class="btn primary" onclick={() => (templateLibraryOpen = false)}>Close</button>
        </footer>
      </div>
    </div>
  {/if}

  {#if settingsOpen}
    <div class="modal-backdrop">
      <div class="modal settings-modal" role="dialog" aria-modal="true" aria-label="Settings" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>Settings</h2>
            <p>Application, workspace and integration.</p>
          </div>
          <button class="modal-close" title="Close" onclick={() => (settingsOpen = false)}>×</button>
        </header>
        <div class="modal-body">
          <section class="settings-section">
            <h3>General</h3>
            <label class="field">
              <span>Default printer</span>
              <select class="select" value={defaultPrinterId} onchange={(e) => makeDefaultPrinter(e.currentTarget.value)}>
                {#each printers as printer (printer.id)}
                  <option value={printer.id}>{printer.name}</option>
                {/each}
              </select>
            </label>
            <p class="print-hint">Preselected when you open the print dialog. Per-printer networking lives in Printers.</p>
          </section>

          <section class="settings-section">
            <h3>Appearance</h3>
            <p class="print-hint">Choose an accent color for the interface. The setting is saved on this workstation.</p>
            <div class="theme-grid">
              {#each THEME_PROFILES as profile (profile.id)}
                <button
                  type="button"
                  class="theme-choice"
                  class:active={themeProfile === profile.id}
                  onclick={() => selectTheme(profile.id)}
                >
                  <span class="theme-swatch" style={`background:${profile.accent}`}></span>
                  <span>{profile.label}</span>
                </button>
              {/each}
            </div>
          </section>

          <section class="settings-section">
            <h3>Template library</h3>
            <div class="settings-row">
              <span>Folder</span>
              <code>{templateFolder || 'not set'}</code>
              <button class="btn" onclick={chooseTemplateFolder}>Change</button>
            </div>
            <div class="data-toolbar">
              <button class="btn" onclick={() => { settingsOpen = false; void openTemplateLibrary() }}>Open template manager</button>
              <button class="btn" onclick={refreshTemplateLibrary}>Refresh thumbnails</button>
            </div>
            <p class="print-hint">The manager scans this folder for <code>.sld</code> files and caches thumbnails under the SLD config folder.</p>
          </section>

          <section class="settings-section">
            <h3>Barcode symbologies</h3>
            <p class="print-hint">
              Common formats are enabled by default. Turn on extra 1D/2D formats only when
              your labels need them; they also appear in the barcode Properties menu.
            </p>
            {#each ['1D', '2D'] as group (group)}
              <div class="barcode-settings-group">
                <strong>{group}</strong>
                <div class="barcode-checks">
                  {#each BARCODE_DEFS.filter((def) => def.group === group) as def (def.id)}
                    <label class="checkbox-field">
                      <input
                        type="checkbox"
                        checked={enabledBarcodes.includes(def.id)}
                        onchange={() => toggleBarcodeSymbology(def.id)}
                      />
                      <span>{def.label}</span>
                    </label>
                  {/each}
                </div>
              </div>
            {/each}
          </section>

          <section class="settings-section">
            <h3>Workspace</h3>
            <div class="settings-row">
              <span>Storage</span>
              <strong>{appInfo?.storage ?? '—'}</strong>
            </div>
            <div class="settings-row">
              <span>Database</span>
              <code>{appInfo?.workspacePath || 'in-memory'}</code>
              <button class="btn" onclick={() => copyText(appInfo?.workspacePath ?? '', 'Workspace path')}>Copy</button>
            </div>
            <div class="settings-row">
              <span>Config folder</span>
              <code>{appInfo?.configDir || '—'}</code>
              <button class="btn" onclick={openConfigFolder}>Open</button>
            </div>
          </section>

          <section class="settings-section">
            <h3>Integration API</h3>
            <label class="field checkbox-field">
              <input
                type="checkbox"
                checked={apiInfo?.enabled ?? false}
                disabled={apiToggleBusy}
                onchange={(e) => toggleIntegrationAPI(e.currentTarget.checked)}
              />
              <span>Enable Local Integration API</span>
            </label>
            <p class="print-hint">
              Off by default. Enable only when a local ERP, script or automation needs to
              submit HTTP print jobs. The API binds to localhost and requires a bearer token.
            </p>
            {#if apiInfo?.enabled}
              {#if apiInfo.running}
                <div class="settings-row">
                  <span>Endpoint</span>
                  <code>{apiInfo.url}</code>
                  <button class="btn" onclick={() => copyText(apiInfo!.url, 'API URL')}>Copy</button>
                </div>
                <label class="field">
                  <span>Bearer token</span>
                  <div class="settings-token">
                    <input class="input" readonly value={apiInfo.token} />
                    <button class="btn" onclick={() => copyText(apiInfo!.token, 'API token')}>Copy</button>
                  </div>
                </label>
              {:else}
                <p class="print-error">Enabled but not running. Check the address/port and restart SLD.</p>
              {/if}
            {:else}
              <p class="print-hint">
                The API is disabled. Enable it when needed, then copy the endpoint and token here.
              </p>
            {/if}
          </section>

          <section class="settings-section">
            <h3>Print history</h3>
            {#if printHistory.length === 0}
              <p class="print-hint">No labels printed yet.</p>
            {:else}
              <div class="print-history">
                {#each printHistory as record (record.id)}
                  <div class="print-history-row">
                    <span>{record.printedAt}</span>
                    <strong>{record.templateName || record.templateId || 'Label'}</strong>
                    <span>{record.printerId} · {record.copies}×</span>
                  </div>
                {/each}
              </div>
            {/if}
            <div class="data-toolbar">
              <button class="btn" onclick={loadPrintHistory}>Refresh</button>
              <button class="btn danger" onclick={clearPrintHistory} disabled={printHistory.length === 0}>Clear history</button>
            </div>
          </section>

          <section class="settings-section">
            <h3>About</h3>
            <div class="settings-row"><span>Product</span><strong>{appInfo?.product ?? 'Simple Label Designer'}</strong></div>
            <div class="settings-row"><span>Company</span><strong>{appInfo?.company ?? 'CORESYSTEM VN'}</strong></div>
            <div class="settings-row"><span>Version</span><strong>{appInfo?.version ?? '—'}</strong></div>
            <div class="settings-row"><span>Website</span><code>{appInfo?.website ?? 'https://coresystem.vn'}</code></div>
            <div class="settings-row"><span>Support</span><code>{appInfo?.email ?? 'support@coresystem.vn'}</code></div>
            <div class="settings-row"><span>Copyright</span><span>{appInfo?.copyright ?? 'Copyright © 2026 CORESYSTEM VN'}</span></div>
            <div class="settings-row"><span>Platform</span><strong>{appInfo?.platform ?? '—'}</strong></div>
            <div class="settings-row"><span>Language</span><strong>English</strong></div>
            <div class="settings-row"><span>Theme</span><strong>Light · {themeLabel}</strong></div>
          </section>
        </div>
        <footer class="modal-foot">
          <button class="btn" onclick={() => (helpOpen = true)}>Help (F1)</button>
          <button class="btn primary" onclick={() => (settingsOpen = false)}>Close</button>
        </footer>
      </div>
    </div>
  {/if}

  {#if printerSettingsOpen}
    <div class="modal-backdrop">
      <div class="modal printer-settings-modal" role="dialog" aria-modal="true" aria-label="Printer settings" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>Printer settings</h2>
            <p>Save network, protocol and quality overrides per printer.</p>
          </div>
          <button class="modal-close" title="Close" onclick={() => (printerSettingsOpen = false)}>×</button>
        </header>
        <div class="modal-body">
          <div class="printer-grid">
            <div class="printer-list">
              <div class="printer-list-toolbar">
                <strong>Printers</strong>
                <button class="btn" type="button" onclick={addPrinterDraft}>+ New printer</button>
              </div>
              {#each printers as printer (printer.id)}
                <button
                  class="printer-row"
                  class:selected={printerDraft?.id === printer.id}
                  onclick={() => choosePrinterDraft(printer.id)}
                >
                  <span class="printer-name">
                    {printer.name}
                    {#if printer.id === defaultPrinterId}<em>default</em>{/if}
                    {#if !printer.builtIn}<em>custom</em>{/if}
                  </span>
                  <span class="printer-meta"
                    >{printerLanguage(printer).toUpperCase()} · {printer.widthMm}×{printer.heightMm}mm · {printer.address}</span
                  >
                </button>
              {/each}
            </div>

            {#if printerDraft}
              <div class="printer-form">
                <label class="field">
                  <span>Display name</span>
                  <input
                    class="input"
                    value={printerDraft.name}
                    placeholder="Warehouse Zebra"
                    oninput={(e) => {
                      if (printerDraft) printerDraft.name = e.currentTarget.value
                    }}
                  />
                </label>
                <div class="field-row">
                  <label class="field">
                    <span>Paper width (mm)</span>
                    <input
                      class="input"
                      type="number"
                      min="10"
                      step="0.1"
                      value={printerDraft.widthMm}
                      oninput={(e) => {
                        if (printerDraft) printerDraft.widthMm = Number(e.currentTarget.value)
                      }}
                    />
                  </label>
                  <label class="field">
                    <span>Paper height (mm)</span>
                    <input
                      class="input"
                      type="number"
                      min="10"
                      step="0.1"
                      value={printerDraft.heightMm}
                      oninput={(e) => {
                        if (printerDraft) printerDraft.heightMm = Number(e.currentTarget.value)
                      }}
                    />
                  </label>
                  <label class="field">
                    <span>Resolution</span>
                    <select
                      class="select"
                      value={printerDraft.dpi}
                      onchange={(e) => {
                        if (printerDraft) printerDraft.dpi = Number(e.currentTarget.value)
                      }}
                    >
                      <option value={203}>203 dpi</option>
                      <option value={300}>300 dpi</option>
                      <option value={600}>600 dpi</option>
                    </select>
                  </label>
                </div>
                <div class="field-row">
                  <label class="field">
                    <span>Language</span>
                    <select
                      class="select"
                      value={printerLanguage(printerDraft)}
                      onchange={(e) => {
                        if (printerDraft) setPrinterLanguage(printerDraft, e.currentTarget.value)
                      }}
                    >
                      <option value="zpl">ZPL native</option>
                      <option value="tspl">TSPL native</option>
                      <option value="raster">Raster fallback (ZPL)</option>
                    </select>
                  </label>
                  <label class="field">
                    <span>Darkness</span>
                    <input
                      class="input"
                      type="number"
                      min="1"
                      max="30"
                      value={printerDraft.darkness}
                      oninput={(e) => {
                        if (printerDraft) printerDraft.darkness = Number(e.currentTarget.value)
                      }}
                    />
                  </label>
                  <label class="field">
                    <span>Speed</span>
                    <input
                      class="input"
                      type="number"
                      min="1"
                      max="14"
                      value={printerDraft.speed}
                      oninput={(e) => {
                        if (printerDraft) printerDraft.speed = Number(e.currentTarget.value)
                      }}
                    />
                  </label>
                </div>

                <label class="field">
                  <span>Connection / address</span>
                  <input
                    class="input"
                    value={printerDraft.address}
                    placeholder="192.168.1.50:9100"
                    oninput={(e) => {
                      if (printerDraft) printerDraft.address = e.currentTarget.value
                    }}
                  />
                </label>
                <p class="print-hint">
                  Network: <code>192.168.1.50:9100</code> · Windows USB/local queue:
                  <code>spool:Zebra ZD230</code> · Linux USB: <code>/dev/usb/lp0</code> ·
                  test file: <code>file:/tmp/job.zpl</code>
                </p>

                <div class="layout-label">Calibration</div>
                <div class="field-row">
                  <label class="field">
                    <span>Offset X (mm)</span>
                    <input
                      class="input"
                      type="number"
                      min="-20"
                      max="20"
                      step="0.1"
                      value={printerDraft.offsetXMm ?? 0}
                      oninput={(e) => {
                        if (printerDraft) printerDraft.offsetXMm = Number(e.currentTarget.value)
                      }}
                    />
                  </label>
                  <label class="field">
                    <span>Offset Y (mm)</span>
                    <input
                      class="input"
                      type="number"
                      min="-20"
                      max="20"
                      step="0.1"
                      value={printerDraft.offsetYMm ?? 0}
                      oninput={(e) => {
                        if (printerDraft) printerDraft.offsetYMm = Number(e.currentTarget.value)
                      }}
                    />
                  </label>
                </div>
                <div class="field-row">
                  <label class="field">
                    <span>Media sensor</span>
                    <select
                      class="select"
                      value={printerDraft.mediaType ?? 'gap'}
                      onchange={(e) => {
                        if (printerDraft) printerDraft.mediaType = e.currentTarget.value as 'gap' | 'blackmark' | 'continuous'
                      }}
                    >
                      <option value="gap">Gap between labels</option>
                      <option value="blackmark">Black mark</option>
                      <option value="continuous">Continuous roll</option>
                    </select>
                  </label>
                  <label class="field">
                    <span>Gap / mark (mm)</span>
                    <input
                      class="input"
                      type="number"
                      min="0"
                      max="20"
                      step="0.1"
                      value={printerDraft.gapMm ?? 2}
                      oninput={(e) => {
                        if (printerDraft) printerDraft.gapMm = Number(e.currentTarget.value)
                      }}
                    />
                  </label>
                </div>
                <p class="print-hint">
                  Calibration shifts the whole label. Start with offset 0; adjust X/Y in 0.5 mm
                  steps if the print is consistently off. Gap is for TSPL media tracking.
                </p>

                <div class="print-summary">
                  <span>{printerLanguage(printerDraft).toUpperCase()}</span>
                  <span>{printerDraft.dpi} dpi</span>
                  <span>{printerDraft.widthMm} × {printerDraft.heightMm} mm</span>
                </div>

                <div class="printer-actions">
                  <button class="btn primary" onclick={savePrinterDraft} disabled={printerSettingsBusy}>
                    {printerSettingsBusy ? 'Working…' : 'Save'}
                  </button>
                  <button class="btn" onclick={testPrinterDraft} disabled={printerSettingsBusy}>Test connection</button>
                  {#if printerDraft.builtIn}
                    <button class="btn" onclick={resetPrinterDraft} disabled={printerSettingsBusy}>Reset defaults</button>
                  {:else}
                    <button class="btn danger" onclick={deletePrinterDraft} disabled={printerSettingsBusy}>Delete</button>
                  {/if}
                  <button
                    class="btn"
                    onclick={() => printerDraft && makeDefaultPrinter(printerDraft.id)}
                    disabled={printerSettingsBusy || printerDraft.id === defaultPrinterId}
                  >
                    Set default
                  </button>
                </div>

                {#if printerTestResult}
                  <p class:print-error={printerTestResult.startsWith('Failed')} class="print-hint">{printerTestResult}</p>
                {/if}
                {#if printerSettingsError}
                  <p class="print-error">{printerSettingsError}</p>
                {/if}
              </div>
            {/if}
          </div>
        </div>
        <footer class="modal-foot">
          <button class="btn" onclick={() => (printerSettingsOpen = false)}>Close</button>
        </footer>
      </div>
    </div>
  {/if}

  {#if connectorsOpen}
    <div class="modal-backdrop">
      <div class="modal connectors-modal" role="dialog" aria-modal="true" aria-label="Automations" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>Automations</h2>
            <p>File watch and SQL poll connectors. Webhooks can call the Local Integration API.</p>
          </div>
          <button class="modal-close" title="Close" onclick={() => (connectorsOpen = false)}>×</button>
        </header>
        <div class="modal-body">
          <div class="connector-grid">
            <div class="connector-list">
              <div class="sql-title"><Workflow size={14} /> Saved automations</div>
              {#each connectors as connector (connector.id)}
                <div class="connector-row" class:selected={editingConnector?.id === connector.id}>
                  <button class="connector-main" onclick={() => selectConnector(connector)}>
                    <strong>{connector.name}</strong>
                    <span>{connector.kind.toUpperCase()} · {connector.enabled ? 'enabled' : 'paused'} · {connector.lastStatus || 'never run'}</span>
                  </button>
                  <button class="mini-action" title={connector.enabled ? 'Pause' : 'Enable'} onclick={() => toggleConnector(connector)}>
                    <Power size={13} />
                  </button>
                  <button class="mini-action" title="Run now" onclick={() => runConnectorNow(connector.id)} disabled={connectorBusy}>
                    <Play size={13} />
                  </button>
                  <button class="mini-action danger" title="Delete" onclick={() => deleteConnector(connector.id)}>
                    <Trash2 size={13} />
                  </button>
                </div>
              {/each}
              <button class="btn" onclick={startNewConnector}>New automation</button>
            </div>

            {#if editingConnector}
              <div class="connector-form">
                <div class="field-row">
                  <label class="field">
                    <span>Name</span>
                    <input class="input" bind:value={editingConnector.name} />
                  </label>
                  <label class="field">
                    <span>Kind</span>
                    <select class="select" bind:value={editingConnector.kind}>
                      <option value="file">File watch</option>
                      <option value="sql">SQL poll</option>
                    </select>
                  </label>
                </div>
                <label class="field checkbox-field">
                  <input type="checkbox" bind:checked={editingConnector.enabled} />
                  <span>Enabled (runs every interval)</span>
                </label>
                <label class="field">
                  <span>Template name</span>
                  <input class="input" bind:value={editingConnector.template} placeholder={template?.name ?? ''} />
                </label>
                <div class="field-row">
                  <label class="field">
                    <span>Printer</span>
                    <select class="select" bind:value={editingConnector.printerId}>
                      {#each printers as printer (printer.id)}<option value={printer.id}>{printer.name}</option>{/each}
                    </select>
                  </label>
                  <label class="field">
                    <span>Interval (seconds)</span>
                    <input class="input" type="number" min="5" bind:value={editingConnector.intervalSeconds} />
                  </label>
                </div>
                <label class="field">
                  <span>Printer address override (optional)</span>
                  <input class="input" bind:value={editingConnector.address} placeholder="192.168.1.50:9100" />
                </label>

                {#if editingConnector.kind === 'file'}
                  <label class="field">
                    <span>Watch folder</span>
                    <input class="input" bind:value={editingConnector.path} placeholder="/path/to/drop" />
                  </label>
                  <p class="print-hint">Processes CSV/TSV/JSON/XLSX/XLSM, then moves to <code>processed/</code>. Errors go to <code>error/</code>.</p>
                {:else}
                  <label class="field">
                    <span>Saved SQL connection</span>
                    <select class="select" bind:value={editingConnector.sourceId}>
                      <option value="">Select connection…</option>
                      {#each dataSources as source (source.id)}<option value={source.id}>{source.name}</option>{/each}
                    </select>
                  </label>
                  <label class="field">
                    <span>Query override (optional)</span>
                    <textarea class="textarea" rows="3" bind:value={editingConnector.query} placeholder={'SELECT ... WHERE updated_at > {{watermark}}'}></textarea>
                  </label>
                  <div class="field-row">
                    <label class="field">
                      <span>Watermark column</span>
                      <input class="input" bind:value={editingConnector.watermarkColumn} placeholder="updated_at" />
                    </label>
                    <label class="field">
                      <span>Last watermark</span>
                      <input class="input" bind:value={editingConnector.watermark} placeholder="2026-12-07T00:00:00Z" />
                    </label>
                  </div>
                  <p class="print-hint">Use <code>&#123;&#123;watermark&#125;&#125;</code> in the query. First run prints all current rows; later runs use the watermark and unseen-row hash.</p>

                  <div class="format-panel">
                    <div class="spread">
                      <div class="sql-title">Data formats</div>
                      <span class="dataset-meta">{connectorColumns.length ? `${connectorColumns.length} columns` : 'Load columns to configure'}</span>
                    </div>
                    <div class="data-toolbar">
                      <button class="btn" onclick={loadConnectorColumns} disabled={connectorFormatBusy || !editingConnector.sourceId}>
                        {connectorFormatBusy ? 'Loading…' : 'Load columns'}
                      </button>
                    </div>
                    <p class="print-hint">
                      Optional. Formats run before template binding; raw values are still used for
                      deduplication. Use <code>concat</code> to build a token from other columns.
                    </p>
                    {#if connectorColumns.length}
                      {#each connectorColumns as column (column)}
                        {@const format = connectorFormat(column)}
                        <div class="format-row">
                          <div class="format-row-head">
                            <code>{column}</code>
                            <select
                              class="select"
                              value={format.type ?? ''}
                              onchange={(e) => setConnectorFormatType(column, e.currentTarget.value)}
                            >
                              <option value="">No format</option>
                              <option value="string">Text</option>
                              <option value="number">Number</option>
                              <option value="date">Date / time</option>
                              <option value="boolean">Boolean</option>
                              <option value="concat">Concatenate</option>
                            </select>
                          </div>

                          {#if format.type === 'string'}
                            <div class="format-options">
                              <label class="field checkbox-field">
                                <input type="checkbox" checked={format.trim ?? false} onchange={(e) => updateConnectorFormat(column, { trim: e.currentTarget.checked })} />
                                <span>Trim spaces</span>
                              </label>
                              <label class="field">
                                <span>Case</span>
                                <select class="select" value={format.case ?? ''} onchange={(e) => updateConnectorFormat(column, { case: e.currentTarget.value as FieldFormat['case'] })}>
                                  <option value="">Keep</option>
                                  <option value="upper">UPPER</option>
                                  <option value="lower">lower</option>
                                  <option value="title">Title Case</option>
                                </select>
                              </label>
                              <label class="field">
                                <span>Max length</span>
                                <input class="input" type="number" min="0" max="4096" value={format.maxLength ?? ''} oninput={(e) => updateConnectorFormat(column, { maxLength: e.currentTarget.value ? Number(e.currentTarget.value) : undefined })} />
                              </label>
                              <label class="field">
                                <span>Prefix</span>
                                <input class="input" value={format.prefix ?? ''} oninput={(e) => updateConnectorFormat(column, { prefix: e.currentTarget.value })} />
                              </label>
                              <label class="field">
                                <span>Suffix</span>
                                <input class="input" value={format.suffix ?? ''} oninput={(e) => updateConnectorFormat(column, { suffix: e.currentTarget.value })} />
                              </label>
                              <label class="field">
                                <span>Default for empty</span>
                                <input class="input" value={format.default ?? ''} oninput={(e) => updateConnectorFormat(column, { default: e.currentTarget.value })} />
                              </label>
                              <label class="field">
                                <span>Regex pattern</span>
                                <input class="input" value={format.pattern ?? ''} placeholder="[^A-Z0-9-]" oninput={(e) => updateConnectorFormat(column, { pattern: e.currentTarget.value })} />
                              </label>
                              <label class="field">
                                <span>Replacement</span>
                                <input class="input" value={format.replacement ?? ''} oninput={(e) => updateConnectorFormat(column, { replacement: e.currentTarget.value })} />
                              </label>
                            </div>
                          {:else if format.type === 'number'}
                            <div class="format-options">
                              <label class="field">
                                <span>Decimals (blank = auto)</span>
                                <input class="input" type="number" min="0" max="10" value={format.decimals ?? ''} oninput={(e) => setConnectorFormatDecimals(column, e.currentTarget.value)} />
                              </label>
                              <label class="field checkbox-field">
                                <input type="checkbox" checked={format.thousands ?? false} onchange={(e) => updateConnectorFormat(column, { thousands: e.currentTarget.checked })} />
                                <span>Thousands separator</span>
                              </label>
                              <label class="field">
                                <span>Decimal separator</span>
                                <select class="select" value={format.decimalSeparator ?? ''} onchange={(e) => updateConnectorFormat(column, { decimalSeparator: e.currentTarget.value })}>
                                  <option value="">Default</option>
                                  <option value=".">Dot (.)</option>
                                  <option value=",">Comma (,)</option>
                                </select>
                              </label>
                              <label class="field">
                                <span>Prefix</span>
                                <input class="input" value={format.prefix ?? ''} oninput={(e) => updateConnectorFormat(column, { prefix: e.currentTarget.value })} />
                              </label>
                              <label class="field">
                                <span>Suffix</span>
                                <input class="input" value={format.suffix ?? ''} oninput={(e) => updateConnectorFormat(column, { suffix: e.currentTarget.value })} />
                              </label>
                              <label class="field">
                                <span>Default for empty</span>
                                <input class="input" value={format.default ?? ''} oninput={(e) => updateConnectorFormat(column, { default: e.currentTarget.value })} />
                              </label>
                            </div>
                          {:else if format.type === 'date'}
                            <div class="format-options">
                              <label class="field">
                                <span>Input format</span>
                                <select class="select" value={format.dateInput ?? 'iso'} onchange={(e) => updateConnectorFormat(column, { dateInput: e.currentTarget.value })}>
                                  <option value="iso">ISO / RFC3339</option>
                                  <option value="date">Date (YYYY-MM-DD)</option>
                                  <option value="datetime">Datetime (YYYY-MM-DD HH:mm:ss)</option>
                                  <option value="unix">Unix seconds</option>
                                </select>
                              </label>
                              <label class="field">
                                <span>Output layout</span>
                                <input class="input" value={format.dateFormat ?? ''} placeholder="02/01/2006" oninput={(e) => updateConnectorFormat(column, { dateFormat: e.currentTarget.value })} />
                              </label>
                              <label class="field">
                                <span>Timezone</span>
                                <input class="input" value={format.timezone ?? ''} placeholder="Asia/Ho_Chi_Minh" oninput={(e) => updateConnectorFormat(column, { timezone: e.currentTarget.value })} />
                              </label>
                              <label class="field">
                                <span>Prefix</span>
                                <input class="input" value={format.prefix ?? ''} oninput={(e) => updateConnectorFormat(column, { prefix: e.currentTarget.value })} />
                              </label>
                              <label class="field">
                                <span>Suffix</span>
                                <input class="input" value={format.suffix ?? ''} oninput={(e) => updateConnectorFormat(column, { suffix: e.currentTarget.value })} />
                              </label>
                              <label class="field">
                                <span>Default for empty</span>
                                <input class="input" value={format.default ?? ''} oninput={(e) => updateConnectorFormat(column, { default: e.currentTarget.value })} />
                              </label>
                            </div>
                          {:else if format.type === 'boolean'}
                            <div class="format-options">
                              <label class="field">
                                <span>True label</span>
                                <input class="input" value={format.trueLabel ?? ''} placeholder="Yes" oninput={(e) => updateConnectorFormat(column, { trueLabel: e.currentTarget.value })} />
                              </label>
                              <label class="field">
                                <span>False label</span>
                                <input class="input" value={format.falseLabel ?? ''} placeholder="No" oninput={(e) => updateConnectorFormat(column, { falseLabel: e.currentTarget.value })} />
                              </label>
                            </div>
                          {:else if format.type === 'concat'}
                            <div class="format-options">
                              <label class="field">
                                <span>Fields (comma separated)</span>
                                <input class="input" value={(format.fields ?? []).join(', ')} placeholder="lot, sku" oninput={(e) => setConnectorFormatFields(column, e.currentTarget.value)} />
                              </label>
                              <label class="field">
                                <span>Separator</span>
                                <input class="input" value={format.separator ?? ''} placeholder="-" oninput={(e) => updateConnectorFormat(column, { separator: e.currentTarget.value })} />
                              </label>
                              <label class="field">
                                <span>Prefix</span>
                                <input class="input" value={format.prefix ?? ''} oninput={(e) => updateConnectorFormat(column, { prefix: e.currentTarget.value })} />
                              </label>
                              <label class="field">
                                <span>Suffix</span>
                                <input class="input" value={format.suffix ?? ''} oninput={(e) => updateConnectorFormat(column, { suffix: e.currentTarget.value })} />
                              </label>
                            </div>
                          {/if}
                        </div>
                      {/each}
                    {:else}
                      <p class="print-hint">Load columns to choose fields. You can also keep formats from a previous column set.</p>
                    {/if}
                  </div>
                {/if}

                {#if connectorError}<p class="print-error">{connectorError}</p>{/if}
                <div class="data-toolbar">
                  <button class="btn primary" onclick={saveConnector} disabled={connectorBusy}>
                    {editingConnector.id ? 'Save changes' : 'Create automation'}
                  </button>
                  {#if editingConnector.id}
                    <button class="btn" onclick={() => runConnectorNow(editingConnector!.id)} disabled={connectorBusy}>
                      <Play size={14} /> Run now
                    </button>
                  {/if}
                </div>
              </div>
            {/if}
          </div>
        </div>
        <footer class="modal-foot">
          <button class="btn" onclick={() => (connectorsOpen = false)}>Close</button>
        </footer>
      </div>
    </div>
  {/if}

  {#if pagePreviewOpen}
    <div class="modal-backdrop">
      <div class="modal preview-modal" role="dialog" aria-modal="true" aria-label="Page preview" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>Page preview</h2>
            <p>
              {template?.layout?.media ?? 'label'} · {pagePreview?.mediaWidthMm?.toFixed(1) ?? template?.size.widthMm} ×
              {pagePreview?.mediaHeightMm?.toFixed(1) ?? template?.size.heightMm} mm · {pagePreview?.columns ?? 1} × {pagePreview?.rows ?? 1} labels
              {#if dataset?.rows.length}
                · Record {dataRowIndex + 1} / {dataset.rows.length}
              {/if}
            </p>
          </div>
          <button class="modal-close" title="Close" onclick={() => (pagePreviewOpen = false)}>×</button>
        </header>
        <div class="preview-body">
          {#if pagePreviewBusy}
            <div class="preview-loading">Rendering page…</div>
          {:else if pagePreview}
            <div class="preview-image-wrap">
              <img class="page-preview-img" src={pagePreview.dataUrl} alt="Label page preview" />
              {#if pagePreviewUpdating}
                <span class="preview-updating">Updating record…</span>
              {/if}
            </div>
          {:else}
            <p class="print-error">{pagePreviewError || 'Unable to render preview'}</p>
          {/if}
        </div>
        <footer class="modal-foot">
          {#if dataset && dataset.rows.length > 0}
            <div class="preview-nav">
              <button class="btn" onclick={() => stepPagePreview(-1)} disabled={pagePreviewBusy}>◀ Prev</button>
              <span>Record {dataRowIndex + 1} / {dataset.rows.length}</span>
              <button class="btn" onclick={() => stepPagePreview(1)} disabled={pagePreviewBusy}>Next ▶</button>
            </div>
          {/if}
          <button class="btn primary" onclick={() => (pagePreviewOpen = false)}>Close</button>
        </footer>
      </div>
    </div>
  {/if}

  {#if dataOpen}
    <div class="modal-backdrop">
      <div class="modal data-modal" role="dialog" aria-modal="true" aria-label="Data sources" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>Data sources</h2>
            <p>CSV, TSV, JSON, Excel or a read-only SQL Server / SQLite query.</p>
          </div>
          <button class="modal-close" title="Close" onclick={() => (dataOpen = false)}>×</button>
        </header>
        <div class="modal-body data-body">
          <div class="data-toolbar">
            <button class="btn" onclick={importData} disabled={dataBusy}>
              <Upload size={15} />
              {dataBusy ? 'Loading…' : 'Import CSV / JSON / Excel'}
            </button>
            {#if dataset}
              <span class="dataset-meta">{dataset.name} · {dataset.rows.length} records</span>
            {/if}
          </div>

          {#if dataset}
            <div class="data-table-wrap">
              <table class="data-table">
                <thead>
                  <tr>
                    <th>#</th>
                    {#each dataset.columns as column (column)}<th>{column}</th>{/each}
                  </tr>
                </thead>
                <tbody>
                  {#each dataset.rows.slice(0, 100) as row, index (index)}
                    <tr
                      class:selected={index === dataRowIndex}
                      onclick={() => selectDataRow(index)}
                    >
                      <td class="row-index">{index + 1}</td>
                      {#each dataset.columns as column (column)}
                        <td>{row[column] ?? ''}</td>
                      {/each}
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}

          {#if apiInfo}
            <div class="api-panel">
              <div class="sql-title"><Server size={14} /> Integration API</div>
              {#if apiInfo.enabled}
                {#if apiInfo.running}
                  <div class="api-row">
                    <code>{apiInfo.url}</code>
                    <button class="btn" onclick={() => copyText(apiInfo!.url, 'API URL')}>Copy</button>
                  </div>
                  <div class="api-row">
                    <input class="input" readonly value={apiInfo.token} />
                    <button class="btn" onclick={() => copyText(apiInfo!.token, 'API token')}>Copy</button>
                  </div>
                  <p class="print-hint">POST {apiInfo.url}/api/v1/print · Header: Authorization: Bearer &lt;token&gt;</p>
                {:else}
                  <p class="print-hint">API is enabled but not running. Check the address/port and restart SLD.</p>
                {/if}
              {:else}
                <p class="print-hint">Integration API is disabled. Enable it in Settings when you need HTTP print jobs.</p>
              {/if}
            </div>
          {/if}

          {#if dataSources.length > 0}
            <div class="saved-sources">
              <div class="sql-title">Saved connections</div>
              {#each dataSources as source (source.id)}
                <div class="source-row">
                  <button class="source-main" onclick={() => loadDataSource(source)}>
                    <strong>{source.name}</strong>
                    <span>{source.server} · {source.database} · {source.username}{source.hasPassword ? ' · password saved' : ''}</span>
                  </button>
                  <button class="mini-action danger" title="Delete connection" onclick={() => deleteDataSource(source.id)}>
                    <Trash2 size={13} />
                  </button>
                </div>
              {/each}
            </div>
          {/if}

          <div class="sql-panel">
            <div class="sql-title">
              <Database size={14} />
              SQLite CMDB (read-only)
            </div>
            <label class="field">
              <span>Database file</span>
              <div class="data-toolbar">
                <input class="input" bind:value={sqlitePath} placeholder="/home/user/cmdb.sqlite" />
                <button class="btn" onclick={pickSQLiteFile} disabled={dataBusy}>Browse…</button>
              </div>
            </label>
            <label class="field">
              <span>Query (SELECT / WITH only)</span>
              <textarea class="textarea" rows="3" bind:value={sqliteQuery}></textarea>
            </label>
            <div class="data-toolbar">
              <button class="btn primary" onclick={loadSQLite} disabled={dataBusy || !sqlitePath.trim() || !sqliteQuery.trim()}>
                <Database size={15} />
                {dataBusy ? 'Querying…' : 'Load SQLite query'}
              </button>
            </div>
            <p class="print-hint">Use a local CMDB snapshot when SQL Server is unavailable. Columns become available in the rich-text Field menu and table cells.</p>
          </div>

          <div class="sql-panel">
            <div class="sql-title">
              <Server size={14} />
              SQL Server (read-only)
            </div>
            <label class="field">
              <span>Connection name</span>
              <input class="input" bind:value={sourceName} placeholder="Local SLD" />
            </label>
            <div class="data-grid">
              <label class="field">
                <span>Server</span>
                <input class="input" bind:value={sqlServer} placeholder="127.0.0.1:1433" />
              </label>
              <label class="field">
                <span>Database</span>
                <input class="input" bind:value={sqlDatabase} />
              </label>
              <label class="field">
                <span>User</span>
                <input class="input" bind:value={sqlUser} />
              </label>
              <label class="field">
                <span>Password</span>
                <input
                  class="input"
                  type="password"
                  bind:value={sqlPassword}
                  placeholder={selectedSource?.hasPassword ? 'Saved password will be used if left blank' : ''}
                />
              </label>
            </div>
            <label class="field checkbox-field">
              <input type="checkbox" bind:checked={sqlEncrypt} />
              <span>Encrypt connection (TLS)</span>
            </label>
            <p class="print-hint">
              Leave enabled for encrypted SQL Server connections. Uncheck if the server
              does not support TLS; credentials and query results will then be sent unencrypted.
            </p>
            <label class="field">
              <span>Query (SELECT / WITH only)</span>
              <textarea class="textarea" rows="3" bind:value={sqlQuery}></textarea>
            </label>
            <div class="data-toolbar">
              <button class="btn primary" onclick={loadSQL} disabled={dataBusy || !sqlServer || !sqlDatabase}>
                <Server size={15} />
                {dataBusy ? 'Querying…' : 'Load query'}
              </button>
              <button class="btn" onclick={saveDataSource} disabled={!sourceName.trim()}>
                Save connection
              </button>
            </div>
          </div>

          {#if dataError}
            <p class="print-error">{dataError}</p>
          {/if}

        </div>
        <footer class="modal-foot">
          <button class="btn" onclick={() => (dataOpen = false)}>Close</button>
          <button class="btn primary" onclick={useDataRecord} disabled={!dataset || !currentData}>
            Use selected record
          </button>
        </footer>
      </div>
    </div>
  {/if}

  {#if printOpen}
    <div class="modal-backdrop">
      <div class="modal" role="dialog" aria-modal="true" aria-label="Print label" tabindex="-1">
        <header class="modal-head">
          <div>
            <h2>Print label</h2>
            <p>{template?.name ?? 'Untitled'} · {template?.size.widthMm ?? 0} × {template?.size.heightMm ?? 0} mm</p>
          </div>
          <button class="modal-close" title="Close" onclick={() => (printOpen = false)}>×</button>
        </header>
        <div class="modal-body">
          <label class="field">
            <span>Printer</span>
            <select class="select" bind:value={selectedPrinterId} onchange={choosePrinter}>
              {#each printers as printer (printer.id)}
                <option value={printer.id}>{printer.name}</option>
              {/each}
            </select>
          </label>
          {#if selectedPrinter}
            <div class="print-summary">
              <span>{selectedPrinter.protocol.toUpperCase()} · {selectedPrinter.mode}</span>
              <span>{selectedPrinter.dpi} dpi</span>
            </div>
          {/if}
          <label class="field">
            <span>Connection / address</span>
            <input class="input" bind:value={printAddress} placeholder="192.168.1.50:9100" />
          </label>
          <p class="print-hint">
            TCP: <code>192.168.1.50:9100</code> · Windows local/USB queue:
            <code>spool:Zebra ZD230</code> · Linux USB: <code>/dev/usb/lp0</code>
          </p>
          {#if dataset && dataset.rows.length > 0}
            <label class="field">
              <span>Records</span>
              <select class="select" bind:value={printScope}>
                <option value="current">Current record ({dataRowIndex + 1} / {dataset.rows.length})</option>
                <option value="all">All records ({dataset.rows.length})</option>
              </select>
            </label>
          {/if}
          <label class="field">
            <span>Copies</span>
            <input class="input" type="number" min="1" max="99" bind:value={copies} />
          </label>
          <p class="print-hint">v1 sends a raster job. Use the SLD virtual printer for testing.</p>
          {#if printError}
            <p class="print-error">{printError}</p>
          {/if}
          {#if validationIssues.length > 0}
            <div class="validation-note" class:error={validationIssues.some((issue) => issue.severity === 'error')}>
              <strong>{validationIssues.length} validation issue{validationIssues.length === 1 ? '' : 's'} for this record</strong>
              <p>{validationIssues[0].message}{validationIssues.length > 1 ? ` · +${validationIssues.length - 1} more` : ''}</p>
              <button class="link-btn" type="button" onclick={() => (validationOpen = true)}>Review</button>
            </div>
          {/if}
          {#if duplicateWarning}
            <div class="duplicate-warning">
              <strong>Duplicate print warning</strong>
              {#if batchPrintCheck}
                <p>
                  {batchPrintCheck.duplicateCount} duplicate label(s) in this batch,
                  {batchPrintCheck.printedCount} record(s) already in print history.
                </p>
              {:else if printCheck}
                <p>
                  This label was already printed
                  {printCheck.lastPrintedAt ? ` at ${printCheck.lastPrintedAt}` : ''}
                  {printCheck.lastPrinter ? ` on ${printCheck.lastPrinter}` : ''}.
                </p>
              {/if}
              <p>Print anyway?</p>
            </div>
          {/if}
        </div>
        <footer class="modal-foot">
          <button class="btn" onclick={() => (printOpen = false)}>Cancel</button>
          {#if printing && printScope === 'all'}
            <button class="btn" onclick={cancelPrint}>Cancel remaining</button>
          {/if}
          {#if duplicateWarning}
            <button class="btn primary" onclick={() => doPrint(true)} disabled={printing || !selectedPrinterId}>Print anyway</button>
          {:else}
            <button class="btn primary" onclick={() => doPrint(false)} disabled={printing || !selectedPrinterId}>
              <Printer size={15} />
              {printing ? 'Sending…' : 'Print'}
            </button>
          {/if}
        </footer>
      </div>
    </div>
  {/if}

  {#if error}
    <div class="error-banner">
      <strong>Error:</strong>
      {error}
      <button class="error-close" onclick={() => (error = '')}>×</button>
    </div>
  {/if}
</div>

<style>
  .app {
    display: grid;
    grid-template-rows: auto minmax(0, 1fr) 26px;
    height: 100%;
    min-width: 1100px;
    background: var(--bg-app);
    color: var(--text-primary);
  }

  /* Toolbar */
  .toolbar {
    display: flex;
    flex-direction: column;
    border-bottom: 1px solid var(--border-default);
    background: var(--bg-subtle);
  }
  .toolbar-row {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 0 8px;
    overflow-x: auto;
    scrollbar-width: none;
  }
  .toolbar-row::-webkit-scrollbar {
    display: none;
  }
  .primary-row {
    height: 42px;
    padding-right: 16px;
  }
  .context-row {
    height: 34px;
    border-top: 1px solid var(--border-default);
    background: var(--bg-panel);
  }
  .context-label {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 150px;
    max-width: 230px;
    padding-right: 4px;
    color: var(--text-secondary);
    font-size: 11px;
  }
  .context-label strong {
    font-weight: 650;
    color: var(--text-primary);
  }
  .context-label > span {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    color: var(--text-muted);
    font-size: 10.5px;
  }
  .context-hint {
    color: var(--text-muted);
    font-size: 10.5px;
    white-space: nowrap;
  }
  .tb-inline {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    height: 26px;
    padding: 0 4px;
    border: 1px solid transparent;
    border-radius: var(--radius-md);
    color: var(--text-muted);
    font-size: 10.5px;
  }
  .tb-inline:hover {
    border-color: var(--border-default);
  }
  .tb-inline-label {
    color: var(--text-muted);
    font-size: 10px;
  }
  .tb-name {
    width: 140px;
    height: 24px;
    padding: 0 6px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-sm);
    background: var(--bg-panel);
    color: var(--text-primary);
    font-size: 11px;
  }
  .tb-btn.danger {
    color: var(--danger-base);
  }
  .tb-btn.danger:hover:not(:disabled) {
    border-color: color-mix(in srgb, var(--danger-base) 35%, var(--border-default));
    background: color-mix(in srgb, var(--danger-base) 8%, transparent);
  }
  .tb-number {
    width: 52px;
    height: 24px;
    padding: 0 4px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-sm);
    background: var(--bg-panel);
    color: var(--text-primary);
    font-size: 11px;
    font-variant-numeric: tabular-nums;
  }
  .tb-select.tb-font {
    max-width: 140px;
  }
  .tb-select {
    height: 24px;
    padding: 0 4px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-sm);
    background: var(--bg-panel);
    color: var(--text-primary);
    font-size: 11px;
  }
  .tb-color {
    width: 26px;
    height: 22px;
    padding: 1px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-sm);
    background: var(--bg-panel);
    cursor: pointer;
  }
  .bold-glyph {
    font-weight: 800;
    font-size: 12px;
  }
  .align-glyph {
    font-size: 10.5px;
    font-weight: 700;
    letter-spacing: 0.02em;
  }
  .tb-group {
    display: flex;
    align-items: center;
    gap: 3px;
    flex: 0 0 auto;
  }
  .tb-sep {
    flex: 0 0 auto;
    width: 1px;
    height: 20px;
    background: var(--border-default);
    margin: 0 4px;
  }
  .tb-spacer {
    flex: 1;
  }
  .tb-btn {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 28px;
    padding: 0 8px;
    border: 1px solid transparent;
    border-radius: var(--radius-md);
    background: transparent;
    color: var(--text-secondary);
    font-size: 11.5px;
    font-weight: 520;
    cursor: pointer;
  }
  .tb-btn:hover:not(:disabled) {
    background: var(--bg-hover);
    border-color: var(--border-default);
  }
  .tb-btn.active {
    background: var(--accent-soft);
    border-color: color-mix(in srgb, var(--accent-base) 34%, var(--border-default));
    color: var(--accent-base);
  }
  .tb-btn.primary {
    background: var(--accent-base);
    border-color: var(--accent-base);
    color: var(--accent-contrast);
  }
  .tb-btn.primary:hover:not(:disabled) {
    background: var(--accent-hover);
  }
  .tb-btn.icon-only {
    width: 28px;
    padding: 0;
    justify-content: center;
  }
  .tb-btn:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }
  .zoom-label {
    min-width: 38px;
    text-align: center;
    color: var(--text-muted);
    font-size: 10.5px;
    font-variant-numeric: tabular-nums;
    user-select: none;
  }

  /* Workspace */
  .workspace {
    display: grid;
    grid-template-columns: 224px minmax(0, 1fr) 320px;
    min-height: 0;
  }

  .left-rail {
    display: flex;
    flex-direction: column;
    min-height: 0;
    background: var(--bg-panel);
    border-right: 1px solid var(--border-default);
  }
  .rail-collapsed {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 4px;
    min-height: 0;
    padding: 5px 4px;
    background: var(--bg-panel);
    border-right: 1px solid var(--border-default);
  }
  .rail-collapsed.right {
    border-right: 0;
    border-left: 1px solid var(--border-default);
  }
  .rail-stack {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 3px;
    padding-top: 6px;
    margin-top: 2px;
    border-top: 1px solid var(--border-default);
    width: 100%;
  }
  .rail-btn {
    width: 28px;
    height: 28px;
    display: grid;
    place-items: center;
    border: 1px solid transparent;
    border-radius: var(--radius-md);
    background: transparent;
    color: var(--text-secondary);
    cursor: pointer;
  }
  .rail-btn:hover {
    background: var(--bg-hover);
    border-color: var(--border-default);
  }
  .panel-head {
    display: flex;
    align-items: center;
    gap: 6px;
    height: 34px;
    padding: 0 11px;
    font-size: var(--font-size-small);
    font-weight: 650;
    color: var(--text-secondary);
    border-bottom: 1px solid var(--border-default);
    background: var(--bg-subtle);
    flex: 0 0 auto;
  }
  .context-head {
    border-top: 1px solid var(--border-default);
  }
  .toolbox {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 5px;
    padding: 7px;
    flex: 0 0 auto;
  }
  .toolbox-title {
    grid-column: 1 / -1;
    padding: 2px 2px 0;
    color: var(--text-muted);
    font-size: 9.5px;
    font-weight: 650;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .tool {
    display: flex;
    flex-direction: row;
    align-items: center;
    gap: 7px;
    min-height: 32px;
    padding: 4px 8px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-lg);
    background: var(--bg-app);
    color: var(--text-secondary);
    font-size: 11.5px;
    text-align: left;
    cursor: pointer;
  }
  .tool:hover:not(:disabled) {
    border-color: var(--accent-base);
    background: var(--accent-soft);
    color: var(--accent-base);
  }
  .tool:disabled {
    color: var(--tool-disabled);
    cursor: not-allowed;
    background: var(--bg-subtle);
  }
  .tool :global(svg) {
    opacity: 0.9;
  }
  .context-body {
    overflow: auto;
    padding: 10px;
    min-height: 0;
    flex: 1 1 auto;
  }
  .context-title {
    display: flex;
    flex-direction: column;
    gap: 2px;
    margin-bottom: 9px;
  }
  .context-title strong {
    font-size: 12.5px;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .context-type {
    color: var(--text-muted);
    font-size: 10.5px;
    text-transform: uppercase;
    letter-spacing: 0.06em;
  }
  .context-grid {
    display: grid;
    grid-template-columns: 44px 1fr;
    gap: 4px 8px;
    padding: 7px 8px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-lg);
    background: var(--bg-subtle);
    font-size: 11px;
    color: var(--text-muted);
  }
  .context-grid strong {
    color: var(--text-secondary);
    font-weight: 550;
    text-align: right;
  }
  .context-actions {
    display: flex;
    gap: 3px;
    margin-top: 8px;
  }
  .mini-action {
    width: 28px;
    height: 26px;
    display: grid;
    place-items: center;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-md);
    background: var(--bg-app);
    color: var(--text-secondary);
    cursor: pointer;
  }
  .mini-action:hover {
    background: var(--bg-hover);
  }
  .mini-action.danger:hover {
    color: var(--danger-base);
    background: var(--danger-soft);
  }

  /* Canvas */
  .canvas-panel {
    position: relative;
    min-width: 0;
    min-height: 0;
    background: var(--bg-workspace);
  }
  .render-pill {
    position: absolute;
    z-index: 2;
    top: 12px;
    left: 12px;
    display: flex;
    align-items: center;
    height: 26px;
    padding: 0 9px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-pill);
    background: rgba(255, 255, 255, 0.92);
    color: var(--text-secondary);
    font-size: 11px;
    box-shadow: var(--shadow-sm);
    pointer-events: none;
  }
  .loading {
    display: grid;
    place-items: center;
    height: 100%;
    color: var(--text-muted);
  }

  /* Right dock */
  .right-dock {
    display: flex;
    flex-direction: column;
    min-height: 0;
    background: var(--bg-panel);
    border-left: 1px solid var(--border-default);
  }
  .properties-dock {
    flex: 1 1 58%;
    min-height: 220px;
    overflow: hidden;
    display: flex;
  }
  .properties-dock :global(.inspector) {
    flex: 1;
  }
  .layers-dock {
    flex: 1 1 42%;
    min-height: 170px;
    display: flex;
    flex-direction: column;
    border-top: 1px solid var(--border-default);
  }
  .layers {
    overflow: auto;
    padding: 6px;
    min-height: 0;
    flex: 1 1 auto;
  }
  .layers-tools {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
    padding: 2px 4px 6px;
    border-bottom: 1px solid var(--border-default);
    margin-bottom: 4px;
  }
  .layers-hint {
    color: var(--text-muted);
    font-size: 9.5px;
    line-height: 1.3;
  }
  .mini-btn.text-btn {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    width: auto;
    padding: 0 7px;
    height: 22px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-sm);
    font-size: 10.5px;
    font-weight: 600;
  }
  .mini-btn.text-btn:disabled {
    opacity: 0.45;
    cursor: default;
  }
  .layer-group-row {
    display: flex;
    align-items: center;
    gap: 5px;
    width: 100%;
    height: 30px;
    padding: 0 6px 0 2px;
    border: 1px solid transparent;
    border-radius: var(--radius-md);
    background: var(--bg-subtle);
    color: var(--text-primary);
    font-size: var(--font-size-small);
  }
  .layer-group-row.selected {
    border-color: var(--accent-base);
    background: var(--accent-soft);
  }
  .group-toggle {
    width: 18px;
    height: 22px;
    border: 0;
    background: transparent;
    color: var(--text-muted);
    font-size: 10px;
    cursor: pointer;
  }
  .layer-rename-input {
    flex: 1;
    min-width: 0;
    height: 22px;
    padding: 0 5px;
    border: 1px solid var(--accent-base);
    border-radius: var(--radius-sm);
    background: var(--bg-app);
    color: var(--text-primary);
    font-size: 11px;
  }
  .group-name {
    flex: 1;
    min-width: 0;
    padding: 0;
    border: 0;
    background: transparent;
    color: inherit;
    font: inherit;
    font-weight: 620;
    text-align: left;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    cursor: pointer;
  }
  .layer-count {
    min-width: 16px;
    padding: 0 4px;
    border-radius: 999px;
    background: var(--bg-panel);
    color: var(--text-muted);
    font-size: 9.5px;
    text-align: center;
  }
  .layer-check {
    width: 13px;
    height: 13px;
    margin: 0;
    accent-color: var(--accent-base);
    flex: 0 0 auto;
  }
  .layer-row.indented {
    padding-left: 22px;
  }
  .layer-row.picked {
    background: color-mix(in srgb, var(--accent-base) 8%, transparent);
  }
  .layer-row {
    display: flex;
    align-items: center;
    gap: 7px;
    width: 100%;
    height: 30px;
    padding: 0 7px;
    border: 1px solid transparent;
    border-radius: var(--radius-md);
    background: transparent;
    color: var(--text-secondary);
    font-size: var(--font-size-small);
    text-align: left;
    cursor: pointer;
  }
  .layer-row:hover {
    background: var(--bg-hover);
  }
  .layer-row.selected {
    background: var(--accent-soft);
    border-color: var(--accent-base);
    color: var(--accent-base);
  }
  .layer-icon {
    display: inline-flex;
    color: var(--text-muted);
  }
  .layer-row.selected .layer-icon {
    color: var(--accent-base);
  }
  .layer-name {
    flex: 1;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .layer-actions {
    display: flex;
    gap: 1px;
    opacity: 0.72;
  }
  .mini-btn {
    width: 22px;
    height: 22px;
    display: grid;
    place-items: center;
    border: 0;
    border-radius: 4px;
    background: transparent;
    color: inherit;
    cursor: pointer;
  }
  .mini-btn:hover {
    background: rgba(0, 0, 0, 0.06);
  }

  .hint {
    margin: 10px;
    color: var(--text-muted);
    font-size: var(--font-size-small);
    line-height: 1.45;
  }

  /* Status */
  .statusbar {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 0 10px;
    border-top: 1px solid var(--border-default);
    background: var(--bg-panel);
    color: var(--text-muted);
    font-size: 11px;
  }
  .status-item {
    white-space: nowrap;
  }
  .record-nav {
    display: inline-flex;
    align-items: center;
    gap: 5px;
  }
  .status-nav {
    width: 18px;
    height: 16px;
    padding: 0;
    border: 1px solid var(--border-default);
    border-radius: 3px;
    background: var(--bg-panel);
    color: var(--text-muted);
    font-size: 13px;
    line-height: 1;
    cursor: pointer;
  }
  .status-nav:hover:not(:disabled) {
    color: var(--accent-base);
    border-color: var(--accent-base);
  }
  .status-nav:disabled {
    opacity: 0.4;
    cursor: default;
  }
  .status-sep {
    width: 1px;
    height: 12px;
    background: var(--border-default);
  }
  .status-spacer {
    flex: 1;
  }
  .status-help {
    padding: 0 2px;
    border: 0;
    background: transparent;
    color: var(--text-muted);
    font-size: 11px;
    cursor: pointer;
    text-decoration: underline dotted;
    text-underline-offset: 2px;
  }
  .status-help:hover {
    color: var(--accent-base);
  }
  .status-warning {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 1px 6px;
    border: 1px solid color-mix(in srgb, var(--warning-base) 45%, transparent);
    border-radius: 999px;
    background: var(--warning-soft);
    color: var(--warning-base);
    font-size: 10.5px;
    cursor: pointer;
  }
  .status-warning.error {
    border-color: color-mix(in srgb, var(--danger-base) 45%, transparent);
    background: var(--danger-soft);
    color: var(--danger-base);
  }
  .status-warning:hover {
    filter: brightness(0.95);
  }
  .status-item.mock {
    color: var(--warning-base);
  }

  .modal.preview-modal {
    width: 760px;
  }
  .preview-body {
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: 320px;
    max-height: 66vh;
    padding: 16px;
    overflow: auto;
    background: var(--bg-workspace);
  }
  .preview-nav {
    margin-right: auto;
    display: flex;
    align-items: center;
    gap: 8px;
    color: var(--text-muted);
    font-size: 11px;
  }
  .preview-image-wrap {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .preview-updating {
    position: absolute;
    right: 8px;
    bottom: 8px;
    padding: 3px 7px;
    border-radius: 999px;
    background: rgba(17, 24, 39, 0.72);
    color: #fff;
    font-size: 10.5px;
  }
  .page-preview-img {
    max-width: 100%;
    max-height: 62vh;
    background: #fff;
    box-shadow: var(--shadow-md);
  }
  .preview-loading {
    color: var(--text-muted);
    font-size: 12px;
  }

  /* Automations dialog */
  .modal.connectors-modal {
    width: 940px;
  }
  .connector-grid {
    display: grid;
    grid-template-columns: 290px minmax(0, 1fr);
    gap: 14px;
  }
  .connector-list {
    display: flex;
    flex-direction: column;
    gap: 5px;
    min-width: 0;
  }
  .connector-row {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 3px;
    border: 1px solid transparent;
    border-radius: var(--radius-md);
  }
  .connector-row.selected {
    border-color: var(--accent-base);
    background: var(--bg-hover);
  }
  .connector-main {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
    padding: 5px 6px;
    border: none;
    background: transparent;
    color: var(--text-primary);
    text-align: left;
    cursor: pointer;
  }
  .connector-main strong {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    font-size: 12px;
    font-weight: 600;
  }
  .connector-main span {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    color: var(--text-muted);
    font-size: 10.5px;
  }
  .connector-form {
    display: flex;
    flex-direction: column;
    gap: 9px;
    min-width: 0;
    padding: 12px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-lg);
    background: var(--bg-app);
  }
  .format-panel {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 10px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-md);
    background: var(--bg-subtle);
  }
  .format-row {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding-top: 8px;
    border-top: 1px solid var(--border-default);
  }
  .format-row:first-of-type {
    padding-top: 0;
    border-top: 0;
  }
  .format-row-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
  }
  .format-row-head code {
    flex: 1 1 auto;
    min-width: 0;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    color: var(--text-primary);
    font-family: var(--font-mono);
    font-size: 11px;
  }
  .connector-form .format-row-head .select {
    width: 150px;
    flex: 0 0 auto;
  }
  .format-options {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
  }
  .format-options .field {
    margin: 0;
  }
  .format-options .checkbox-field {
    align-self: end;
  }
  .checkbox-field {
    flex-direction: row;
    align-items: center;
    gap: 7px;
    font-size: 11.5px;
  }
  .checkbox-field input {
    width: 14px;
    height: 14px;
  }

  /* Table editor dialog */
  .modal.table-editor-modal {
    width: 900px;
  }
  .table-editor-toolbar {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
    padding: 8px 16px;
    border-bottom: 1px solid var(--border-default);
    background: var(--bg-subtle);
  }
  .table-align-toolbar {
    border-top: 1px dashed var(--border-default);
    background: var(--bg-panel);
  }
  .table-align-toolbar .tb-select {
    max-width: 118px;
  }
  .table-editor-body {
    max-height: 56vh;
    overflow: auto;
    background: var(--bg-workspace);
  }
  .table-editor-grid {
    width: 100%;
    border-collapse: collapse;
    background: #fff;
  }
  .table-editor-grid td,
  .table-editor-grid th {
    padding: 3px;
    border: 1px solid var(--border-default);
    vertical-align: top;
  }
  .table-editor-grid th {
    background: var(--bg-subtle);
    text-align: center;
    vertical-align: middle;
  }
  .table-editor-grid th.size-head {
    color: var(--text-muted);
    font-size: 9px;
    font-weight: 600;
    text-transform: uppercase;
  }
  .table-editor-grid .grid-size {
    width: 52px;
    text-align: center;
  }
  .tb-align-group {
    display: inline-flex;
    gap: 2px;
  }
  .tb-align-group .tb-btn {
    width: 24px;
    height: 24px;
  }
  .table-editor-grid td.header {
    background: #eef2f7;
  }
  .table-editor-grid textarea {
    width: 100%;
    min-width: 80px;
    min-height: 40px;
    padding: 4px 6px;
    border: 0;
    outline: none;
    background: transparent;
    color: #111827;
    font: inherit;
    font-size: 11px;
    resize: vertical;
  }

  /* Text editor dialog */
  .modal.text-editor-modal {
    width: 760px;
  }
  .text-editor-toolbar {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 6px;
    padding: 7px 16px;
    border-bottom: 1px solid var(--border-default);
    background: var(--bg-subtle);
  }
  .text-editor-body {
    padding: 0;
    background: #fff;
  }
  .rich-quill {
    min-height: 270px;
  }
  .rich-quill :global(.ql-container) {
    border: 0;
    font-family: inherit;
    font-size: inherit;
    color: inherit;
  }
  .rich-quill :global(.ql-editor) {
    min-height: 270px;
    padding: 18px 20px;
    line-height: 1.5;
    white-space: pre-wrap;
    color: #111827;
  }
  .rich-quill :global(.ql-editor:focus) {
    outline: none;
  }
  .rich-quill :global(.ql-editor.ql-blank::before) {
    color: var(--text-muted);
    font-style: normal;
  }
  .rich-quill :global(.ql-editor ol),
  .rich-quill :global(.ql-editor ul) {
    padding-left: 1.4em;
  }
  .tb-field-select {
    max-width: 132px;
  }
  .modal.code-import-modal {
    width: 760px;
  }
  .code-textarea {
    min-height: 240px;
    font-family: ui-monospace, 'SFMono-Regular', 'Cascadia Mono', Menlo, monospace;
    font-size: 11.5px;
    white-space: pre;
    overflow: auto;
  }
  .code-warnings {
    max-height: 130px;
    overflow: auto;
    padding: 8px 10px;
    border: 1px solid var(--warning-base, #d97706);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--warning-base, #d97706) 8%, transparent);
    color: var(--text-primary);
    font-size: 11px;
  }
  .code-warnings strong {
    display: block;
    margin-bottom: 4px;
  }
  .code-warnings ul {
    margin: 0;
    padding-left: 16px;
  }
  .italic-glyph {
    font-family: Georgia, serif;
    font-style: italic;
    font-weight: 700;
    font-size: 13px;
  }

  /* New / unsaved changes dialog */
  .modal.new-confirm-modal {
    width: 480px;
  }

  .duplicate-warning {
    padding: 9px 12px;
    border: 1px solid #f59e0b;
    border-radius: var(--radius-md);
    background: color-mix(in srgb, #f59e0b 10%, transparent);
    font-size: 11.5px;
  }
  .duplicate-warning p {
    margin: 3px 0 0;
    color: var(--text-secondary);
  }

  .id-copy {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .id-copy code {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    padding: 6px 8px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-sm);
    background: var(--bg-inset);
    color: var(--text-secondary);
    font-family: var(--font-mono);
    font-size: 11px;
  }

  /* Document information */
  .modal.document-info-modal {
    width: 620px;
  }
  .modal.document-info-modal .modal-body {
    max-height: 62vh;
  }
  .metadata-dates {
    display: flex;
    flex-wrap: wrap;
    gap: 6px 18px;
    padding: 8px 10px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-md);
    background: var(--bg-subtle);
    color: var(--text-muted);
    font-size: 10.5px;
  }
  .metadata-dates strong {
    color: var(--text-secondary);
    font-weight: 600;
  }
  .metadata-custom {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding-top: 2px;
  }
  .metadata-custom-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    color: var(--text-secondary);
    font-size: 11px;
  }
  .metadata-custom-row {
    display: grid;
    grid-template-columns: minmax(0, 0.8fr) minmax(0, 1.2fr) auto;
    gap: 6px;
  }
  .metadata-custom-row .btn {
    padding: 0 9px;
  }

  /* Validation */
  .modal.validation-modal {
    width: 620px;
  }
  .validation-note {
    padding: 9px 12px;
    border: 1px solid #f59e0b;
    border-radius: var(--radius-md);
    background: color-mix(in srgb, #f59e0b 10%, transparent);
    font-size: 11.5px;
  }
  .validation-note.error {
    border-color: var(--danger-base);
    background: var(--danger-soft);
  }
  .validation-note p {
    margin: 3px 0 4px;
    color: var(--text-secondary);
  }
  .link-btn {
    padding: 0;
    border: 0;
    background: transparent;
    color: var(--accent-base);
    font: inherit;
    font-weight: 600;
    cursor: pointer;
    text-decoration: underline;
    text-underline-offset: 2px;
  }
  .validation-list {
    display: flex;
    flex-direction: column;
    gap: 5px;
  }
  .validation-row {
    display: flex;
    gap: 8px;
    align-items: flex-start;
    width: 100%;
    padding: 7px 9px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-md);
    background: var(--bg-app);
    color: var(--text-primary);
    text-align: left;
    cursor: pointer;
  }
  .validation-row:hover {
    border-color: var(--accent-base);
    background: var(--accent-soft);
  }
  .validation-row.error {
    border-color: color-mix(in srgb, var(--danger-base) 45%, transparent);
  }
  .validation-severity {
    min-width: 48px;
    color: var(--warning-base);
    font-size: 10px;
    font-weight: 700;
    text-transform: uppercase;
  }
  .validation-row.error .validation-severity {
    color: var(--danger-base);
  }
  .validation-text {
    display: flex;
    flex-direction: column;
    gap: 2px;
    font-size: 11.5px;
  }
  .print-history {
    display: flex;
    flex-direction: column;
    gap: 4px;
    max-height: 180px;
    overflow: auto;
  }
  .print-history-row {
    display: grid;
    grid-template-columns: 150px minmax(0, 1fr) 150px;
    gap: 8px;
    padding: 4px 6px;
    border-bottom: 1px solid var(--border-default);
    font-size: 11px;
  }
  .print-history-row strong {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  /* Help dialog */
  .modal.help-modal {
    width: 850px;
  }
  .help-body {
    max-height: 68vh;
    overflow: auto;
    padding: 18px 24px;
  }
  .help-markdown {
    color: var(--text-primary);
    font-size: 12px;
    line-height: 1.55;
  }
  .help-zoom {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-right: auto;
  }
  .help-zoom .btn {
    min-width: 34px;
    padding: 0 8px;
  }
  .help-markdown :global(h1) {
    margin: 0 0 10px;
    font-size: 20px;
  }
  .help-markdown :global(h2) {
    margin: 20px 0 7px;
    font-size: 14px;
    border-bottom: 1px solid var(--border-default);
    padding-bottom: 4px;
  }
  .help-markdown :global(h3) {
    margin: 14px 0 5px;
    font-size: 12.5px;
  }
  .help-markdown :global(p),
  .help-markdown :global(ul),
  .help-markdown :global(ol) {
    margin: 6px 0;
  }
  .help-markdown :global(ul),
  .help-markdown :global(ol) {
    padding-left: 20px;
  }
  .help-markdown :global(code) {
    padding: 1px 4px;
    border-radius: 4px;
    background: var(--bg-subtle);
    font-family: ui-monospace, Menlo, monospace;
    font-size: 11px;
  }
  .help-markdown :global(pre) {
    padding: 9px 11px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-md);
    background: var(--bg-subtle);
    overflow: auto;
  }
  .help-markdown :global(pre code) {
    padding: 0;
    background: transparent;
  }
  .help-markdown :global(table) {
    width: 100%;
    border-collapse: collapse;
    margin: 8px 0;
    font-size: 11.5px;
  }
  .help-markdown :global(th),
  .help-markdown :global(td) {
    border: 1px solid var(--border-default);
    padding: 5px 7px;
    text-align: left;
  }
  .help-markdown :global(th) {
    background: var(--bg-subtle);
  }
  .help-markdown :global(hr) {
    border: 0;
    border-top: 1px solid var(--border-default);
    margin: 16px 0;
  }

  /* Settings dialog */
  .modal.settings-modal {
    width: 640px;
  }
  .modal.settings-modal .modal-body {
    max-height: 66vh;
    overflow: auto;
  }
  .settings-section {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 4px 0 14px;
    border-bottom: 1px solid var(--border-default);
  }
  .settings-section:last-child {
    padding-bottom: 0;
    border-bottom: 0;
  }
  .settings-section h3 {
    margin: 0 0 2px;
    color: var(--text-secondary);
    font-size: 11.5px;
    font-weight: 650;
  }
  .settings-row {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
    font-size: 11.5px;
  }
  .settings-row > span {
    flex: 0 0 auto;
    width: 110px;
    color: var(--text-muted);
  }
  .settings-row > strong {
    font-weight: 600;
  }
  .settings-row > code {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    color: var(--text-secondary);
    font-family: var(--font-mono);
    font-size: 10.5px;
  }
  .theme-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 8px;
  }
  .theme-choice {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 10px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-md);
    background: var(--bg-app);
    color: var(--text-secondary);
    font-size: 11.5px;
    font-weight: 600;
    text-align: left;
    cursor: pointer;
  }
  .theme-choice:hover {
    border-color: var(--border-strong);
    background: var(--bg-hover);
  }
  .theme-choice.active {
    border-color: var(--accent-base);
    background: var(--accent-soft);
    color: var(--accent-base);
    box-shadow: inset 0 0 0 1px var(--accent-base);
  }
  .theme-swatch {
    width: 18px;
    height: 18px;
    flex: 0 0 auto;
    border-radius: 999px;
    border: 1px solid rgba(0, 0, 0, 0.12);
    box-shadow: inset 0 0 0 2px rgba(255, 255, 255, 0.65);
  }
  .barcode-settings-group {
    display: flex;
    flex-direction: column;
    gap: 5px;
    padding: 8px 10px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-md);
    background: var(--bg-app);
  }
  .barcode-settings-group > strong {
    color: var(--text-muted);
    font-size: 10.5px;
    letter-spacing: 0.04em;
  }
  .barcode-checks {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 4px 12px;
  }
  .barcode-checks .checkbox-field {
    font-size: 11px;
  }
  .settings-token {
    display: flex;
    gap: 8px;
  }
  .settings-token .input {
    flex: 1;
    font-family: var(--font-mono);
    font-size: 10.5px;
  }

  /* Printer settings dialog */
  .modal.printer-settings-modal {
    width: 820px;
  }
  .printer-grid {
    display: grid;
    grid-template-columns: 220px minmax(0, 1fr);
    gap: 12px;
  }
  .printer-list {
    display: flex;
    flex-direction: column;
    gap: 5px;
  }
  .printer-list-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    margin-bottom: 2px;
  }
  .printer-list-toolbar strong {
    font-size: 11px;
    color: var(--text-secondary);
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }
  .printer-row {
    display: flex;
    flex-direction: column;
    gap: 3px;
    padding: 7px 8px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-md);
    background: var(--bg-app);
    color: var(--text-primary);
    text-align: left;
    cursor: pointer;
  }
  .printer-row:hover {
    background: var(--bg-hover);
  }
  .printer-row.selected {
    border-color: var(--accent-base);
    background: var(--accent-soft);
  }
  .printer-name {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 11.5px;
    font-weight: 600;
  }
  .printer-name em {
    padding: 0 5px;
    border-radius: 999px;
    background: var(--accent-base);
    color: #fff;
    font-size: 9px;
    font-style: normal;
    font-weight: 700;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .printer-meta {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    color: var(--text-muted);
    font-family: var(--font-mono);
    font-size: 10px;
  }
  .printer-form {
    display: flex;
    flex-direction: column;
    gap: 7px;
    padding: 10px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-lg);
    background: var(--bg-app);
  }
  .printer-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 7px;
  }

  /* Data dialog */
  .modal.data-modal {
    width: 880px;
  }
  .data-body {
    max-height: 62vh;
    overflow: auto;
  }
  .data-toolbar {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .dataset-meta {
    color: var(--text-muted);
    font-size: 11px;
  }
  .api-panel {
    flex-shrink: 0;
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 9px 10px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-lg);
    background: var(--bg-app);
  }
  .api-row {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .api-row code {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    color: var(--accent-base);
    font-family: var(--font-mono);
    font-size: 11px;
  }
  .api-row .input {
    flex: 1;
    font-family: var(--font-mono);
    font-size: 10.5px;
  }
  .saved-sources {
    display: flex;
    flex-direction: column;
    gap: 5px;
    padding: 8px 10px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-lg);
    background: var(--bg-app);
  }
  .source-row {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .source-main {
    flex: 1;
    display: flex;
    align-items: baseline;
    gap: 8px;
    min-width: 0;
    padding: 5px 6px;
    border: 1px solid transparent;
    border-radius: var(--radius-md);
    background: transparent;
    color: var(--text-primary);
    text-align: left;
    cursor: pointer;
  }
  .source-main:hover {
    background: var(--bg-hover);
    border-color: var(--border-default);
  }
  .source-main strong {
    font-size: 11.5px;
    font-weight: 600;
  }
  .source-main span {
    color: var(--text-muted);
    font-size: 10.5px;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .sql-panel {
    flex-shrink: 0;
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 10px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-lg);
    background: var(--bg-subtle);
  }
  .sql-title {
    display: flex;
    align-items: center;
    gap: 6px;
    color: var(--text-secondary);
    font-size: 11.5px;
    font-weight: 650;
  }
  .data-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
  }
  .data-table-wrap {
    flex-shrink: 0;
    max-height: 240px;
    overflow: auto;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-lg);
  }
  .data-table {
    width: 100%;
    border-collapse: collapse;
    font-size: 11.5px;
  }
  .data-table th,
  .data-table td {
    padding: 5px 8px;
    border-bottom: 1px solid var(--border-default);
    text-align: left;
    white-space: nowrap;
    max-width: 220px;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .data-table th {
    position: sticky;
    top: 0;
    z-index: 1;
    background: var(--bg-subtle);
    color: var(--text-secondary);
    font-weight: 650;
  }
  .data-table tbody tr {
    cursor: pointer;
  }
  .data-table tbody tr:hover {
    background: var(--bg-hover);
  }
  .data-table tbody tr.selected {
    background: var(--accent-soft);
    color: var(--accent-base);
  }
  .row-index {
    color: var(--text-muted);
    width: 32px;
    text-align: right;
  }

  /* Print dialog */
  .modal-backdrop {
    position: fixed;
    inset: 0;
    z-index: 40;
    display: grid;
    place-items: center;
    background: rgba(17, 24, 39, 0.32);
    backdrop-filter: blur(1px);
  }
  .modal {
    width: 440px;
    max-width: calc(100vw - 32px);
    max-height: calc(100vh - 24px);
    display: flex;
    flex-direction: column;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-xl);
    background: var(--bg-panel);
    box-shadow: var(--shadow-lg);
    overflow: hidden;
  }
  .modal-head,
  .modal-foot {
    flex: 0 0 auto;
  }
  .modal-head {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    padding: 14px 16px 10px;
    border-bottom: 1px solid var(--border-default);
  }
  .modal-head h2 {
    margin: 0;
    font-size: 15px;
    font-weight: 650;
  }
  .modal-head p {
    margin: 3px 0 0;
    color: var(--text-muted);
    font-size: 11.5px;
  }
  .modal-close {
    margin-left: auto;
    width: 26px;
    height: 26px;
    border: 1px solid transparent;
    border-radius: var(--radius-md);
    background: transparent;
    color: var(--text-muted);
    font-size: 18px;
    line-height: 1;
    cursor: pointer;
  }
  .modal-close:hover {
    background: var(--bg-hover);
  }
  .modal-body {
    display: flex;
    flex-direction: column;
    gap: 10px;
    min-height: 0;
    padding: 14px 16px;
    overflow: auto;
  }
  .field-row {
    display: flex;
    gap: 8px;
    align-items: flex-start;
  }
  .field-row > .field {
    flex: 1 1 0;
    min-width: 0;
  }
  .modal .field {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  .checkbox-field {
    flex-direction: row !important;
    align-items: center;
    gap: 8px !important;
  }
  .checkbox-field input[type='checkbox'] {
    flex: 0 0 auto;
    width: 15px;
    height: 15px;
    margin: 0;
  }
  .checkbox-field > span {
    margin: 0;
  }
  .modal .field > span {
    font-size: 11px;
    color: var(--text-muted);
  }
  .modal .input,
  .modal .select,
  .modal .textarea {
    width: 100%;
    height: 32px;
    padding: 0 8px;
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-md);
    background: var(--bg-app);
    color: var(--text-primary);
    outline: none;
  }
  .modal .textarea {
    height: auto;
    min-height: 64px;
    padding: 6px 8px;
    resize: vertical;
    line-height: 1.4;
  }
  .modal .input:focus,
  .modal .select:focus,
  .modal .textarea:focus {
    border-color: var(--accent-base);
    box-shadow: 0 0 0 2px var(--accent-soft);
  }
  .print-summary {
    display: flex;
    gap: 8px;
    align-items: center;
    padding: 7px 9px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-md);
    background: var(--bg-subtle);
    color: var(--text-muted);
    font-size: 11px;
  }
  .print-summary span:first-child {
    color: var(--accent-base);
    font-weight: 650;
  }
  .print-hint {
    margin: 0;
    color: var(--text-muted);
    font-size: 11px;
    line-height: 1.45;
  }
  .print-error {
    margin: 0;
    padding: 7px 9px;
    border-radius: var(--radius-md);
    background: var(--danger-soft);
    color: var(--danger-base);
    font-size: 11.5px;
  }
  .modal-foot {
    position: relative;
    z-index: 2;
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    padding: 10px 16px 14px;
    border-top: 1px solid var(--border-default);
    background: var(--bg-subtle);
  }

  .btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    height: 28px;
    padding: 0 12px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-md);
    background: var(--bg-panel);
    color: var(--text-primary);
    font-size: 11.5px;
    font-weight: 550;
    cursor: pointer;
    transition:
      background 120ms ease,
      border-color 120ms ease;
  }
  .btn:hover:not(:disabled) {
    background: var(--bg-hover);
    border-color: var(--border-strong);
  }
  .btn:disabled {
    opacity: 0.5;
    cursor: default;
  }
  .btn.primary {
    border-color: var(--accent-base);
    background: var(--accent-base);
    color: #fff;
  }
  .btn.primary:hover:not(:disabled) {
    background: color-mix(in srgb, var(--accent-base) 88%, #000);
    border-color: color-mix(in srgb, var(--accent-base) 88%, #000);
  }

  .error-banner {
    position: fixed;
    left: 50%;
    bottom: 40px;
    transform: translateX(-50%);
    z-index: 30;
    max-width: 720px;
    padding: 9px 12px;
    border: 1px solid color-mix(in srgb, var(--danger-base) 35%, var(--border-default));
    border-radius: var(--radius-lg);
    background: #fff;
    color: var(--text-primary);
    box-shadow: var(--shadow-lg);
    font-size: var(--font-size-small);
  }
  .error-banner strong {
    color: var(--danger-base);
    margin-right: 4px;
  }
  .error-close {
    margin-left: 8px;
    border: 0;
    background: transparent;
    color: var(--text-muted);
    font-size: 16px;
    cursor: pointer;
  }

  .modal.template-library-modal {
    width: min(1120px, calc(100vw - 64px));
    max-height: calc(100vh - 64px);
  }
  .template-library-toolbar {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 6px;
  }
  .template-library-toolbar .input {
    flex: 1;
  }
  .template-folder {
    word-break: break-all;
  }
  .template-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(190px, 1fr));
    gap: 14px;
    max-height: 58vh;
    overflow: auto;
    padding: 4px;
  }
  .template-card {
    display: flex;
    flex-direction: column;
    text-align: left;
    padding: 0;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-lg);
    background: var(--bg-panel);
    cursor: pointer;
    overflow: hidden;
  }
  .template-card:hover {
    border-color: var(--accent-base);
    box-shadow: var(--shadow-md);
  }
  .template-thumb {
    height: 180px;
    display: flex;
    align-items: center;
    justify-content: center;
    background: #f1f5f9;
    border-bottom: 1px solid var(--border-default);
    color: var(--text-muted);
  }
  .template-thumb img {
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
  }
  .template-card-body {
    display: flex;
    flex-direction: column;
    gap: 3px;
    padding: 8px 10px 10px;
  }
  .template-card-body strong {
    font-size: 12px;
    color: var(--text-primary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .template-card-body code {
    font-size: 10px;
    color: var(--text-muted);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .template-card-body span {
    font-size: 10px;
    color: var(--text-muted);
  }
  .template-error {
    color: var(--danger-base) !important;
  }

  .modal.export-modal {
    width: min(680px, calc(100vw - 48px));
  }
  .export-section {
    margin-bottom: 16px;
  }
  .export-section h3 {
    margin: 0 0 8px;
    font-size: 12px;
    color: var(--text-secondary);
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }
  .export-choice-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
  }
  .export-choice-grid.ranges {
    grid-template-columns: repeat(3, 1fr);
  }
  .export-choice-grid.formats {
    grid-template-columns: repeat(4, 1fr);
  }
  .export-choice {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 3px;
    padding: 10px 12px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-md);
    background: var(--bg-panel);
    color: var(--text-primary);
    text-align: left;
    cursor: pointer;
  }
  .export-choice:hover:not(:disabled) {
    border-color: var(--accent-base);
  }
  .export-choice.selected {
    border-color: var(--accent-base);
    background: var(--accent-soft);
  }
  .export-choice:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }
  .export-choice strong {
    font-size: 12px;
  }
  .export-choice span {
    font-size: 10px;
    color: var(--text-muted);
  }
  .export-range-editor {
    display: flex;
    align-items: flex-end;
    gap: 10px;
    margin-top: 8px;
    padding: 10px 12px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-md);
    background: var(--bg-subtle, var(--bg-panel));
  }
  .export-range-editor .field {
    flex: 0 0 120px;
  }
  .export-range-sep {
    padding-bottom: 8px;
    color: var(--text-muted);
  }
  .export-range-summary {
    margin-left: auto;
    padding-bottom: 8px;
    font-size: 11px;
    color: var(--text-muted);
  }
  .status-nav.edge {
    width: 24px;
    font-size: 9px;
    font-weight: 700;
    letter-spacing: -0.5px;
  }
</style>
