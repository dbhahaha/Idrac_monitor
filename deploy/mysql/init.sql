-- 初始化脚本：库已由 docker-entrypoint 创建，这里只是预留扩展
-- 由后端 GORM AutoMigrate 自动建表

ALTER DATABASE idrac CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
