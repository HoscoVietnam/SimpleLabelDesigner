import sampleTemplateJson from './sample-template.json'
import samplePreviewUrl from '../assets/sample-preview.png'
import type {
  APIInfo,
  AppInfo,
  BatchPrintCheck,
  BatchResult,
  Connector,
  DataSource,
  DataTable,
  ImageAsset,
  DraftInfo,
  PagePreview,
  PrinterCodeFile,
  PrinterCodeImport,
  SaveAsResult,
  Preview,
  PrintCheck,
  PrintRecord,
  PrintResult,
  PrinterProfile,
  Template,
  TemplateLibraryItem,
  ValidationIssue,
} from './types'

export interface AppApi {
  GetAppInfo(): Promise<AppInfo>
  GetTemplate(): Promise<Template>
  ResetTemplate(): Promise<Template>
  NewTemplate(): Promise<Template>
  SaveTemplate(template: Template): Promise<Template>
  SaveTemplateAs(template: Template): Promise<SaveAsResult | null>
  ImportImageFile(): Promise<ImageAsset | null>
  ReadPrinterCodeFile(): Promise<PrinterCodeFile | null>
  ParsePrinterCode(code: string, format: string): Promise<PrinterCodeImport>
  ListFonts(): Promise<string[]>
  RenderPreview(template: Template, data: Record<string, unknown> | null): Promise<Preview>
  RenderPreviewAt(template: Template, data: Record<string, unknown> | null, index: number): Promise<Preview>
  RenderPagePreview(template: Template, data: Record<string, unknown> | null): Promise<PagePreview>
  RenderPagePreviewAt(template: Template, data: Record<string, unknown> | null, index: number): Promise<PagePreview>
  SetWindowTitle(name: string): Promise<void>
  SetDirty(dirty: boolean): Promise<void>
  ConfirmClose(): Promise<void>
  GetPrinterProfiles(): Promise<PrinterProfile[]>
  SavePrinterProfile(profile: PrinterProfile): Promise<PrinterProfile>
  ResetPrinterProfile(id: string): Promise<PrinterProfile>
  DeletePrinterProfile(id: string): Promise<void>
  TestPrinterConnection(address: string): Promise<void>
  GetDefaultPrinter(): Promise<string>
  SetDefaultPrinter(id: string): Promise<void>
  OpenConfigFolder(): Promise<void>
  PrintTemplate(template: Template, printerId: string, address: string, copies: number, data: Record<string, unknown> | null): Promise<PrintResult>
  PrintTemplateAt(template: Template, printerId: string, address: string, copies: number, data: Record<string, unknown> | null, index: number): Promise<PrintResult>
  PrintBatch(template: Template, printerId: string, address: string, copies: number, rows: Record<string, unknown>[]): Promise<BatchResult>
  CheckPrint(template: Template, data: Record<string, unknown> | null): Promise<PrintCheck>
  CheckPrintAt(template: Template, data: Record<string, unknown> | null, index: number): Promise<PrintCheck>
  CheckPrintBatch(template: Template, rows: Record<string, unknown>[]): Promise<BatchPrintCheck>
  CancelPrint(): Promise<void>
  GetPrintHistory(): Promise<PrintRecord[]>
  ClearPrintHistory(): Promise<void>
  ImportDataFile(): Promise<DataTable | null>
  QuerySQLServer(server: string, database: string, user: string, password: string, query: string, encrypt: boolean): Promise<DataTable>
  QuerySQLite(path: string, query: string): Promise<DataTable>
  PickSQLiteFile(): Promise<string>
  GetDataSources(): Promise<DataSource[]>
  SaveSQLServerSource(id: string, name: string, server: string, database: string, user: string, password: string, query: string, encrypt: boolean): Promise<DataSource>
  QuerySavedSQLServer(id: string, query: string): Promise<DataTable>
  DeleteDataSource(id: string): Promise<void>
  OpenTemplateFile(): Promise<Template | null>
  OpenTemplatePath(path: string): Promise<Template | null>
  GetTemplateFolder(): Promise<string>
  SetTemplateFolder(path: string): Promise<string>
  BrowseTemplateFolder(): Promise<string>
  ListTemplateLibrary(): Promise<TemplateLibraryItem[]>
  ExportTemplateFile(template: Template): Promise<string>
  ExportPage(template: Template, data: Record<string, unknown> | null, format: 'png' | 'jpeg' | 'svg' | 'pdf'): Promise<string>
  ExportPageAt(template: Template, data: Record<string, unknown> | null, format: 'png' | 'jpeg' | 'svg' | 'pdf', index: number): Promise<string>
  ExportPages(template: Template, rows: Record<string, unknown>[], format: 'png' | 'jpeg' | 'svg' | 'pdf'): Promise<string>
  ExportPagesRange(template: Template, rows: Record<string, unknown>[], format: 'png' | 'jpeg' | 'svg' | 'pdf', start: number, end: number): Promise<string>
  GetAPIInfo(): Promise<APIInfo>
  SetAPIEnabled(enabled: boolean): Promise<void>
  GetConnectors(): Promise<Connector[]>
  SaveConnector(connector: Connector): Promise<Connector>
  DeleteConnector(id: string): Promise<void>
  RunConnectorNow(id: string): Promise<string>
  ValidateTemplate(template: Template, data: Record<string, unknown> | null, index: number): Promise<ValidationIssue[]>
  SaveDraft(template: Template): Promise<void>
  LoadDraft(): Promise<DraftInfo | null>
  ClearDraft(): Promise<void>
}

const sampleTemplate = sampleTemplateJson as unknown as Template

function browserPrinters(): PrinterProfile[] {
  return [
    {
      id: 'zebra-zpl-203',
      name: 'Zebra / ZPL native (203 dpi)',
      protocol: 'zpl',
      mode: 'native',
      address: '127.0.0.1:9100',
      dpi: 203,
      widthMm: 100,
      heightMm: 150,
      darkness: 15,
      speed: 4,
      offsetXMm: 0,
      offsetYMm: 0,
      gapMm: 2,
      mediaType: 'gap',
      builtIn: true,
    },
    {
      id: 'xprinter-tspl-203',
      name: 'TSPL / native + fallback (203 dpi)',
      protocol: 'tspl',
      mode: 'native',
      address: '127.0.0.1:9100',
      dpi: 203,
      widthMm: 100,
      heightMm: 150,
      darkness: 8,
      speed: 4,
      offsetXMm: 0,
      offsetYMm: 0,
      gapMm: 2,
      mediaType: 'gap',
      builtIn: true,
    },
    {
      id: 'zebra-zpl-203-raster',
      name: 'Zebra / ZPL raster (exact preview)',
      protocol: 'zpl',
      mode: 'raster',
      address: '127.0.0.1:9100',
      dpi: 203,
      widthMm: 100,
      heightMm: 150,
      darkness: 15,
      speed: 4,
      offsetXMm: 0,
      offsetYMm: 0,
      gapMm: 2,
      mediaType: 'gap',
      builtIn: true,
    },
  ]
}

function clone<T>(value: T): T {
  return structuredClone(value)
}

let mockApiEnabled = false

const mockApi: AppApi = {
  async GetAppInfo() {
    return {
      name: 'SLD',
      company: 'CORESYSTEM VN',
      product: 'Simple Label Designer',
      version: '1.2.0',
      copyright: 'Copyright © 2026 CORESYSTEM VN',
      website: 'https://coresystem.vn',
      email: 'support@coresystem.vn',
      platform: 'browser',
      uiLanguage: 'en',
      theme: 'light',
      storage: 'browser',
    }
  },
  async GetTemplate() {
    return clone(sampleTemplate)
  },
  async ResetTemplate() {
    return clone(sampleTemplate)
  },
  async NewTemplate() {
    const next = clone(sampleTemplate)
    next.id = `tpl_browser_${Date.now()}`
    next.name = 'Untitled'
    next.version = 1
    next.size = { widthMm: 150, heightMm: 100 }
    next.layout = {
      media: 'label',
      orientation: 'landscape',
      mediaWidthMm: 0,
      mediaHeightMm: 0,
      margin: { top: 0, right: 0, bottom: 0, left: 0 },
      columns: 1,
      rows: 1,
      gapXMm: 0,
      gapYMm: 0,
    }
    next.groups = []
    next.elements = []
    return next
  },
  async ImportImageFile() {
    return null as ImageAsset | null
  },
  async ReadPrinterCodeFile() {
    return {
      code: '^XA\n^PW480\n^LL320\n^FO24,24^A0N,40,40^FDHello from ZPL^FS\n^XZ',
      name: 'sample.zpl',
      format: 'zpl',
    }
  },
  async ParsePrinterCode(_code: string, format: string) {
    return {
      template: clone(sampleTemplate),
      format: format === 'auto' || !format ? 'zpl' : format,
      warnings: [],
    }
  },
  async ListFonts() {
    return ['Noto Sans', 'Arial', 'Georgia', 'Segoe UI', 'Times New Roman']
  },
  async SaveTemplate(template: Template) {
    const next = clone(template)
    next.version = Math.max(1, next.version) + 1
    return next
  },
  async SaveTemplateAs(template: Template) {
    const next = clone(template)
    next.version = 1
    return { template: next, path: `${next.name || 'label'}.sld` }
  },
  async RenderPreview(template: Template) {
    return this.RenderPreviewAt(template, null, 0)
  },
  async RenderPreviewAt(template: Template) {
    return {
      dataUrl: samplePreviewUrl,
      widthPx: 799,
      heightPx: 1199,
      dpi: template.dpi,
      renderMs: 0,
    }
  },
  async RenderPagePreview(template: Template) {
    return this.RenderPagePreviewAt(template, null, 0)
  },
  async RenderPagePreviewAt(template: Template) {
    return {
      dataUrl: samplePreviewUrl,
      widthPx: 799,
      heightPx: 1199,
      dpi: template.dpi,
      mediaWidthMm: template.layout?.mediaWidthMm || template.size.widthMm,
      mediaHeightMm: template.layout?.mediaHeightMm || template.size.heightMm,
      columns: template.layout?.columns || 1,
      rows: template.layout?.rows || 1,
    }
  },
  async SetWindowTitle() {
    // Browser preview has no native window to retitle.
  },
  async SetDirty() {
    // Browser preview keeps dirty state locally.
  },
  async ConfirmClose() {
    // Browser preview has no native window.
  },
  async GetPrinterProfiles() {
    return clone(browserPrinters())
  },
  async SavePrinterProfile(profile: PrinterProfile) {
    return clone(profile)
  },
  async ResetPrinterProfile(id: string) {
    return clone(browserPrinters().find((p) => p.id === id) ?? browserPrinters()[0])
  },
  async DeletePrinterProfile() {
    // Browser preview keeps printer profiles in memory only.
  },
  async TestPrinterConnection() {
    await new Promise((resolve) => setTimeout(resolve, 200))
  },
  async GetDefaultPrinter() {
    return 'zebra-zpl-203'
  },
  async SetDefaultPrinter() {
    // Browser preview keeps defaults in memory only.
  },
  async OpenConfigFolder() {
    // Browser preview has no config folder.
  },
  async PrintTemplate(template: Template, printerId: string, address: string, copies: number, data: Record<string, unknown> | null) {
    return this.PrintTemplateAt(template, printerId, address, copies, data, 0)
  },
  async PrintTemplateAt(_template: Template, printerId: string, address: string, copies: number) {
    await new Promise((resolve) => setTimeout(resolve, 250))
    return {
      printerId,
      protocol: printerId.includes('tspl') ? 'tspl' : 'zpl',
      address: address || '127.0.0.1:9100',
      bytes: 120000,
      copies,
    }
  },
  async PrintBatch(_template: Template, _printerId: string, _address: string, _copies: number, rows: Record<string, unknown>[]) {
    await new Promise((resolve) => setTimeout(resolve, 400))
    return {
      jobs: rows.length,
      bytes: rows.length * 24000,
      errors: [],
    }
  },
  async CheckPrint(template: Template, data: Record<string, unknown> | null) {
    return this.CheckPrintAt(template, data, 0)
  },
  async CheckPrintAt(_template: Template, _data: Record<string, unknown> | null) {
    return { duplicate: false }
  },
  async CheckPrintBatch(_template: Template, _rows: Record<string, unknown>[]) {
    return { total: _rows.length, duplicateCount: 0, printedCount: 0 }
  },
  async CancelPrint() {
    // browser preview has no printer queue
  },
  async GetPrintHistory() {
    return [] as PrintRecord[]
  },
  async ClearPrintHistory() {
    // browser preview has no history
  },
  async GetDataSources() {
    return [] as DataSource[]
  },
  async SaveSQLServerSource(id: string, name: string, server: string, database: string, user: string, password: string, query: string, encrypt: boolean) {
    return {
      id: id || `ds_${Date.now()}`,
      name,
      kind: 'sqlserver',
      server,
      database,
      username: user,
      query,
      hasPassword: Boolean(password),
      encrypt,
      updatedAt: new Date().toISOString(),
    }
  },
  async QuerySavedSQLServer(_id: string, _query: string) {
    await new Promise((resolve) => setTimeout(resolve, 250))
    return {
      name: 'saved-connection',
      columns: ['OrderNo', 'Customer', 'Qty'],
      rows: [{ OrderNo: 'SO-2001', Customer: 'Saved User', Qty: 2 }],
    }
  },
  async DeleteDataSource() {
    // Browser preview is stateless.
  },
  async GetConnectors() {
    return [] as Connector[]
  },
  async SaveConnector(connector: Connector) {
    return { ...connector, id: connector.id || `conn_${Date.now()}` }
  },
  async DeleteConnector() {
    // stateless browser preview
  },
  async RunConnectorNow() {
    return 'browser preview: skipped'
  },
  async GetAPIInfo() {
    return {
      url: 'http://127.0.0.1:7465',
      token: 'browser-demo-token',
      running: mockApiEnabled,
      enabled: mockApiEnabled,
    }
  },
  async SetAPIEnabled(enabled: boolean) {
    mockApiEnabled = enabled
  },
  async OpenTemplateFile() {
    return clone(sampleTemplate)
  },
  async OpenTemplatePath() {
    return clone(sampleTemplate)
  },
  async GetTemplateFolder() {
    return 'templates'
  },
  async SetTemplateFolder(path: string) {
    return path
  },
  async BrowseTemplateFolder() {
    return 'templates'
  },
  async ListTemplateLibrary() {
    return [] as TemplateLibraryItem[]
  },
  async ExportTemplateFile(template: Template) {
    return `${template.name || 'label'}.sld`
  },
  async ExportPage(template: Template, data: Record<string, unknown> | null, format: 'png' | 'jpeg' | 'svg' | 'pdf') {
    return this.ExportPageAt(template, data, format, 0)
  },
  async ExportPageAt(template: Template, _data: Record<string, unknown> | null, format: 'png' | 'jpeg' | 'svg' | 'pdf') {
    return `${template.name || 'label'}.${format === 'jpeg' ? 'jpg' : format}`
  },
  async ExportPages(template: Template, _rows: Record<string, unknown>[], format: 'png' | 'jpeg' | 'svg' | 'pdf') {
    return format === 'pdf'
      ? `${template.name || 'label'}-all.pdf`
      : `${template.name || 'label'}-all-${format}.zip`
  },
  async ExportPagesRange(template: Template, _rows: Record<string, unknown>[], format: 'png' | 'jpeg' | 'svg' | 'pdf', start: number, end: number) {
    return format === 'pdf'
      ? `${template.name || 'label'}-${start}-${end}.pdf`
      : `${template.name || 'label'}-${start}-${end}-${format}.zip`
  },
  async ImportDataFile() {
    await new Promise((resolve) => setTimeout(resolve, 200))
    return {
      name: 'sample-orders',
      columns: ['order', 'customer', 'qty', 'lot'],
      rows: [
        { order: 'SO-0001', customer: 'Nguyễn Văn A', qty: 12, lot: 'A26-001' },
        { order: 'SO-0002', customer: 'Trần Thị B', qty: 4, lot: 'A26-002' },
        { order: 'SO-0003', customer: 'Lê Văn C', qty: 8, lot: 'A26-003' },
      ],
    }
  },
  async QuerySQLServer(server: string, database: string, _user = '', _password = '', _query = '', _encrypt = true) {
    await new Promise((resolve) => setTimeout(resolve, 300))
    return {
      name: database || server,
      columns: ['OrderNo', 'Customer', 'Qty', 'Lot'],
      rows: [
        { OrderNo: 'SO-1001', Customer: 'Nguyễn Văn A', Qty: 12, Lot: 'A26-001' },
        { OrderNo: 'SO-1002', Customer: 'Trần Thị B', Qty: 4, Lot: 'A26-002' },
      ],
    }
  },
  async QuerySQLite(_path: string, _query: string) {
    await new Promise((resolve) => setTimeout(resolve, 200))
    return {
      name: 'cmdb_assets',
      columns: ['asset_tag', 'hostname', 'serial', 'model', 'cpu', 'ram_gb', 'disk_gb', 'os', 'owner', 'location', 'status', 'notes', 'updated_at'],
      rows: [
        {
          asset_tag: 'IT-0001',
          hostname: 'WS-HN-001',
          serial: 'SN-9F2A7C',
          model: 'Dell Latitude 5440',
          cpu: 'Intel Core i7-1355U',
          ram_gb: 16,
          disk_gb: 512,
          os: 'Windows 11 Pro',
          owner: 'Nguyễn Văn A',
          location: 'Tầng 5 · Hà Nội',
          status: 'In use',
          notes: 'Laptop cấp cho phòng Kỹ thuật.',
          updated_at: '2026-12-01',
        },
      ],
    }
  },
  async PickSQLiteFile() {
    return 'cmdb.sqlite'
  },
  async ValidateTemplate() {
    return [] as ValidationIssue[]
  },
  async SaveDraft() {
    // Browser preview keeps drafts in memory only.
  },
  async LoadDraft() {
    return null as DraftInfo | null
  },
  async ClearDraft() {
    // Browser preview keeps drafts in memory only.
  },
}

const wailsApi = (
  window as unknown as { go?: { main?: { App?: AppApi } } }
).go?.main?.App

export const isWails = Boolean(wailsApi)
export const api: AppApi = wailsApi ?? mockApi

export { sampleTemplate }
