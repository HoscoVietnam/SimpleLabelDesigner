<script lang="ts">
  import { Trash2, ArrowUp, ArrowDown, Ungroup, Info } from '@lucide/svelte'
  import { api } from '../lib/api'
  import {
    BARCODE_DEFS,
    DEFAULT_BARCODE_IDS,
    barcodeDef,
    barcodeSample,
    validateBarcodeData,
  } from '../lib/barcodes'
  import type { LabelElement, LabelLayout, LayerGroup, Template } from '../lib/types'

  interface Props {
    template: Template
    selectedId: string | null
    columns?: string[]
    fonts?: string[]
    barcodes?: string[]
    record?: Record<string, unknown> | null
    group?: LayerGroup | null
    onselect: (id: string | null) => void
    onchange: () => void
    onungroup?: () => void
    ontableedit?: (id: string) => void
    ontextedit?: (id: string) => void
    ondocumentinfo?: () => void
  }

  let {
    template,
    selectedId,
    columns = [],
    fonts = ['Noto Sans'],
    barcodes = DEFAULT_BARCODE_IDS,
    record = null,
    group = null,
    onselect,
    onchange,
    onungroup,
    ontableedit,
    ontextedit,
    ondocumentinfo,
  }: Props = $props()

  let selected = $derived(template.elements.find((e) => e.id === selectedId) ?? null)
  let ordered = $derived([...template.elements].sort((a, b) => a.z - b.z))
  let layout = $derived(template.layout ?? defaultLayout())
  let barcodeNote = $state('')
  let metadataSummary = $derived.by(() => {
    const m = template.metadata
    if (!m) return ''
    const parts: string[] = []
    if (m.author) parts.push(m.author)
    if (m.revision) parts.push(`Rev ${m.revision}`)
    if (m.tags?.length) parts.push(`${m.tags.length} tag${m.tags.length === 1 ? '' : 's'}`)
    return parts.join(' · ')
  })
  let barcodeOptions = $derived.by(() => {
    const allowed = new Set(barcodes)
    const list = BARCODE_DEFS.filter((def) => allowed.has(def.id))
    const current = selected?.barcode?.symbology
    if (current && !allowed.has(current)) list.unshift(barcodeDef(current))
    return list
  })
  function lookupRecordField(field: string): unknown {
    if (!record) return undefined
    let current: unknown = record
    for (const part of field.split('.')) {
      if (current === null || current === undefined || typeof current !== 'object') return undefined
      current = (current as Record<string, unknown>)[part]
    }
    return current
  }

  function barcodeValue(el: LabelElement): string {
    if (!el.barcode) return ''
    if (el.binding?.field) {
      const value = lookupRecordField(el.binding.field)
      if (value !== undefined && value !== null) return String(value)
    }
    return el.barcode.data
  }

  let barcodeIssue = $derived.by(() => {
    if (selected?.type !== 'barcode' || !selected.barcode) return null
    const value = barcodeValue(selected)
    const issue = validateBarcodeData(selected.barcode.symbology, value)
    if (issue && selected.binding?.field) {
      return `${issue} (bound field “${selected.binding.field}” = “${value || 'empty'}”)`
    }
    return issue
  })

  function defaultLayout(): LabelLayout {
    return {
      media: 'label',
      orientation: 'portrait',
      mediaWidthMm: 0,
      mediaHeightMm: 0,
      margin: { top: 0, right: 0, bottom: 0, left: 0 },
      columns: 1,
      rows: 1,
      gapXMm: 0,
      gapYMm: 0,
    }
  }

  function ensureLayout(): LabelLayout {
    if (!template.layout) template.layout = defaultLayout()
    return template.layout
  }

  function ensureSerial() {
    if (!template.serial) template.serial = { start: 1, step: 1, padding: 0 }
    return template.serial
  }

  function ensureCode() {
    if (!template.code) template.code = { pattern: '', scope: 'template', start: 1, step: 1, padding: 4, reset: 'never' }
    return template.code
  }

  const presetSizes: Record<string, { w: number; h: number; label: string }> = {
    '2x3': { w: 50.8, h: 76.2, label: '2 × 3 in' },
    '2x4': { w: 50.8, h: 101.6, label: '2 × 4 in' },
    '4x4.25': { w: 101.6, h: 108, label: '4 × 4.25 in' },
    '4x6': { w: 101.6, h: 152.4, label: '4 × 6 in' },
    '4x8': { w: 101.6, h: 203.2, label: '4 × 8 in' },
    '6x3': { w: 152.4, h: 76.2, label: '6 × 3 in' },
    '6x8': { w: 152.4, h: 203.2, label: '6 × 8 in' },
    A7: { w: 74, h: 105, label: 'A7' },
    A6: { w: 105, h: 148, label: 'A6' },
    A5: { w: 148, h: 210, label: 'A5' },
    A4: { w: 210, h: 297, label: 'A4' },
    Letter: { w: 215.9, h: 279.4, label: 'Letter (8.5 × 11 in)' },
  }

  const presetOrder = ['2x3', '2x4', '4x4.25', '4x6', '4x8', '6x3', '6x8', 'A7', 'A6', 'A5', 'A4', 'Letter']

  function currentSizePreset(): string {
    const w = template.size.widthMm
    const h = template.size.heightMm
    for (const key of presetOrder) {
      const p = presetSizes[key]
      if (!p) continue
      if ((Math.abs(w - p.w) < 0.2 && Math.abs(h - p.h) < 0.2) ||
          (Math.abs(w - p.h) < 0.2 && Math.abs(h - p.w) < 0.2)) {
        return key
      }
    }
    return 'custom'
  }

  function setSizePreset(key: string) {
    const p = presetSizes[key]
    if (!p) return
    const l = ensureLayout()
    const landscape = l.orientation === 'landscape'
    template.size.widthMm = landscape ? p.h : p.w
    template.size.heightMm = landscape ? p.w : p.h
    if (l.media === 'label') {
      l.mediaWidthMm = template.size.widthMm
      l.mediaHeightMm = template.size.heightMm
    }
    commit()
  }

  function setMedia(media: string) {
    const l = ensureLayout()
    l.media = media
    if (media === 'label') {
      l.mediaWidthMm = 0
      l.mediaHeightMm = 0
    } else if (presetSizes[media]) {
      const size = presetSizes[media]
      l.mediaWidthMm = l.orientation === 'landscape' ? size.h : size.w
      l.mediaHeightMm = l.orientation === 'landscape' ? size.w : size.h
      syncLabelToMedia(l)
    }
    commit()
  }

  function syncLabelToMedia(l: LabelLayout) {
    if ((l.columns || 1) !== 1 || (l.rows || 1) !== 1) return
    if (l.media === 'label' || l.mediaWidthMm <= 0 || l.mediaHeightMm <= 0) return
    template.size.widthMm = Math.max(
      10,
      round1(l.mediaWidthMm - (l.margin.left || 0) - (l.margin.right || 0)),
    )
    template.size.heightMm = Math.max(
      10,
      round1(l.mediaHeightMm - (l.margin.top || 0) - (l.margin.bottom || 0)),
    )
  }

  function round1(value: number) {
    return Math.round(value * 10) / 10
  }

  function setOrientation(orientation: 'portrait' | 'landscape') {
    const l = ensureLayout()
    if (l.orientation === orientation) return
    l.orientation = orientation
    if (l.media === 'label') {
      const w = template.size.widthMm
      template.size.widthMm = template.size.heightMm
      template.size.heightMm = w
    } else {
      const w = l.mediaWidthMm
      l.mediaWidthMm = l.mediaHeightMm
      l.mediaHeightMm = w
      const cols = l.columns
      l.columns = l.rows
      l.rows = cols
      syncLabelToMedia(l)
    }
    commit()
  }

  function setMargin(side: 'top' | 'right' | 'bottom' | 'left', value: number) {
    const l = ensureLayout()
    l.margin[side] = value
    syncLabelToMedia(l)
    commit()
  }

  function setLayoutNumber(key: 'columns' | 'rows' | 'gapXMm' | 'gapYMm' | 'mediaWidthMm' | 'mediaHeightMm', value: number) {
    const l = ensureLayout()
    l[key] = value
    if (key === 'mediaWidthMm' || key === 'mediaHeightMm') syncLabelToMedia(l)
    commit()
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

  function commit() {
    onchange()
  }

  function move(direction: -1 | 1) {
    if (!selected) return
    const index = ordered.findIndex((e) => e.id === selected!.id)
    const target = ordered[index + direction]
    if (!target) return
    const z = selected.z
    selected.z = target.z
    target.z = z
    commit()
  }

  function remove() {
    if (!selected) return
    template.elements = template.elements.filter((e) => e.id !== selected!.id)
    onselect(null)
    commit()
  }

  function setColor(el: LabelElement, key: 'color' | 'fill' | 'stroke', value: string) {
    el.style[key] = value
    commit()
  }

  function setBinding(field: string) {
    if (!selected) return
    selected.binding = field ? { field } : undefined
    commit()
  }

  function setBarcodeSymbology(id: string) {
    if (!selected?.barcode) return
    selected.barcode.symbology = id as typeof selected.barcode.symbology
    const value = barcodeValue(selected)
    const issue = validateBarcodeData(id, value)
    if (issue) {
      if (selected.binding?.field) {
        barcodeNote = `Bound field “${selected.binding.field}” value “${value}” is not valid for ${barcodeDef(id).label}. Pick a compatible field or symbology.`
      } else {
        selected.barcode.data = barcodeSample(id)
        barcodeNote = `Data was set to a valid ${barcodeDef(id).label} sample.`
      }
    } else {
      barcodeNote = ''
    }
    commit()
  }

  async function pickImage() {
    if (!selected) return
    try {
      const asset = await api.ImportImageFile()
      if (!asset) return
      selected.src = asset.dataUrl
      commit()
    } catch {
      // Errors surface through the main window status; keep the old image.
    }
  }

  function clearImage() {
    if (!selected) return
    selected.src = ''
    commit()
  }
</script>

<aside class="inspector">
  <div class="panel-head">Properties</div>
  <div class="panel-scroll">
    <section class="section">
      <div class="section-head">
        <h3>Label</h3>
        {#if ondocumentinfo}
          <button class="icon-btn" title="Document information (Ctrl+I)" onclick={ondocumentinfo}>
            <Info size={14} />
          </button>
        {/if}
      </div>
      <label class="field">
        <span>Name</span>
        <input class="input" bind:value={template.name} oninput={commit} />
      </label>
      {#if metadataSummary && ondocumentinfo}
        <button class="metadata-summary" type="button" onclick={ondocumentinfo}>
          {metadataSummary}
        </button>
      {/if}
      <label class="field">
        <span>Size preset</span>
        <select class="select" value={currentSizePreset()} onchange={(e) => setSizePreset(e.currentTarget.value)}>
          <option value="custom">Custom</option>
          {#each presetOrder as key (key)}
            <option value={key}>{presetSizes[key].label} · {presetSizes[key].w} × {presetSizes[key].h} mm</option>
          {/each}
        </select>
      </label>
      <div class="field-row">
        <label class="field">
          <span>Width (mm)</span>
          <input class="input" type="number" min="10" step="0.1" bind:value={template.size.widthMm} oninput={commit} />
        </label>
        <label class="field">
          <span>Height (mm)</span>
          <input class="input" type="number" min="10" step="0.1" bind:value={template.size.heightMm} oninput={commit} />
        </label>
      </div>
      <div class="field-row">
        <label class="field">
          <span>Resolution</span>
          <select class="select" bind:value={template.dpi} onchange={commit}>
            <option value={203}>203 dpi</option>
            <option value={300}>300 dpi</option>
            <option value={600}>600 dpi</option>
          </select>
        </label>
        <label class="field">
          <span>Units</span>
          <input class="input" value="Millimetres" disabled />
        </label>
      </div>
    </section>

    <section class="section">
      <h3>Layout</h3>
      <div class="field-row">
        <label class="field">
          <span>Orientation</span>
          <select class="select" value={layout.orientation} onchange={(e) => setOrientation(e.currentTarget.value as 'portrait' | 'landscape')}>
            <option value="portrait">Portrait</option>
            <option value="landscape">Landscape</option>
          </select>
        </label>
        <label class="field">
          <span>Stock</span>
          <select class="select" value={layout.media || 'label'} onchange={(e) => setMedia(e.currentTarget.value)}>
            <option value="label">Label only</option>
            {#each presetOrder as key (key)}
              <option value={key}>{presetSizes[key].label}</option>
            {/each}
            <option value="custom">Custom</option>
          </select>
        </label>
      </div>

      {#if layout.media !== 'label'}
        <div class="field-row">
          <label class="field">
            <span>Media width (mm)</span>
            <input
              class="input"
              type="number"
              min="10"
              step="0.1"
              value={layout.mediaWidthMm}
              oninput={(e) => setLayoutNumber('mediaWidthMm', Number(e.currentTarget.value))}
            />
          </label>
          <label class="field">
            <span>Media height (mm)</span>
            <input
              class="input"
              type="number"
              min="10"
              step="0.1"
              value={layout.mediaHeightMm}
              oninput={(e) => setLayoutNumber('mediaHeightMm', Number(e.currentTarget.value))}
            />
          </label>
        </div>
      {/if}

      <div class="layout-label">Margins (mm)</div>
      <div class="field-row">
        <label class="field">
          <span>Top</span>
          <input class="input" type="number" step="0.1" value={layout.margin.top} oninput={(e) => setMargin('top', Number(e.currentTarget.value))} />
        </label>
        <label class="field">
          <span>Right</span>
          <input class="input" type="number" step="0.1" value={layout.margin.right} oninput={(e) => setMargin('right', Number(e.currentTarget.value))} />
        </label>
      </div>
      <div class="field-row">
        <label class="field">
          <span>Bottom</span>
          <input class="input" type="number" step="0.1" value={layout.margin.bottom} oninput={(e) => setMargin('bottom', Number(e.currentTarget.value))} />
        </label>
        <label class="field">
          <span>Left</span>
          <input class="input" type="number" step="0.1" value={layout.margin.left} oninput={(e) => setMargin('left', Number(e.currentTarget.value))} />
        </label>
      </div>

      <div class="field-row">
        <label class="field">
          <span>Columns</span>
          <input class="input" type="number" min="1" step="1" value={layout.columns} oninput={(e) => setLayoutNumber('columns', Math.max(1, Number(e.currentTarget.value)))} />
        </label>
        <label class="field">
          <span>Rows</span>
          <input class="input" type="number" min="1" step="1" value={layout.rows} oninput={(e) => setLayoutNumber('rows', Math.max(1, Number(e.currentTarget.value)))} />
        </label>
      </div>
      <div class="field-row">
        <label class="field">
          <span>Gap X (mm)</span>
          <input class="input" type="number" min="0" step="0.1" value={layout.gapXMm} oninput={(e) => setLayoutNumber('gapXMm', Number(e.currentTarget.value))} />
        </label>
        <label class="field">
          <span>Gap Y (mm)</span>
          <input class="input" type="number" min="0" step="0.1" value={layout.gapYMm} oninput={(e) => setLayoutNumber('gapYMm', Number(e.currentTarget.value))} />
        </label>
      </div>
      <p class="binding-hint">Labels per page: <strong>{(layout.columns || 1) * (layout.rows || 1)}</strong></p>
      {#if layout.media !== 'label' && (layout.columns || 1) === 1 && (layout.rows || 1) === 1}
        <p class="binding-hint">Single-cell stock sizes the label to the printable area (stock minus margins).</p>
      {/if}

      <div class="layout-label">Serial numbering</div>
      <p class="binding-hint">
        Use <code>&#123;&#123;serial&#125;&#125;</code>, <code>&#123;&#123;date&#125;&#125;</code>,
        <code>&#123;&#123;time&#125;&#125;</code> or <code>&#123;&#123;datetime&#125;&#125;</code> in text
        and table cells. Add <code>:padding</code> or a date format, e.g.
        <code>&#123;&#123;serial:5&#125;&#125;</code>, <code>&#123;&#123;date:DD/MM/YYYY&#125;&#125;</code>.
      </p>
      <div class="field-row">
        <label class="field">
          <span>Start</span>
          <input
            class="input"
            type="number"
            step="1"
            value={template.serial?.start ?? 1}
            oninput={(e) => {
              ensureSerial().start = Number(e.currentTarget.value)
              commit()
            }}
          />
        </label>
        <label class="field">
          <span>Step</span>
          <input
            class="input"
            type="number"
            step="1"
            value={template.serial?.step ?? 1}
            oninput={(e) => {
              ensureSerial().step = Number(e.currentTarget.value)
              commit()
            }}
          />
        </label>
      </div>
      <label class="field">
        <span>Padding</span>
        <input
          class="input"
          type="number"
          min="0"
          max="12"
          step="1"
          value={template.serial?.padding ?? 0}
          oninput={(e) => {
            ensureSerial().padding = Math.max(0, Math.min(12, Number(e.currentTarget.value)))
            commit()
          }}
        />
      </label>

      <div class="layout-label">Code generator</div>
      <p class="binding-hint">
        Pattern supports data fields plus <code>&#123;&#123;seq&#125;&#125;</code>,
        <code>&#123;&#123;seq:6&#125;&#125;</code>, <code>&#123;&#123;date:YYMMDD&#125;&#125;</code>
        and <code>&#123;&#123;check&#125;&#125;</code>. Use <code>&#123;&#123;code&#125;&#125;</code>
        in text, barcode or table cells.
      </p>
      <label class="field">
        <span>Pattern</span>
        <input
          class="input"
          placeholder={'GTX-{{product}}-{{seq:6}}-{{check}}'}
          value={template.code?.pattern ?? ''}
          oninput={(e) => {
            ensureCode().pattern = e.currentTarget.value
            commit()
          }}
        />
      </label>
      <div class="field-row">
        <label class="field">
          <span>Scope</span>
          <select
            class="select"
            value={template.code?.scope ?? 'template'}
            onchange={(e) => {
              ensureCode().scope = e.currentTarget.value as 'global' | 'template' | 'product' | 'lot'
              commit()
            }}
          >
            <option value="template">Template</option>
            <option value="product">Product</option>
            <option value="lot">Lot</option>
            <option value="global">Global</option>
          </select>
        </label>
        <label class="field">
          <span>Reset</span>
          <select
            class="select"
            value={template.code?.reset ?? 'never'}
            onchange={(e) => {
              ensureCode().reset = e.currentTarget.value as 'never' | 'daily' | 'monthly' | 'yearly'
              commit()
            }}
          >
            <option value="never">Never</option>
            <option value="daily">Daily</option>
            <option value="monthly">Monthly</option>
            <option value="yearly">Yearly</option>
          </select>
        </label>
      </div>
      <div class="field-row">
        <label class="field">
          <span>Start</span>
          <input
            class="input"
            type="number"
            step="1"
            value={template.code?.start ?? 1}
            oninput={(e) => {
              ensureCode().start = Number(e.currentTarget.value)
              commit()
            }}
          />
        </label>
        <label class="field">
          <span>Step</span>
          <input
            class="input"
            type="number"
            step="1"
            value={template.code?.step ?? 1}
            oninput={(e) => {
              ensureCode().step = Number(e.currentTarget.value)
              commit()
            }}
          />
        </label>
      </div>
      <label class="field">
        <span>Padding</span>
        <input
          class="input"
          type="number"
          min="0"
          max="12"
          step="1"
          value={template.code?.padding ?? 4}
          oninput={(e) => {
            ensureCode().padding = Math.max(0, Math.min(12, Number(e.currentTarget.value)))
            commit()
          }}
        />
      </label>
    </section>

    {#if selected}
      <section class="section">
        <div class="section-head">
          <h3>{selected.type === 'barcode' ? 'Barcode' : selected.type === 'text' ? 'Text' : selected.type === 'richtext' ? 'Rich text' : selected.type === 'image' ? 'Image' : 'Shape'}</h3>
          <div class="row-actions">
            <button class="icon-btn" title="Move backward" onclick={() => move(-1)}><ArrowDown size={15} /></button>
            <button class="icon-btn" title="Move forward" onclick={() => move(1)}><ArrowUp size={15} /></button>
            <button class="icon-btn danger" title="Delete element" onclick={remove}><Trash2 size={15} /></button>
          </div>
        </div>

        <label class="field">
          <span>Name</span>
          <input class="input" bind:value={selected.name} oninput={commit} />
        </label>

        {#if selected.type === 'text' || selected.type === 'richtext' || selected.type === 'barcode'}
          <label class="field">
            <span>Data field</span>
            <select class="select" value={selected.binding?.field ?? ''} onchange={(e) => setBinding(e.currentTarget.value)}>
              <option value="">Static value</option>
              {#each columns as column (column)}
                <option value={column}>{column}</option>
              {/each}
            </select>
          </label>
          {#if selected.binding?.field}
            <p class="binding-hint">Bound to <strong>{selected.binding.field}</strong> · preview uses the selected record.</p>
          {:else if columns.length === 0}
            <p class="binding-hint">Load a data source to bind fields.</p>
          {/if}
        {/if}

        <div class="field-row">
          <label class="field">
            <span>X (mm)</span>
            <input class="input" type="number" step="0.1" bind:value={selected.x} oninput={commit} />
          </label>
          <label class="field">
            <span>Y (mm)</span>
            <input class="input" type="number" step="0.1" bind:value={selected.y} oninput={commit} />
          </label>
        </div>
        <div class="field-row">
          <label class="field">
            <span>Width (mm)</span>
            <input class="input" type="number" min="0.5" step="0.1" bind:value={selected.w} oninput={commit} />
          </label>
          <label class="field">
            <span>Height (mm)</span>
            <input class="input" type="number" min="0.5" step="0.1" bind:value={selected.h} oninput={commit} />
          </label>
        </div>
        <label class="field">
          <span>Rotation (°)</span>
          <input class="input" type="number" step="1" bind:value={selected.rotation} oninput={commit} />
        </label>

        {#if selected.type === 'text' || selected.type === 'richtext'}
          {#if selected.type === 'richtext'}
            <div class="field">
              <span>Content</span>
              <button class="btn" type="button" onclick={() => ontextedit?.(selected!.id)}>Edit rich text…</button>
            </div>
          {:else}
            <label class="field">
              <span>Text</span>
              <input class="input" type="text" bind:value={selected.text} oninput={commit} />
            </label>
          {/if}
          <label class="field">
            <span>Font</span>
            <select
              class="select"
              value={selected.style.fontFamily ?? 'Noto Sans'}
              onchange={(e) => {
                selected!.style.fontFamily = e.currentTarget.value
                commit()
              }}
            >
              {#each fonts as font}
                <option value={font}>{font}</option>
              {/each}
            </select>
          </label>
          <div class="field-row">
            <label class="field">
              <span>Font size (pt)</span>
              <input
                class="input"
                type="number"
                min="4"
                step="0.5"
                bind:value={selected.style.fontSizePt}
                oninput={commit}
                onwheel={(e) =>
                  wheelAdjust(e, selected!.style.fontSizePt ?? 10, 4, 200, 0.5, (value) => {
                    selected!.style.fontSizePt = value
                    commit()
                  })}
              />
            </label>
            <label class="field checkbox-field">
              <input type="checkbox" bind:checked={selected.style.bold} onchange={commit} />
              <span>Bold</span>
            </label>
          </div>
          <div class="field-row">
            <label class="field checkbox-field">
              <input
                type="checkbox"
                checked={selected.style.subscript}
                onchange={(e) => {
                  selected!.style.subscript = e.currentTarget.checked
                  if (selected!.style.subscript) selected!.style.superscript = false
                  commit()
                }}
              />
              <span>Subscript</span>
            </label>
            <label class="field checkbox-field">
              <input
                type="checkbox"
                checked={selected.style.superscript}
                onchange={(e) => {
                  selected!.style.superscript = e.currentTarget.checked
                  if (selected!.style.superscript) selected!.style.subscript = false
                  commit()
                }}
              />
              <span>Superscript</span>
            </label>
          </div>
          <div class="field-row">
            <label class="field">
              <span>Align</span>
              <select class="select" bind:value={selected.style.align} onchange={commit}>
                <option value="left">Left</option>
                <option value="center">Center</option>
                <option value="right">Right</option>
              </select>
            </label>
            <label class="field">
              <span>Vertical</span>
              <select class="select" bind:value={selected.style.verticalAlign} onchange={commit}>
                <option value="top">Top</option>
                <option value="middle">Middle</option>
                <option value="bottom">Bottom</option>
              </select>
            </label>
          </div>
          <label class="field color-field">
            <span>Colour</span>
            <input type="color" value={selected.style.color || '#111827'} oninput={(e) => setColor(selected!, 'color', e.currentTarget.value)} />
          </label>
        {:else if selected.type === 'barcode'}
          <label class="field">
            <span>Symbology</span>
            <select
              class="select"
              value={selected.barcode!.symbology}
              onchange={(e) => setBarcodeSymbology(e.currentTarget.value)}
            >
              <optgroup label="1D">
                {#each barcodeOptions.filter((def) => def.group === '1D') as def (def.id)}
                  <option value={def.id}>{def.label}</option>
                {/each}
              </optgroup>
              <optgroup label="2D">
                {#each barcodeOptions.filter((def) => def.group === '2D') as def (def.id)}
                  <option value={def.id}>{def.label}</option>
                {/each}
              </optgroup>
            </select>
          </label>
          <label class="field">
            <span>Data</span>
            <input
              class="input"
              bind:value={selected.barcode!.data}
              oninput={() => {
                barcodeNote = ''
                commit()
              }}
            />
          </label>
          {#if selected.barcode!.symbology === 'qr'}
            <label class="field">
              <span>Error correction</span>
              <select
                class="select"
                value={selected.barcode!.errorCorrection ?? 'M'}
                onchange={(e) => {
                  selected!.barcode!.errorCorrection = e.currentTarget.value as 'L' | 'M' | 'Q' | 'H'
                  commit()
                }}
              >
                <option value="L">L — recovers ~7%</option>
                <option value="M">M — recovers ~15% (default)</option>
                <option value="Q">Q — recovers ~25%</option>
                <option value="H">H — recovers ~30%</option>
              </select>
            </label>
          {/if}
          <p class="binding-hint">{barcodeDef(selected.barcode!.symbology).rule}</p>
          {#if selected.binding?.field}
            <p class="binding-hint">
              Bound field <strong>{selected.binding.field}</strong> · value:
              <code>{barcodeValue(selected) || 'empty'}</code>
            </p>
          {/if}
          {#if barcodeIssue}
            <p class="barcode-error">{barcodeIssue}</p>
          {/if}
          {#if barcodeNote}
            <p class="barcode-note">{barcodeNote}</p>
          {/if}
          <label class="field checkbox-field">
            <input type="checkbox" bind:checked={selected.barcode!.showText} onchange={commit} />
            <span>Show human-readable text</span>
          </label>
          {#if selected.barcode!.symbology !== 'qr' && selected.barcode!.symbology !== 'datamatrix' && selected.barcode!.symbology !== 'pdf417' && selected.barcode!.symbology !== 'aztec'}
            <div class="field-row">
              <label class="field">
                <span>Text size (mm)</span>
                <input
                  class="input"
                  type="number"
                  min="0"
                  step="0.1"
                  value={selected.barcode!.textSizeMm ?? 0}
                  oninput={(e) => {
                    selected!.barcode!.textSizeMm = Number(e.currentTarget.value) || 0
                    commit()
                  }}
                />
              </label>
              <label class="field">
                <span>Text offset (mm)</span>
                <input
                  class="input"
                  type="number"
                  step="0.1"
                  value={selected.barcode!.textOffsetMm ?? 0}
                  oninput={(e) => {
                    selected!.barcode!.textOffsetMm = Number(e.currentTarget.value) || 0
                    commit()
                  }}
                />
              </label>
            </div>
            {#if selected.barcode!.symbology === 'ean13' || selected.barcode!.symbology === 'ean8' || selected.barcode!.symbology === 'upca'}
              <label class="field">
                <span>Guard bar extension (mm)</span>
                <input
                  class="input"
                  type="number"
                  min="0"
                  step="0.1"
                  value={selected.barcode!.guardBarHeightMm ?? 0}
                  oninput={(e) => {
                    selected!.barcode!.guardBarHeightMm = Number(e.currentTarget.value) || 0
                    commit()
                  }}
                />
              </label>
            {/if}
          {/if}
        {:else if selected.type === 'rect' || selected.type === 'ellipse'}
          <label class="field">
            <span>Shape</span>
            <select
              class="select"
              value={selected.shape ?? (selected.type === 'ellipse' ? 'ellipse' : 'rect')}
              onchange={(e) => {
                selected!.type = 'rect'
                selected!.shape = e.currentTarget.value
                commit()
              }}
            >
              <option value="rect">Rectangle</option>
              <option value="roundRect">Rounded rectangle</option>
              <option value="ellipse">Ellipse / circle</option>
              <option value="triangle">Triangle</option>
              <option value="rightTriangle">Right triangle</option>
              <option value="diamond">Diamond</option>
              <option value="pentagon">Pentagon</option>
              <option value="hexagon">Hexagon</option>
              <option value="octagon">Octagon</option>
              <option value="star">Star</option>
              <option value="arrowRight">Arrow right</option>
              <option value="arrowLeft">Arrow left</option>
              <option value="arrowUp">Arrow up</option>
              <option value="arrowDown">Arrow down</option>
              <option value="parallelogram">Parallelogram</option>
              <option value="trapezoid">Trapezoid</option>
              <option value="cross">Cross</option>
              <option value="cylinder">Cylinder</option>
            </select>
          </label>
          <div class="field-row">
            <label class="field color-field">
              <span>Fill</span>
              <input type="color" value={selected.style.fill || '#ffffff'} oninput={(e) => setColor(selected!, 'fill', e.currentTarget.value)} />
            </label>
            <label class="field color-field">
              <span>Stroke</span>
              <input type="color" value={selected.style.stroke || '#111827'} oninput={(e) => setColor(selected!, 'stroke', e.currentTarget.value)} />
            </label>
          </div>
          <div class="field-row">
            <label class="field">
              <span>Stroke width (mm)</span>
              <input class="input" type="number" min="0" step="0.05" bind:value={selected.style.strokeWidthMm} oninput={commit} />
            </label>
            <label class="field">
              <span>Stroke style</span>
              <select
                class="select"
                value={selected.style.lineStyle ?? 'solid'}
                onchange={(e) => {
                  selected!.style.lineStyle = e.currentTarget.value as
                    | 'solid'
                    | 'dash'
                    | 'dot'
                    | 'dashdot'
                  commit()
                }}
              >
                <option value="solid">Solid</option>
                <option value="dash">Dash</option>
                <option value="dot">Dot</option>
                <option value="dashdot">Dash-dot</option>
              </select>
            </label>
          </div>
          {#if (selected.shape ?? '') === 'roundRect'}
            <label class="field">
              <span>Corner radius (mm)</span>
              <input class="input" type="number" min="0" step="0.5" value={selected.style.cornerRadiusMm ?? 3} oninput={(e) => { selected!.style.cornerRadiusMm = Number(e.currentTarget.value); commit() }} />
            </label>
          {/if}
        {:else if selected.type === 'line'}
          <label class="field color-field">
            <span>Stroke</span>
            <input type="color" value={selected.style.stroke || '#111827'} oninput={(e) => setColor(selected!, 'stroke', e.currentTarget.value)} />
          </label>
          <div class="field-row">
            <label class="field">
              <span>Stroke width (mm)</span>
              <input class="input" type="number" min="0.05" step="0.05" bind:value={selected.style.strokeWidthMm} oninput={commit} />
            </label>
            <label class="field">
              <span>Line style</span>
              <select
                class="select"
                value={selected.style.lineStyle ?? 'solid'}
                onchange={(e) => {
                  selected!.style.lineStyle = e.currentTarget.value as
                    | 'solid'
                    | 'dash'
                    | 'dot'
                    | 'dashdot'
                  commit()
                }}
              >
                <option value="solid">Solid</option>
                <option value="dash">Dash</option>
                <option value="dot">Dot</option>
                <option value="dashdot">Dash-dot</option>
              </select>
            </label>
          </div>
          <div class="field-row">
            <label class="field">
              <span>Start arrow</span>
              <select
                class="select"
                value={selected.style.startArrow ?? 'none'}
                onchange={(e) => {
                  selected!.style.startArrow = e.currentTarget.value as
                    | 'none'
                    | 'arrow'
                    | 'triangle'
                    | 'circle'
                  commit()
                }}
              >
                <option value="none">None</option>
                <option value="arrow">Open arrow</option>
                <option value="triangle">Filled triangle</option>
                <option value="circle">Circle</option>
              </select>
            </label>
            <label class="field">
              <span>End arrow</span>
              <select
                class="select"
                value={selected.style.endArrow ?? 'none'}
                onchange={(e) => {
                  selected!.style.endArrow = e.currentTarget.value as
                    | 'none'
                    | 'arrow'
                    | 'triangle'
                    | 'circle'
                  commit()
                }}
              >
                <option value="none">None</option>
                <option value="arrow">Open arrow</option>
                <option value="triangle">Filled triangle</option>
                <option value="circle">Circle</option>
              </select>
            </label>
          </div>
        {:else if selected.type === 'table'}
          <div class="table-summary">
            <span>{selected.table?.rows.length ?? 0} rows × {selected.table?.columns.length ?? 0} columns</span>
          </div>
          <div class="image-actions">
            <button class="image-btn" onclick={() => ontableedit?.(selected!.id)}>Edit cells…</button>
          </div>
          <div class="field-row">
            <label class="field">
              <span>Font</span>
              <select
                class="select"
                value={selected.style.fontFamily ?? 'Noto Sans'}
                onchange={(e) => {
                  selected!.style.fontFamily = e.currentTarget.value
                  commit()
                }}
              >
                {#each fonts as font}
                  <option value={font}>{font}</option>
                {/each}
              </select>
            </label>
            <label class="field">
              <span>Font size (pt)</span>
              <input
                class="input"
                type="number"
                min="4"
                step="0.5"
                value={selected.style.fontSizePt ?? 8}
                oninput={(e) => {
                  selected!.style.fontSizePt = Number(e.currentTarget.value)
                  commit()
                }}
                onwheel={(e) =>
                  wheelAdjust(e, selected!.style.fontSizePt ?? 8, 4, 200, 0.5, (value) => {
                    selected!.style.fontSizePt = value
                    commit()
                  })}
              />
            </label>
          </div>
          <div class="field-row">
            <label class="field">
              <span>Header rows</span>
              <input
                class="input"
                type="number"
                min="0"
                max={selected.table?.rows.length ?? 0}
                value={selected.table?.headerRows ?? 0}
                oninput={(e) => {
                  if (!selected?.table) return
                  selected.table.headerRows = Math.max(0, Number(e.currentTarget.value))
                  commit()
                }}
              />
            </label>
            <label class="field">
              <span>Border (mm)</span>
              <input
                class="input"
                type="number"
                min="0.05"
                step="0.05"
                value={selected.table?.borderWidthMm ?? 0.2}
                oninput={(e) => {
                  if (!selected?.table) return
                  selected.table.borderWidthMm = Number(e.currentTarget.value)
                  commit()
                }}
              />
            </label>
          </div>
          <label class="field">
            <span>Cell padding (mm)</span>
            <input
              class="input"
              type="number"
              min="0"
              step="0.1"
              value={selected.table?.cellPaddingMm ?? 1}
              oninput={(e) => {
                if (!selected?.table) return
                selected.table.cellPaddingMm = Number(e.currentTarget.value)
                commit()
              }}
            />
          </label>
          <p class="binding-hint">Double-click the table on canvas, or use Edit cells, to edit text.</p>
        {:else if selected.type === 'image'}
          <label class="field">
            <span>Fit</span>
            <select class="select" bind:value={selected.style.imageFit} onchange={commit}>
              <option value="contain">Contain (keep ratio)</option>
              <option value="cover">Cover (crop)</option>
              <option value="stretch">Stretch</option>
            </select>
          </label>
          <div class="image-actions">
            <button class="image-btn" onclick={pickImage}>{selected.src ? 'Replace image…' : 'Choose image…'}</button>
            {#if selected.src}
              <button class="image-btn" onclick={clearImage}>Clear</button>
            {/if}
          </div>
          {#if selected.src}
            <img class="image-thumb" src={selected.src} alt="" />
          {/if}
          <p class="binding-hint">Images are embedded in the .sld file as data URLs.</p>
        {/if}
      </section>
    {:else if group}
      <section class="section">
        <div class="section-head">
          <h3>Group</h3>
          <div class="row-actions">
            <button class="icon-btn" title="Ungroup objects" onclick={() => onungroup?.()}>
              <Ungroup size={15} />
            </button>
          </div>
        </div>
        <label class="field">
          <span>Name</span>
          <input
            class="input"
            value={group.name}
            oninput={(e) => {
              if (!group) return
              group.name = e.currentTarget.value
              commit()
            }}
          />
        </label>
        <p class="binding-hint">
          {template?.elements.filter((e) => e.groupId === group.id).length} objects move, lock and hide together.
          Use Layers to expand members.
        </p>
      </section>
    {:else}
      <section class="section empty">
        <p>Select an object on the canvas to edit its properties.</p>
      </section>
    {/if}
  </div>
</aside>

<style>
  .inspector {
    display: flex;
    flex-direction: column;
    min-height: 0;
    height: 100%;
    background: var(--bg-panel);
  }
  .panel-head {
    height: 38px;
    display: flex;
    align-items: center;
    padding: 0 12px;
    font-size: var(--font-size-small);
    font-weight: 650;
    color: var(--text-secondary);
    border-bottom: 1px solid var(--border-default);
    background: var(--bg-subtle);
  }
  .panel-scroll {
    overflow: auto;
    padding: 8px 10px 20px;
  }
  .section {
    padding: 6px 2px 12px;
    border-bottom: 1px solid var(--border-default);
  }
  .section:last-child {
    border-bottom: 0;
  }
  .section h3 {
    margin: 4px 0 8px;
    font-size: var(--font-size-small);
    color: var(--text-secondary);
    font-weight: 650;
  }
  .section-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }
  .row-actions {
    display: flex;
    gap: 4px;
  }
  .field {
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin-bottom: 8px;
    min-width: 0;
  }
  .field > span {
    font-size: var(--font-size-caption);
    color: var(--text-muted);
  }
  .field-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
  }
  .input,
  .select {
    width: 100%;
    min-width: 0;
    height: 30px;
    padding: 0 7px;
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-md);
    background: var(--bg-app);
    color: var(--text-primary);
    outline: none;
  }
  .input:focus,
  .select:focus {
    border-color: var(--accent-base);
    box-shadow: 0 0 0 2px var(--accent-soft);
  }
  .input:disabled {
    color: var(--text-muted);
    background: var(--bg-subtle);
  }
  .checkbox-field {
    flex-direction: row;
    align-items: center;
    height: 30px;
    gap: 6px;
    font-size: var(--font-size-small);
    color: var(--text-secondary);
  }
  .checkbox-field input {
    accent-color: var(--accent-base);
  }
  .color-field {
    display: grid;
    grid-template-columns: 1fr 42px;
    align-items: center;
  }
  .color-field span {
    grid-column: 1;
  }
  .color-field input {
    grid-column: 2;
    width: 42px;
    height: 30px;
    padding: 2px;
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-md);
    background: var(--bg-app);
  }
  .icon-btn {
    width: 26px;
    height: 26px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border: 1px solid transparent;
    border-radius: var(--radius-md);
    background: transparent;
    color: var(--text-secondary);
    cursor: pointer;
  }
  .icon-btn:hover {
    background: var(--bg-hover);
  }
  .icon-btn.danger:hover {
    color: var(--danger-base);
    background: var(--danger-soft);
  }
  .table-summary {
    padding: 6px 8px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-md);
    background: var(--bg-app);
    color: var(--text-muted);
    font-size: 11px;
  }
  .image-actions {
    display: flex;
    gap: 6px;
    margin: 8px 0;
  }
  .image-btn {
    flex: 1;
    height: 28px;
    padding: 0 10px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-md);
    background: var(--bg-panel);
    color: var(--text-primary);
    font-size: 11.5px;
    cursor: pointer;
  }
  .image-btn:hover {
    background: var(--bg-hover);
    border-color: var(--border-strong);
  }
  .image-thumb {
    max-width: 100%;
    max-height: 120px;
    margin-bottom: 6px;
    border: 1px solid var(--border-default);
    border-radius: var(--radius-sm);
    background: #fff;
    object-fit: contain;
  }
  .layout-label {
    margin: 4px 0 6px;
    color: var(--text-muted);
    font-size: 10.5px;
    font-weight: 600;
  }
  .binding-hint {
    margin: -3px 0 8px;
    color: var(--text-muted);
    font-size: 10.5px;
    line-height: 1.4;
  }
  .metadata-summary {
    align-self: flex-start;
    margin-top: -2px;
    padding: 0;
    border: 0;
    background: transparent;
    color: var(--text-muted);
    font-size: 10.5px;
    cursor: pointer;
    text-align: left;
    text-decoration: underline dotted;
    text-underline-offset: 2px;
  }
  .metadata-summary:hover {
    color: var(--accent-base);
  }
  .barcode-error {
    margin: 0;
    color: var(--danger-base);
    font-size: 11px;
    line-height: 1.4;
  }
  .barcode-note {
    margin: 0;
    color: var(--accent-base);
    font-size: 11px;
    line-height: 1.4;
  }
  .binding-hint strong {
    color: var(--accent-base);
    font-weight: 600;
  }
  .empty p {
    margin: 10px 2px;
    color: var(--text-muted);
    font-size: var(--font-size-small);
    line-height: 1.5;
  }
</style>
