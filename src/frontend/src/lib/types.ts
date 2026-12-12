export type ElementType = 'text' | 'richtext' | 'rect' | 'line' | 'ellipse' | 'barcode' | 'image' | 'table'

export interface LabelStyle {
  fontFamily?: string
  fontSizePt?: number
  bold?: boolean
  italic?: boolean
  align?: 'left' | 'center' | 'right'
  verticalAlign?: 'top' | 'middle' | 'bottom'
  color?: string
  fill?: string
  stroke?: string
  strokeWidthMm?: number
  imageFit?: 'contain' | 'cover' | 'stretch'
  cornerRadiusMm?: number
  lineStyle?: 'solid' | 'dash' | 'dot' | 'dashdot'
  startArrow?: 'none' | 'arrow' | 'triangle' | 'circle'
  endArrow?: 'none' | 'arrow' | 'triangle' | 'circle'
  subscript?: boolean
  superscript?: boolean
  underline?: boolean
  strikethrough?: boolean
  highlight?: string
  lineSpacing?: number
}

export type BarcodeSymbology =
  | 'code128'
  | 'code39'
  | 'code93'
  | 'ean13'
  | 'ean8'
  | 'upca'
  | 'upce'
  | 'gs1-128'
  | 'gs1databar'
  | 'gs1databarlimited'
  | 'itf'
  | 'itf14'
  | 'codabar'
  | 'qr'
  | 'datamatrix'
  | 'pdf417'
  | 'aztec'

export interface BarcodeSpec {
  symbology: BarcodeSymbology
  data: string
  showText?: boolean
  quietZoneMm?: number
  errorCorrection?: 'L' | 'M' | 'Q' | 'H'
  textSizeMm?: number
  textOffsetMm?: number
  guardBarHeightMm?: number
}

export interface LayerGroup {
  id: string
  name: string
  collapsed?: boolean
  hidden?: boolean
  locked?: boolean
}

export interface TextRun {
  text: string
  bold?: boolean
  italic?: boolean
  fontFamily?: string
  fontSizePt?: number
  color?: string
  subscript?: boolean
  superscript?: boolean
  underline?: boolean
  strikethrough?: boolean
  highlight?: string
}

export interface TableCell {
  text?: string
  runs?: TextRun[]
  binding?: { field: string }
  align?: 'left' | 'center' | 'right'
  verticalAlign?: 'top' | 'middle' | 'bottom'
  bold?: boolean
  fontFamily?: string
  fontSizePt?: number
  color?: string
  fill?: string
}

export interface TableRow {
  heightMm: number
  cells: TableCell[]
}

export interface TableSpec {
  columns: number[]
  rows: TableRow[]
  borderColor?: string
  borderWidthMm?: number
  cellPaddingMm?: number
  headerRows?: number
  headerAlign?: 'left' | 'center' | 'right'
  headerVerticalAlign?: 'top' | 'middle' | 'bottom'
  dataAlign?: 'left' | 'center' | 'right'
  dataVerticalAlign?: 'top' | 'middle' | 'bottom'
}

export interface LabelElement {
  id: string
  type: ElementType
  name?: string
  shape?: string
  x: number
  y: number
  w: number
  h: number
  rotation: number
  z: number
  hidden?: boolean
  locked?: boolean
  style: LabelStyle
  text?: string
  src?: string
  barcode?: BarcodeSpec
  binding?: { field: string }
  groupId?: string
  runs?: TextRun[]
  table?: TableSpec
  flipX?: boolean
  flipY?: boolean
}

export interface LabelMargin {
  top: number
  right: number
  bottom: number
  left: number
}

export interface LabelLayout {
  media: string
  orientation: 'portrait' | 'landscape'
  mediaWidthMm: number
  mediaHeightMm: number
  margin: LabelMargin
  columns: number
  rows: number
  gapXMm: number
  gapYMm: number
}

export interface DocumentMetadata {
  description?: string
  author?: string
  company?: string
  department?: string
  tags?: string[]
  revision?: string
  notes?: string
  createdAt?: string
  modifiedAt?: string
  custom?: Record<string, string>
}

export interface CodeRule {
  pattern?: string
  scope?: 'global' | 'template' | 'product' | 'lot'
  start?: number
  step?: number
  padding?: number
  reset?: 'never' | 'daily' | 'monthly' | 'yearly'
}

export interface SerialSettings {
  start?: number
  step?: number
  padding?: number
}

export interface Template {
  schemaVersion: number
  id: string
  name: string
  version: number
  size: { widthMm: number; heightMm: number }
  dpi: number
  layout?: LabelLayout
  metadata?: DocumentMetadata
  serial?: SerialSettings
  code?: CodeRule
  groups?: LayerGroup[]
  elements: LabelElement[]
}

export interface AppInfo {
  name: string
  company?: string
  product?: string
  version: string
  copyright?: string
  website?: string
  email?: string
  platform: string
  uiLanguage: string
  theme: string
  storage?: string
  workspacePath?: string
  configDir?: string
}

export interface SaveAsResult {
  template: Template
  path: string
}

export interface PrinterCodeFile {
  code: string
  name: string
  format: string
}

export interface PrinterCodeImport {
  template: Template
  format: string
  warnings: string[]
}

export interface ImageAsset {
  dataUrl: string
  name: string
  width: number
  height: number
}

export interface Preview {
  dataUrl: string
  widthPx: number
  heightPx: number
  dpi: number
  renderMs: number
}

export interface PrinterProfile {
  id: string
  name: string
  protocol: 'zpl' | 'tspl'
  mode: 'native' | 'raster'
  address: string
  dpi: number
  widthMm: number
  heightMm: number
  darkness: number
  speed: number
  offsetXMm: number
  offsetYMm: number
  gapMm: number
  mediaType: 'gap' | 'blackmark' | 'continuous'
  builtIn?: boolean
}

export interface PagePreview {
  dataUrl: string
  widthPx: number
  heightPx: number
  dpi: number
  mediaWidthMm: number
  mediaHeightMm: number
  columns: number
  rows: number
}

export interface PrintCheck {
  duplicate: boolean
  lastPrintedAt?: string
  lastPrinter?: string
}

export interface BatchPrintCheck {
  total: number
  duplicateCount: number
  printedCount: number
  duplicateRows?: number[]
  printedRows?: number[]
}

export interface PrintRecord {
  id: number
  templateId: string
  templateName: string
  printerId: string
  printedAt: string
  copies: number
  source: string
}

export interface PrintResult {
  printerId: string
  protocol: string
  address: string
  bytes: number
  copies: number
}

export interface TemplateLibraryItem {
  id: string
  name: string
  path: string
  modified: string
  size: number
  widthMm: number
  heightMm: number
  dpi: number
  thumbnail?: string
  error?: string
}

export interface DataTable {
  name: string
  columns: string[]
  rows: Record<string, unknown>[]
}

export interface FieldFormat {
  type?: 'string' | 'number' | 'date' | 'boolean' | 'concat' | ''
  trim?: boolean
  case?: 'upper' | 'lower' | 'title' | ''
  maxLength?: number
  prefix?: string
  suffix?: string
  default?: string
  decimals?: number | null
  thousands?: boolean
  decimalSeparator?: string
  dateInput?: string
  dateFormat?: string
  timezone?: string
  trueLabel?: string
  falseLabel?: string
  pattern?: string
  replacement?: string
  fields?: string[]
  separator?: string
}

export interface Connector {
  id: string
  name: string
  kind: 'file' | 'sql'
  enabled: boolean
  template: string
  printerId: string
  address: string
  intervalSeconds: number
  path: string
  sourceId: string
  query: string
  lastRun: string
  lastStatus: string
  watermarkColumn: string
  watermark: string
  formats?: Record<string, FieldFormat>
}

export interface DataSource {
  id: string
  name: string
  kind: string
  server: string
  database: string
  username: string
  query: string
  hasPassword?: boolean
  encrypt?: boolean
  updatedAt: string
}

export interface APIInfo {
  url: string
  token: string
  running: boolean
  enabled: boolean
}

export interface BatchResult {
  jobs: number
  bytes: number
  errors?: string[]
  cancelled?: boolean
}

export interface ValidationIssue {
  elementId: string
  elementName?: string
  severity: 'warning' | 'error'
  code: string
  message: string
}

export interface DraftInfo {
  template: Template
  savedAt: string
}
