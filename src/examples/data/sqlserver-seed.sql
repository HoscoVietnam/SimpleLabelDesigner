-- SLD demo schema for Microsoft SQL Server 2022.
-- Run as a sysadmin (for example sa) in a *test* environment.
-- Change the reader password before use.

IF DB_ID('SLD_Demo') IS NULL
    CREATE DATABASE SLD_Demo;
GO

USE SLD_Demo;
GO

IF OBJECT_ID('dbo.Orders', 'U') IS NULL
CREATE TABLE dbo.Orders (
    OrderNo   NVARCHAR(32)  NOT NULL PRIMARY KEY,
    Customer  NVARCHAR(200) NOT NULL,
    Address   NVARCHAR(400) NOT NULL,
    Qty       INT           NOT NULL,
    Lot       NVARCHAR(50)  NOT NULL,
    Barcode   NVARCHAR(64)  NOT NULL,
    UpdatedAt DATETIME2     NOT NULL DEFAULT SYSUTCDATETIME()
);
GO

DELETE FROM dbo.Orders;
GO

INSERT INTO dbo.Orders (OrderNo, Customer, Address, Qty, Lot, Barcode) VALUES
('SO-1001', N'Nguyễn Văn A', N'123 Đường Lê Lợi, Phường Bến Nghé, Quận 1, TP. Hồ Chí Minh', 12, N'A26-001', N'SLD-2026-000123'),
('SO-1002', N'Trần Thị B',  N'45 Nguyễn Huệ, Quận 1, TP. Hồ Chí Minh', 4, N'A26-002', N'SLD-2026-000124'),
('SO-1003', N'Lê Văn C',    N'88 Cách Mạng Tháng 8, Quận 3, TP. Hồ Chí Minh', 8, N'A26-003', N'SLD-2026-000125'),
('SO-1004', N'Phạm Thị D',  N'12 Lý Thường Kiệt, Hoàn Kiếm, Hà Nội', 20, N'A26-004', N'SLD-2026-000126'),
('SO-1005', N'Hoàng Văn E', N'KCN Tân Bình, TP. Hồ Chí Minh', 6, N'A26-005', N'SLD-2026-000127');
GO

-- Read-only application user.
IF NOT EXISTS (SELECT 1 FROM sys.server_principals WHERE name = 'sld_reader')
    CREATE LOGIN sld_reader WITH PASSWORD = '<change-me>', CHECK_POLICY = OFF;
GO

USE SLD_Demo;
GO

IF NOT EXISTS (SELECT 1 FROM sys.database_principals WHERE name = 'sld_reader')
    CREATE USER sld_reader FOR LOGIN sld_reader;
GO

ALTER ROLE db_datareader ADD MEMBER sld_reader;
GO
