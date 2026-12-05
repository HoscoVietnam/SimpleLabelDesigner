-- Local CMDB snapshot used by examples/it-asset-a7/it-asset-a7.sld
CREATE TABLE cmdb_assets (
  asset_tag TEXT PRIMARY KEY,
  hostname TEXT,
  serial TEXT,
  model TEXT,
  cpu TEXT,
  ram_gb INTEGER,
  disk_gb INTEGER,
  os TEXT,
  owner TEXT,
  location TEXT,
  status TEXT,
  notes TEXT,
  updated_at TEXT
);

INSERT INTO cmdb_assets VALUES
  ('IT-0001','WS-HN-001','SN-9F2A7C','Dell Latitude 5440','Intel Core i7-1355U',16,512,'Windows 11 Pro','Nguyễn Văn A','Tầng 5 · Hà Nội','In use','Laptop cấp cho phòng Kỹ thuật. Bảo hành đến 2027-08.','2026-12-01'),
  ('IT-0002','WS-HN-014','SN-3B81D0','HP EliteBook 840 G10','Intel Core i5-1335U',16,1024,'Windows 11 Pro','Trần Thị B','Tầng 3 · Hà Nội','In use','Máy văn phòng, đã cài VPN và ERP client.','2026-12-02'),
  ('IT-0003','SRV-DN-002','SN-77A1E4','Dell PowerEdge R450','Intel Xeon Silver 4310',64,4096,'Ubuntu Server 24.04 LTS','Phòng Hạ tầng','Datacenter · Đà Nẵng','Maintenance','Đang thay ổ RAID-1; dự kiến hoàn tất 2026-12-05.','2026-12-03'),
  ('IT-0004','MAC-HCM-007','SN-C19F2A','MacBook Pro 14 M3','Apple M3 Pro',18,512,'macOS Sonoma 14.6','Lê Văn C','Tầng 2 · TP. Hồ Chí Minh','In use','Thiết bị thiết kế; đã cài Adobe Creative Cloud.','2026-12-03');
