{
  "schemaVersion": 2,
  "id": "tpl_product_4x6",
  "name": "product-label-4x6",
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
    "description": "Product label with price, lot, expiry, storage and traceability.",
    "author": "CORESYSTEM VN",
    "company": "CORESYSTEM VN",
    "department": "Label Engineering",
    "tags": [
      "product",
      "retail",
      "traceability",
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
      "h": 22,
      "rotation": 0,
      "z": 1,
      "style": {
        "fill": "#064e3b"
      }
    },
    {
      "id": "accent",
      "type": "rect",
      "name": "Accent",
      "x": 0,
      "y": 22,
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
      "y": 3.5,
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
      "text": "PRODUCT LABEL"
    },
    {
      "id": "subtitle",
      "type": "text",
      "name": "Subtitle",
      "x": 6,
      "y": 11.5,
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
        "color": "#a7f3d0"
      },
      "text": "QUALITY & TRACEABILITY"
    },
    {
      "id": "company",
      "type": "text",
      "name": "Company",
      "x": 70,
      "y": 5.5,
      "w": 26,
      "h": 4,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 8,
        "bold": true,
        "align": "right",
        "verticalAlign": "top",
        "color": "#ffffff"
      },
      "text": "CORESYSTEM VN"
    },
    {
      "id": "company_sub",
      "type": "text",
      "name": "Company subtitle",
      "x": 70,
      "y": 11,
      "w": 26,
      "h": 4,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 6,
        "bold": false,
        "align": "right",
        "verticalAlign": "top",
        "color": "#a7f3d0"
      },
      "text": "SINCE 2026"
    },
    {
      "id": "product_name",
      "type": "text",
      "name": "Product name",
      "x": 6,
      "y": 28,
      "w": 64,
      "h": 13,
      "rotation": 0,
      "z": 3,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 16,
        "bold": true,
        "align": "left",
        "verticalAlign": "top",
        "color": "#111827",
        "lineSpacing": 1.1
      },
      "text": "{{product_name}}"
    },
    {
      "id": "category",
      "type": "text",
      "name": "Category",
      "x": 6,
      "y": 42,
      "w": 64,
      "h": 4,
      "rotation": 0,
      "z": 3,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 8,
        "bold": true,
        "align": "left",
        "verticalAlign": "top",
        "color": "#0f766e"
      },
      "text": "{{category}}"
    },
    {
      "id": "price_box",
      "type": "rect",
      "name": "Price box",
      "x": 72,
      "y": 27,
      "w": 23.6,
      "h": 16,
      "rotation": 0,
      "z": 1,
      "style": {
        "fill": "#ecfdf5",
        "stroke": "#a7f3d0",
        "strokeWidthMm": 0.2,
        "cornerRadiusMm": 2
      }
    },
    {
      "id": "price_label",
      "type": "text",
      "name": "Price label",
      "x": 74,
      "y": 29,
      "w": 20,
      "h": 3,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 5.5,
        "bold": true,
        "align": "center",
        "verticalAlign": "top",
        "color": "#047857"
      },
      "text": "PRICE"
    },
    {
      "id": "price",
      "type": "text",
      "name": "Price",
      "x": 74,
      "y": 32.5,
      "w": 20,
      "h": 7,
      "rotation": 0,
      "z": 3,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 13,
        "bold": true,
        "align": "center",
        "verticalAlign": "middle",
        "color": "#065f46"
      },
      "text": "{{price}}"
    },
    {
      "id": "currency",
      "type": "text",
      "name": "Currency",
      "x": 74,
      "y": 40.0,
      "w": 20,
      "h": 2.8,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 6,
        "bold": false,
        "align": "center",
        "verticalAlign": "top",
        "color": "#047857"
      },
      "text": "{{currency}}"
    },
    {
      "id": "barcode",
      "type": "barcode",
      "name": "Product barcode",
      "x": 6,
      "y": 49,
      "w": 62,
      "h": 17,
      "rotation": 0,
      "z": 3,
      "style": {
        "color": "#111827"
      },
      "barcode": {
        "symbology": "code128",
        "data": "{{barcode}}",
        "showText": true
      }
    },
    {
      "id": "qr",
      "type": "barcode",
      "name": "Product QR",
      "x": 72,
      "y": 47,
      "w": 23.6,
      "h": 23.6,
      "rotation": 0,
      "z": 3,
      "style": {
        "color": "#111827"
      },
      "barcode": {
        "symbology": "qr",
        "data": "{{qr_url}}",
        "errorCorrection": "M"
      }
    },
    {
      "id": "qr_caption",
      "type": "text",
      "name": "QR caption",
      "x": 72,
      "y": 71,
      "w": 23.6,
      "h": 3,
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
      "text": "SCAN TO VERIFY"
    },
    {
      "id": "description",
      "type": "text",
      "name": "Description",
      "x": 6,
      "y": 69,
      "w": 62,
      "h": 14,
      "rotation": 0,
      "z": 3,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 8,
        "bold": false,
        "align": "left",
        "verticalAlign": "top",
        "color": "#334155",
        "lineSpacing": 1.2
      },
      "text": "{{description}}"
    },
    {
      "id": "specs",
      "type": "table",
      "name": "Product details",
      "x": 6,
      "y": 86,
      "w": 89,
      "h": 37,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 7.5,
        "color": "#111827"
      },
      "table": {
        "columns": [
          26,
          63
        ],
        "rows": [
          {
            "heightMm": 4.625,
            "cells": [
              {
                "text": "LOT",
                "bold": true,
                "color": "#0f766e"
              },
              {
                "text": "{{lot}}"
              }
            ]
          },
          {
            "heightMm": 4.625,
            "cells": [
              {
                "text": "MFG DATE",
                "bold": true,
                "color": "#0f766e"
              },
              {
                "text": "{{mfg_date}}"
              }
            ]
          },
          {
            "heightMm": 4.625,
            "cells": [
              {
                "text": "EXP DATE",
                "bold": true,
                "color": "#0f766e"
              },
              {
                "text": "{{expiry_date}}"
              }
            ]
          },
          {
            "heightMm": 4.625,
            "cells": [
              {
                "text": "STORAGE",
                "bold": true,
                "color": "#0f766e"
              },
              {
                "text": "{{storage}}"
              }
            ]
          },
          {
            "heightMm": 4.625,
            "cells": [
              {
                "text": "ORIGIN",
                "bold": true,
                "color": "#0f766e"
              },
              {
                "text": "{{origin}}"
              }
            ]
          },
          {
            "heightMm": 4.625,
            "cells": [
              {
                "text": "NET WEIGHT",
                "bold": true,
                "color": "#0f766e"
              },
              {
                "text": "{{net_weight}}"
              }
            ]
          },
          {
            "heightMm": 4.625,
            "cells": [
              {
                "text": "DIMENSIONS",
                "bold": true,
                "color": "#0f766e"
              },
              {
                "text": "{{dimensions}}"
              }
            ]
          },
          {
            "heightMm": 4.625,
            "cells": [
              {
                "text": "SKU",
                "bold": true,
                "color": "#0f766e"
              },
              {
                "text": "{{sku}}"
              }
            ]
          }
        ],
        "borderColor": "#cbd5e1",
        "borderWidthMm": 0.15,
        "cellPaddingMm": 0.3,
        "headerRows": 0,
        "headerAlign": "center",
        "headerVerticalAlign": "middle",
        "dataAlign": "left",
        "dataVerticalAlign": "middle"
      }
    },
    {
      "id": "quality_box",
      "type": "rect",
      "name": "Quality box",
      "x": 6,
      "y": 124,
      "w": 89,
      "h": 13,
      "rotation": 0,
      "z": 1,
      "style": {
        "fill": "#f8fafc",
        "stroke": "#e2e8f0",
        "strokeWidthMm": 0.2,
        "cornerRadiusMm": 2
      }
    },
    {
      "id": "quality_title",
      "type": "text",
      "name": "Quality title",
      "x": 8,
      "y": 126,
      "w": 85,
      "h": 4,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 7,
        "bold": true,
        "align": "center",
        "verticalAlign": "top",
        "color": "#0f766e"
      },
      "text": "GENUINE PRODUCT · QUALITY CHECKED"
    },
    {
      "id": "quality_note",
      "type": "text",
      "name": "Quality note",
      "x": 8,
      "y": 131,
      "w": 85,
      "h": 4,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 6,
        "bold": false,
        "align": "center",
        "verticalAlign": "top",
        "color": "#64748b"
      },
      "text": "Batch traceability and storage instructions are printed on this label."
    },
    {
      "id": "footer_line",
      "type": "rect",
      "name": "Footer line",
      "x": 6,
      "y": 146.5,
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
      "y": 147.2,
      "w": 89,
      "h": 3,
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
      "text": "CORESYSTEM VN · PRODUCT TRACEABILITY"
    }
  ]
}
