# Examples

## IT asset A7 — CMDB

Files:

- `it-asset-a7/it-asset-a7.sld` — 74 × 105 mm inventory label with rich text, QR and a specification table.
- `it-asset-a7/cmdb.sqlite` — local CMDB snapshot (`cmdb_assets` table, 4 records).
- `it-asset-a7/cmdb-inventory.json` — the same records as JSON.
- `it-asset-a7/sqlite-cmdb-seed.sql` — schema + seed SQL.

Try it:

1. Start SLD and open `it-asset-a7/it-asset-a7.sld`.
2. Open **Data**.
3. In **SQLite CMDB (read-only)** choose `it-asset-a7/cmdb.sqlite`.
4. Run:

   ```sql
   SELECT * FROM cmdb_assets ORDER BY asset_tag
   ```

5. Close the Data dialog. The preview shows the selected record. Use the Data table to switch records.

The template uses `{{field}}` placeholders in text, rich text, barcode data and table cells:

- Header/asset: `{{asset_tag}}`, `{{hostname}}`, `{{status}}`, `{{location}}`
- Spec table: `{{cpu}}`, `{{ram_gb}}`, `{{disk_gb}}`, `{{os}}`
- Details: `{{owner}}`, `{{serial}}`, `{{model}}`, `{{notes}}`, `{{updated_at}}`

To insert a field without typing:

- Rich text editor → **Field** menu at the caret position.
- Table editor → focus a cell, then **Field** menu.

The spec table also demonstrates alignment:

- **Header** defaults: horizontal center, vertical middle.
- **Data** defaults: horizontal left, vertical middle.
- **Cell** override: focus a cell, then choose H/V in the Cell row.

## Generic 4x6 templates

| Template | Size / orientation | Sample data | Records |
|---|---|---|---:|
| `fixed-asset-tag-4x6/fixed-asset-tag-4x6.sld` | 152.4 × 101.6 mm, landscape | `fixed-asset-tag-4x6/fixed-assets.csv` | 50 |
| `shipping-label-4x6/shipping-label-4x6.sld` | 101.6 × 152.4 mm, portrait | `shipping-label-4x6/shipping-orders.xlsx` | 20 |
| `product-label-4x6/product-label-4x6.sld` | 101.6 × 152.4 mm, portrait | `product-label-4x6/products.json` | 10 |

All use 203 dpi and `Noto Sans`.

### Fixed asset tag — 4x6 landscape

- Template: `fixed-asset-tag-4x6/fixed-asset-tag-4x6.sld`
- Data: `fixed-asset-tag-4x6/fixed-assets.csv`
- Content: asset tag, asset name, category, manufacturer/model, serial, location, department, status, purchase date, warranty, next service, operator and capacity.
- Barcode/QR: `{{asset_tag}}`.
- Fields: `asset_tag`, `asset_name`, `machine_type`, `manufacturer`, `model`, `serial`, `location`, `department`, `status`, `purchase_date`, `warranty_until`, `maintenance_due`, `operator`, `capacity`.

### Shipping label — 4x6 portrait

- Template: `shipping-label-4x6/shipping-label-4x6.sld`
- Data: `shipping-label-4x6/shipping-orders.xlsx` (first worksheet)
- Content: tracking barcode, ship-to address, phone, order details, carrier/service, weight, contents, quantity and tracking QR.
- Barcode/QR: `{{tracking_no}}`.
- Fields: `order_no`, `customer`, `phone`, `address`, `city`, `postal_code`, `country`, `items`, `qty`, `weight_kg`, `carrier`, `service`, `tracking_no`, `ship_date`, `reference`, `barcode`.

### Product label — 4x6 portrait

- Template: `product-label-4x6/product-label-4x6.sld`
- Data: `product-label-4x6/products.json`
- Content: product name, category, price, barcode, QR, description, lot, manufacturing/expiry dates, storage, origin, net weight, dimensions and SKU.
- Barcode/QR: `{{barcode}}`, `{{qr_url}}`.
- Fields: `sku`, `product_name`, `category`, `description`, `price`, `currency`, `lot`, `mfg_date`, `expiry_date`, `storage`, `origin`, `net_weight`, `dimensions`, `barcode`, `qr_url`.

### Run a generic template

1. Open the `.sld` template in SLD.
2. Open **Data → Import CSV / JSON / Excel**.
3. Select the matching sample file.
4. Use the Data table to switch records, then print or preview.

The test `TestGenericExampleTemplates` validates all rows, checks field bindings, and renders the first and last record of each template.
