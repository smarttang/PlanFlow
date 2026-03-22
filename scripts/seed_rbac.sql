-- PlanFlow RBAC 默认预制
-- 注意：表结构由 GORM AutoMigrate 创建，此处仅插入种子数据
-- 需在 Backend 首次启动并完成迁移后，手动执行或通过 init 逻辑执行

USE workbench;

-- 1. 更新已存在的 admin 用户（按 email），补全 username 与 real_name
UPDATE users SET username='admin', real_name=COALESCE(NULLIF(real_name,''), name, '管理员')
WHERE email='admin@workbench.local' AND (username IS NULL OR username = '');

-- 2. 若不存在则插入 admin 用户（默认密码: Admin123）
INSERT INTO users (username, name, real_name, email, password, status, created_at, updated_at)
SELECT 'admin', '管理员', '管理员', 'admin@workbench.local',
  '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 1, NOW(), NOW()
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM users WHERE username='admin' OR email='admin@workbench.local');

-- 3. 插入 admin 角色（code=admin, is_default=1）
INSERT INTO roles (code, name, description, is_default, created_at, updated_at)
VALUES ('admin', '管理员', '系统管理员，拥有所有权限', 1, NOW(), NOW())
ON DUPLICATE KEY UPDATE is_default=1, name='管理员', description='系统管理员，拥有所有权限', updated_at=NOW();

-- 4. 插入基础权限点
INSERT INTO permissions (code, name, type, sort_order, disabled, description, created_at, updated_at) VALUES
('expectation:view', '期望查看', 'function', 0, 0, '查看期望清单', NOW(), NOW()),
('expectation:create', '期望新增', 'function', 1, 0, '新增期望', NOW(), NOW()),
('expectation:update', '期望编辑', 'function', 2, 0, '编辑期望', NOW(), NOW()),
('expectation:delete', '期望删除', 'function', 3, 0, '删除期望', NOW(), NOW()),
('task:view', '任务查看', 'function', 10, 0, '查看执行任务', NOW(), NOW()),
('task:create', '任务新增', 'function', 11, 0, '新增任务', NOW(), NOW()),
('task:update', '任务编辑', 'function', 12, 0, '编辑任务', NOW(), NOW()),
('task:delete', '任务删除', 'function', 13, 0, '删除任务', NOW(), NOW()),
('system:users', '用户管理', 'menu', 100, 0, '系统用户管理', NOW(), NOW()),
('system:roles', '角色管理', 'menu', 101, 0, '系统角色管理', NOW(), NOW()),
('system:permissions', '权限管理', 'menu', 102, 0, '功能与数据权限', NOW(), NOW())
ON DUPLICATE KEY UPDATE updated_at=NOW();

-- 5. 将 admin 用户关联到 admin 角色
INSERT IGNORE INTO user_roles (user_id, role_id, created_at)
SELECT u.id, r.id, NOW() FROM users u CROSS JOIN roles r
WHERE u.username='admin' AND r.code='admin';

-- 6. 为 admin 角色分配基础权限（全部可读可写）
INSERT IGNORE INTO role_permissions (role_id, permission_id, can_create, can_read, can_update, can_delete, created_at)
SELECT r.id, p.id, 1, 1, 1, 1, NOW()
FROM roles r CROSS JOIN permissions p
WHERE r.code='admin';
