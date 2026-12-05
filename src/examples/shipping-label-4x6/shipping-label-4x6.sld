{
  "schemaVersion": 2,
  "id": "tpl_shipping_4x6",
  "name": "shipping-label-4x6",
  "version": 1,
  "size": {
    "widthMm": 101.6,
    "heightMm": 152.4
  },
  "dpi": 203,
  "layout": {
    "media": "4x6",
    "orientation": "portrait",
    "mediaWidthMm": 101.6,
    "mediaHeightMm": 152.4,
    "margin": {
      "top": 0,
      "right": 0,
      "bottom": 0,
      "left": 0
    },
    "columns": 1,
    "rows": 1
  },
  "metadata": {
    "description": "Outbound shipping label for order and tracking data.",
    "author": "CORESYSTEM VN",
    "company": "CORESYSTEM VN",
    "department": "Label Engineering",
    "tags": [
      "shipping",
      "logistics",
      "tracking",
      "4x6",
      "portrait"
    ],
    "revision": "1",
    "notes": "Generic 4x6 label template with sample dataset.",
    "createdAt": "2026-12-05T00:00:00Z",
    "modifiedAt": "2026-12-05T00:00:00Z"
  },
  "elements": [
    {
      "id": "header",
      "type": "rect",
      "name": "Header",
      "x": 0,
      "y": 0,
      "w": 101.6,
      "h": 20,
      "rotation": 0,
      "z": 1,
      "style": {
        "fill": "#0f172a"
      }
    },
    {
      "id": "accent",
      "type": "rect",
      "name": "Accent",
      "x": 0,
      "y": 20,
      "w": 101.6,
      "h": 1.2,
      "rotation": 0,
      "z": 1,
      "style": {
        "fill": "#f59e0b"
      }
    },
    {
      "id": "title",
      "type": "text",
      "name": "Title",
      "x": 6,
      "y": 3,
      "w": 65,
      "h": 8,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 18,
        "bold": true,
        "align": "left",
        "verticalAlign": "top",
        "color": "#ffffff"
      },
      "text": "SHIPPING LABEL"
    },
    {
      "id": "subtitle",
      "type": "text",
      "name": "Subtitle",
      "x": 6,
      "y": 11,
      "w": 70,
      "h": 4,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 7,
        "bold": true,
        "align": "left",
        "verticalAlign": "top",
        "color": "#cbd5e1"
      },
      "text": "OUTBOUND LOGISTICS"
    },
    {
      "id": "ship_date",
      "type": "text",
      "name": "Ship date",
      "x": 70,
      "y": 4,
      "w": 26,
      "h": 5,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 7,
        "bold": true,
        "align": "right",
        "verticalAlign": "top",
        "color": "#ffffff"
      },
      "text": "{{ship_date}}"
    },
    {
      "id": "order_no",
      "type": "text",
      "name": "Order number",
      "x": 70,
      "y": 10,
      "w": 26,
      "h": 4,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 7,
        "bold": false,
        "align": "right",
        "verticalAlign": "top",
        "color": "#cbd5e1"
      },
      "text": "{{order_no}}"
    },
    {
      "id": "barcode",
      "type": "barcode",
      "name": "Tracking barcode",
      "x": 6,
      "y": 25,
      "w": 89.6,
      "h": 17,
      "rotation": 0,
      "z": 3,
      "style": {
        "color": "#111827"
      },
      "barcode": {
        "symbology": "code128",
        "data": "{{tracking_no}}",
        "showText": true
      }
    },
    {
      "id": "ship_to_label",
      "type": "text",
      "name": "Ship to label",
      "x": 6,
      "y": 46,
      "w": 40,
      "h": 4,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 7,
        "bold": true,
        "align": "left",
        "verticalAlign": "top",
        "color": "#64748b"
      },
      "text": "SHIP TO"
    },
    {
      "id": "customer",
      "type": "text",
      "name": "Customer",
      "x": 6,
      "y": 50,
      "w": 89,
      "h": 7,
      "rotation": 0,
      "z": 3,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 14,
        "bold": true,
        "align": "left",
        "verticalAlign": "top",
        "color": "#111827"
      },
      "text": "{{customer}}"
    },
    {
      "id": "address",
      "type": "text",
      "name": "Address",
      "x": 6,
      "y": 58,
      "w": 89,
      "h": 13,
      "rotation": 0,
      "z": 3,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 8.5,
        "bold": false,
        "align": "left",
        "verticalAlign": "top",
        "color": "#111827",
        "lineSpacing": 1.2
      },
      "text": "{{address}}"
    },
    {
      "id": "phone",
      "type": "text",
      "name": "Phone",
      "x": 6,
      "y": 72,
      "w": 50,
      "h": 4,
      "rotation": 0,
      "z": 3,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 8,
        "bold": false,
        "align": "left",
        "verticalAlign": "top",
        "color": "#334155"
      },
      "text": "TEL {{phone}}"
    },
    {
      "id": "city",
      "type": "text",
      "name": "City and postal code",
      "x": 6,
      "y": 77,
      "w": 89,
      "h": 4,
      "rotation": 0,
      "z": 3,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 8,
        "bold": false,
        "align": "left",
        "verticalAlign": "top",
        "color": "#334155"
      },
      "text": "{{city}} {{postal_code}} · {{country}}"
    },
    {
      "id": "details_box",
      "type": "rect",
      "name": "Order details box",
      "x": 0,
      "y": 84,
      "w": 101.6,
      "h": 19.5,
      "rotation": 0,
      "z": 1,
      "style": {
        "fill": "#f1f5f9"
      }
    },
    {
      "id": "details",
      "type": "table",
      "name": "Order details",
      "x": 6,
      "y": 85.5,
      "w": 89,
      "h": 17,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 7.5,
        "color": "#111827"
      },
      "table": {
        "columns": [
          24,
          65
        ],
        "rows": [
          {
            "heightMm": 4.25,
            "cells": [
              {
                "text": "ORDER",
                "bold": true,
                "color": "#64748b"
              },
              {
                "text": "{{order_no}}",
                "bold": true
              }
            ]
          },
          {
            "heightMm": 4.25,
            "cells": [
              {
                "text": "CARRIER",
                "bold": true,
                "color": "#64748b"
              },
              {
                "text": "{{carrier}} · {{service}}"
              }
            ]
          },
          {
            "heightMm": 4.25,
            "cells": [
              {
                "text": "WEIGHT",
                "bold": true,
                "color": "#64748b"
              },
              {
                "text": "{{weight_kg}} kg"
              }
            ]
          },
          {
            "heightMm": 4.25,
            "cells": [
              {
                "text": "REFERENCE",
                "bold": true,
                "color": "#64748b"
              },
              {
                "text": "{{reference}}"
              }
            ]
          }
        ],
        "borderColor": "#cbd5e1",
        "borderWidthMm": 0.15,
        "cellPaddingMm": 0.4,
        "headerRows": 0,
        "headerAlign": "center",
        "headerVerticalAlign": "middle",
        "dataAlign": "left",
        "dataVerticalAlign": "middle"
      }
    },
    {
      "id": "contents_label",
      "type": "text",
      "name": "Contents label",
      "x": 6,
      "y": 106,
      "w": 50,
      "h": 4,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 7,
        "bold": true,
        "align": "left",
        "verticalAlign": "top",
        "color": "#64748b"
      },
      "text": "CONTENTS"
    },
    {
      "id": "items",
      "type": "text",
      "name": "Items",
      "x": 6,
      "y": 110,
      "w": 66,
      "h": 12,
      "rotation": 0,
      "z": 3,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 9,
        "bold": false,
        "align": "left",
        "verticalAlign": "top",
        "color": "#111827",
        "lineSpacing": 1.2
      },
      "text": "{{items}}"
    },
    {
      "id": "qty_box",
      "type": "rect",
      "name": "Quantity box",
      "x": 76,
      "y": 110,
      "w": 19,
      "h": 12,
      "rotation": 0,
      "z": 1,
      "style": {
        "fill": "#ffffff",
        "stroke": "#cbd5e1",
        "strokeWidthMm": 0.15,
        "cornerRadiusMm": 1.5
      }
    },
    {
      "id": "qty_label",
      "type": "text",
      "name": "Quantity label",
      "x": 77,
      "y": 111,
      "w": 17,
      "h": 3,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 5.5,
        "bold": true,
        "align": "center",
        "verticalAlign": "top",
        "color": "#64748b"
      },
      "text": "QTY"
    },
    {
      "id": "qty",
      "type": "text",
      "name": "Quantity",
      "x": 77,
      "y": 114,
      "w": 17,
      "h": 7,
      "rotation": 0,
      "z": 3,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 16,
        "bold": true,
        "align": "center",
        "verticalAlign": "middle",
        "color": "#0f766e"
      },
      "text": "{{qty}}"
    },
    {
      "id": "qr",
      "type": "barcode",
      "name": "Tracking QR",
      "x": 6,
      "y": 122.5,
      "w": 22,
      "h": 22,
      "rotation": 0,
      "z": 3,
      "style": {
        "color": "#111827"
      },
      "barcode": {
        "symbology": "qr",
        "data": "{{tracking_no}}",
        "errorCorrection": "M"
      }
    },
    {
      "id": "qr_caption",
      "type": "text",
      "name": "QR caption",
      "x": 6,
      "y": 145.2,
      "w": 22,
      "h": 2.4,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 5,
        "bold": false,
        "align": "center",
        "verticalAlign": "top",
        "color": "#64748b"
      },
      "text": "SCAN TRACKING"
    },
    {
      "id": "handling",
      "type": "text",
      "name": "Handling",
      "x": 32,
      "y": 124,
      "w": 63,
      "h": 12,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 7.5,
        "bold": false,
        "align": "left",
        "verticalAlign": "top",
        "color": "#334155",
        "lineSpacing": 1.25
      },
      "text": "HANDLING\nKeep dry · Do not stack\nScan for tracking"
    },
    {
      "id": "footer_line",
      "type": "rect",
      "name": "Footer line",
      "x": 6,
      "y": 148.2,
      "w": 89,
      "h": 0.25,
      "rotation": 0,
      "z": 1,
      "style": {
        "fill": "#e2e8f0"
      }
    },
    {
      "id": "footer",
      "type": "text",
      "name": "Footer",
      "x": 6,
      "y": 148.8,
      "w": 89,
      "h": 2.8,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 5.5,
        "bold": false,
        "align": "center",
        "verticalAlign": "top",
        "color": "#94a3b8"
      },
      "text": "CORESYSTEM VN · SHIPPING DOCUMENT"
    }
  ]
}
