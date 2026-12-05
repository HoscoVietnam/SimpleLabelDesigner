{
  "schemaVersion": 1,
  "id": "tpl_cmdb_asset_a7",
  "name": "it-asset-a7",
  "version": 2,
  "size": {
    "widthMm": 74,
    "heightMm": 105
  },
  "dpi": 203,
  "layout": {
    "media": "A7",
    "orientation": "portrait",
    "mediaWidthMm": 74,
    "mediaHeightMm": 105,
    "margin": {
      "top": 0,
      "right": 0,
      "bottom": 0,
      "left": 0
    },
    "columns": 1,
    "rows": 1
  },
  "elements": [
    {
      "id": "header",
      "type": "rect",
      "name": "Header",
      "x": 0,
      "y": 0,
      "w": 74,
      "h": 16,
      "rotation": 0,
      "z": 1,
      "style": {
        "fill": "#0f172a",
        "stroke": "#0f172a"
      }
    },
    {
      "id": "title",
      "type": "richtext",
      "name": "Title",
      "x": 5,
      "y": 3,
      "w": 46,
      "h": 7,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 15,
        "bold": true,
        "align": "left",
        "verticalAlign": "top",
        "color": "#ffffff"
      },
      "text": "IT ASSET",
      "runs": [
        {
          "text": "IT ASSET",
          "bold": true,
          "fontFamily": "Noto Sans",
          "fontSizePt": 15,
          "color": "#ffffff"
        }
      ]
    },
    {
      "id": "subtitle",
      "type": "text",
      "name": "Subtitle",
      "x": 5,
      "y": 10.3,
      "w": 46,
      "h": 4,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 7,
        "bold": true,
        "align": "left",
        "verticalAlign": "top",
        "color": "#94a3b8"
      },
      "text": "CMDB INVENTORY"
    },
    {
      "id": "qr",
      "type": "barcode",
      "name": "Asset QR",
      "x": 55,
      "y": 18.5,
      "w": 14,
      "h": 14,
      "rotation": 0,
      "z": 2,
      "style": {
        "color": "#111827"
      },
      "barcode": {
        "symbology": "qr",
        "data": "{{asset_tag}}"
      }
    },
    {
      "id": "asset_tag",
      "type": "richtext",
      "name": "Asset tag",
      "x": 5,
      "y": 18,
      "w": 48,
      "h": 7,
      "rotation": 0,
      "z": 3,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 14,
        "bold": true,
        "align": "left",
        "verticalAlign": "top",
        "color": "#0f766e"
      },
      "text": "{{asset_tag}}",
      "runs": [
        {
          "text": "{{asset_tag}}",
          "bold": true,
          "fontFamily": "Noto Sans",
          "fontSizePt": 14,
          "color": "#0f766e"
        }
      ]
    },
    {
      "id": "hostname",
      "type": "text",
      "name": "Hostname",
      "x": 5,
      "y": 25.2,
      "w": 48,
      "h": 5,
      "rotation": 0,
      "z": 3,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 10,
        "bold": true,
        "align": "left",
        "verticalAlign": "top",
        "color": "#111827"
      },
      "text": "{{hostname}}"
    },
    {
      "id": "status_badge",
      "type": "rect",
      "name": "Status badge",
      "x": 5,
      "y": 31,
      "w": 29,
      "h": 4.6,
      "rotation": 0,
      "z": 2,
      "style": {
        "fill": "#dcfce7",
        "stroke": "#86efac",
        "strokeWidthMm": 0.1,
        "cornerRadiusMm": 1.6
      }
    },
    {
      "id": "status",
      "type": "text",
      "name": "Status",
      "x": 6,
      "y": 31.5,
      "w": 27,
      "h": 3.4,
      "rotation": 0,
      "z": 3,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 6.5,
        "bold": true,
        "align": "center",
        "verticalAlign": "middle",
        "color": "#166534"
      },
      "text": "{{status}}"
    },
    {
      "id": "location",
      "type": "text",
      "name": "Location",
      "x": 36,
      "y": 31.7,
      "w": 33,
      "h": 3.2,
      "rotation": 0,
      "z": 3,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 7,
        "align": "right",
        "verticalAlign": "middle",
        "color": "#475569"
      },
      "text": "{{location}}"
    },
    {
      "id": "specs",
      "type": "table",
      "name": "Specifications",
      "x": 5,
      "y": 38,
      "w": 64,
      "h": 30,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 7.5,
        "color": "#111827"
      },
      "table": {
        "columns": [
          20,
          44
        ],
        "rows": [
          {
            "heightMm": 5,
            "cells": [
              {
                "text": "SPEC"
              },
              {
                "text": "VALUE"
              }
            ]
          },
          {
            "heightMm": 6,
            "cells": [
              {
                "text": "CPU"
              },
              {
                "text": "{{cpu}}"
              }
            ]
          },
          {
            "heightMm": 6,
            "cells": [
              {
                "text": "RAM"
              },
              {
                "text": "{{ram_gb}} GB"
              }
            ]
          },
          {
            "heightMm": 6,
            "cells": [
              {
                "text": "Storage"
              },
              {
                "text": "{{disk_gb}} GB"
              }
            ]
          },
          {
            "heightMm": 7,
            "cells": [
              {
                "text": "OS"
              },
              {
                "text": "{{os}}"
              }
            ]
          }
        ],
        "borderColor": "#cbd5e1",
        "borderWidthMm": 0.15,
        "cellPaddingMm": 1,
        "headerRows": 1,
        "headerAlign": "center",
        "headerVerticalAlign": "middle",
        "dataAlign": "left",
        "dataVerticalAlign": "middle"
      }
    },
    {
      "id": "owner",
      "type": "text",
      "name": "Owner",
      "x": 5,
      "y": 69,
      "w": 64,
      "h": 4,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 7.5,
        "align": "left",
        "verticalAlign": "top",
        "color": "#334155"
      },
      "text": "Owner: {{owner}}"
    },
    {
      "id": "serial_model",
      "type": "text",
      "name": "Serial and model",
      "x": 5,
      "y": 73.2,
      "w": 64,
      "h": 4,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 7.5,
        "align": "left",
        "verticalAlign": "top",
        "color": "#64748b"
      },
      "text": "SN {{serial}} · {{model}}"
    },
    {
      "id": "notes",
      "type": "richtext",
      "name": "Notes",
      "x": 5,
      "y": 78.5,
      "w": 64,
      "h": 14,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 7.5,
        "align": "left",
        "verticalAlign": "top",
        "color": "#111827",
        "lineSpacing": 1.25
      },
      "text": "Notes: {{notes}}",
      "runs": [
        {
          "text": "Notes: ",
          "bold": true,
          "fontFamily": "Noto Sans",
          "fontSizePt": 7.5,
          "color": "#0f766e"
        },
        {
          "text": "{{notes}}",
          "fontFamily": "Noto Sans",
          "fontSizePt": 7.5,
          "color": "#111827"
        }
      ]
    },
    {
      "id": "footer_line",
      "type": "rect",
      "name": "Footer line",
      "x": 5,
      "y": 96.5,
      "w": 64,
      "h": 0.25,
      "rotation": 0,
      "z": 1,
      "style": {
        "fill": "#e2e8f0",
        "stroke": "#e2e8f0"
      }
    },
    {
      "id": "footer",
      "type": "text",
      "name": "Footer",
      "x": 5,
      "y": 98,
      "w": 64,
      "h": 4,
      "rotation": 0,
      "z": 2,
      "style": {
        "fontFamily": "Noto Sans",
        "fontSizePt": 6,
        "align": "center",
        "verticalAlign": "top",
        "color": "#94a3b8"
      },
      "text": "Updated {{updated_at}} · CMDB"
    }
  ]
}