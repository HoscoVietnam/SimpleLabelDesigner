import type { BarcodeSymbology } from './types'

export type BarcodeGroup = '1D' | '2D'

export interface BarcodeDef {
  id: BarcodeSymbology
  label: string
  group: BarcodeGroup
  common: boolean
  rule: string
  sample: string
}

export const BARCODE_DEFS: BarcodeDef[] = [
  { id: 'code128', group: '1D', common: true, label: 'Code 128', sample: 'SLD-000123', rule: 'Printable ASCII, variable length.' },
  { id: 'code39', group: '1D', common: true, label: 'Code 39', sample: 'SLD-000123', rule: '0-9, A-Z, space, - . $ / + %. Use uppercase; * is reserved.' },
  { id: 'ean13', group: '1D', common: true, label: 'EAN-13', sample: '123456789012', rule: '12 digits (check digit added automatically) or 13 digits with a valid check digit.' },
  { id: 'ean8', group: '1D', common: true, label: 'EAN-8', sample: '1234567', rule: '7 digits (check digit added automatically) or 8 digits with a valid check digit.' },
  { id: 'upca', group: '1D', common: true, label: 'UPC-A', sample: '012345678905', rule: '12 digits with a valid check digit.' },
  { id: 'code93', group: '1D', common: false, label: 'Code 93', sample: 'SLD-000123', rule: '0-9, A-Z, space, - . $ / + %. Use uppercase.' },
  { id: 'itf', group: '1D', common: false, label: 'ITF (Interleaved 2 of 5)', sample: '123456', rule: 'Digits only, even number of digits.' },
  { id: 'itf14', group: '1D', common: false, label: 'ITF-14 (EAN-14)', sample: '1234567890123', rule: '13 digits (check digit added automatically) or 14 digits with a valid check digit.' },
  { id: 'codabar', group: '1D', common: false, label: 'Codabar', sample: 'A123456A', rule: 'Digits and - $ : / . +, with optional A-D start/stop characters.' },
  { id: 'qr', group: '2D', common: true, label: 'QR Code', sample: 'https://sld.local/o/000123', rule: 'Text or URL, up to about 2,900 bytes.' },
  { id: 'datamatrix', group: '2D', common: true, label: 'Data Matrix', sample: 'SLD-000123', rule: 'Text, up to about 1,500 bytes.' },
  { id: 'pdf417', group: '2D', common: false, label: 'PDF417', sample: 'SLD-000123', rule: 'Text, up to about 1,800 bytes.' },
  { id: 'aztec', group: '2D', common: false, label: 'Aztec', sample: 'SLD-000123', rule: 'Text, up to about 1,900 bytes.' },
]

export const DEFAULT_BARCODE_IDS = BARCODE_DEFS.filter((def) => def.common).map((def) => def.id)

export function barcodeDef(id: string): BarcodeDef {
  return BARCODE_DEFS.find((def) => def.id === id) ?? BARCODE_DEFS[0]
}

export function barcodeSample(id: string): string {
  return barcodeDef(id).sample
}

function digitsOnly(value: string): boolean {
  return /^[0-9]+$/.test(value)
}

function eanCheckDigit(body: string): number {
  let sum = 0
  for (let i = 0; i < body.length; i++) {
    const digit = Number(body[body.length - 1 - i])
    sum += digit * (i % 2 === 0 ? 3 : 1)
  }
  return (10 - (sum % 10)) % 10
}

function validateGTIN(value: string, bodyLength: number, name: string): string | null {
  if (!digitsOnly(value)) return `${name} must contain digits only.`
  if (value.length === bodyLength) return null
  if (value.length === bodyLength + 1) {
    const expected = eanCheckDigit(value.slice(0, bodyLength))
    return Number(value[bodyLength]) === expected
      ? null
      : `${name} check digit is invalid; expected ${expected}.`
  }
  return `${name} needs ${bodyLength} digits, or ${bodyLength + 1} digits including the check digit.`
}

function utf8Length(value: string): number {
  return new TextEncoder().encode(value).length
}

export function validateBarcodeData(symbology: string, raw: string): string | null {
  const value = raw.trim()
  if (!value) return 'Barcode data is required.'
  switch (symbology) {
    case 'code128':
      return /^[\x20-\x7e]+$/.test(value) ? null : 'Code 128 supports printable ASCII only.'
    case 'code39':
    case 'code93':
      return /^[0-9A-Z \-.$/+%]+$/.test(value)
        ? null
        : 'Use 0-9, A-Z, space, - . $ / + %; do not use * and use uppercase letters.'
    case 'ean13':
      return validateGTIN(value, 12, 'EAN-13')
    case 'ean8':
      return validateGTIN(value, 7, 'EAN-8')
    case 'upca':
      return validateGTIN(value, 11, 'UPC-A')
    case 'itf':
      return digitsOnly(value) && value.length % 2 === 0
        ? null
        : 'ITF needs digits only and an even number of digits.'
    case 'itf14':
      return validateGTIN(value, 13, 'ITF-14')
    case 'codabar':
      return /^[A-Da-d]?[0-9\-$:/.+]+[A-Da-d]?$/.test(value)
        ? null
        : 'Codabar accepts digits and - $ : / . +, with optional A-D start/stop.'
    case 'qr':
      return utf8Length(value) <= 2953 ? null : 'QR payload is too long (maximum about 2,900 bytes).'
    case 'datamatrix':
      return utf8Length(value) <= 1555 ? null : 'Data Matrix payload is too long (maximum about 1,500 bytes).'
    case 'pdf417':
      return utf8Length(value) <= 1850 ? null : 'PDF417 payload is too long (maximum about 1,800 bytes).'
    case 'aztec':
      return utf8Length(value) <= 1914 ? null : 'Aztec payload is too long (maximum about 1,900 bytes).'
    default:
      return `Unknown symbology ${symbology}.`
  }
}
