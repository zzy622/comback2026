-- 测试数据 SQL
-- 注意：需要先运行应用让 GORM 自动创建表结构

-- ========== 用户数据 ==========
INSERT INTO users (id, username, password, nickname, phone, age, gender, role, created_at, updated_at) VALUES
('11111111-1111-1111-1111-111111111111', 'grandpa', '123456', '王爷爷', '13800001111', 72, 'male', 'ELDER', NOW(), NOW()),
('22222222-2222-2222-2222-222222222222', 'grandma', '123456', '李奶奶', '13800002222', 68, 'female', 'ELDER', NOW(), NOW()),
('33333333-3333-3333-3333-333333333333', 'dad', '123456', '王建国', '13800003333', 45, 'male', 'NORMAL', NOW(), NOW()),
('44444444-4444-4444-4444-444444444444', 'mom', '123456', '张丽华', '13800004444', 43, 'female', 'NORMAL', NOW(), NOW()),
('55555555-5555-5555-5555-555555555555', 'xiaoming', '123456', '小明', '13800005555', 12, 'male', 'CHILD', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- ========== 家庭数据 ==========
INSERT INTO families (id, name, creator_id, created_at, updated_at) VALUES
('a]aaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '王家大院', '33333333-3333-3333-3333-333333333333', NOW(), NOW()),
('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', '李家小屋', '44444444-4444-4444-4444-444444444444', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- ========== 家庭成员 ==========
INSERT INTO family_members (id, family_id, user_id, role, remark, joined_at) VALUES
-- 王家大院成员
(gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '33333333-3333-3333-3333-333333333333', 'ADMIN', '', NOW()),
(gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '11111111-1111-1111-1111-111111111111', 'MEMBER', '我爸', NOW()),
(gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '22222222-2222-2222-2222-222222222222', 'MEMBER', '我妈', NOW()),
(gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '44444444-4444-4444-4444-444444444444', 'ADMIN', '老婆', NOW()),
(gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '55555555-5555-5555-5555-555555555555', 'MEMBER', '儿子', NOW()),
-- 李家小屋成员
(gen_random_uuid(), 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', '44444444-4444-4444-4444-444444444444', 'ADMIN', '', NOW()),
(gen_random_uuid(), 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', '33333333-3333-3333-3333-333333333333', 'MEMBER', '老公', NOW())
ON CONFLICT DO NOTHING;

-- ========== 药品数据 ==========
INSERT INTO medicines (id, family_id, name, dosage, unit, total_stock, current_stock, stock_alert, expire_date, category, notes, created_by, created_at, updated_at) VALUES
-- 王家大院的药品
('01111111-1111-1111-1111-111111111111', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '阿莫西林胶囊', '500mg', '粒', 24, 18, 5, '2026-08-15', '处方药', '每日3次，每次2粒，饭后服用', '33333333-3333-3333-3333-333333333333', NOW(), NOW()),
('02222222-2222-2222-2222-222222222222', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '降压灵片', '10mg', '片', 60, 45, 10, '2027-03-20', '处方药', '每日1次，每次1片，早餐后服用。爷爷专用', '33333333-3333-3333-3333-333333333333', NOW(), NOW()),
('03333333-3333-3333-3333-333333333333', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '二甲双胍缓释片', '500mg', '片', 30, 8, 10, '2026-12-01', '处方药', '每日2次，每次1片，随餐服用。奶奶糖尿病用药', '33333333-3333-3333-3333-333333333333', NOW(), NOW()),
('04444444-4444-4444-4444-444444444444', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '布洛芬缓释胶囊', '300mg', '粒', 20, 15, 5, '2026-06-30', '非处方药', '发热或疼痛时服用，每次1粒，间隔6小时', '44444444-4444-4444-4444-444444444444', NOW(), NOW()),
('05555555-5555-5555-5555-555555555555', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '维生素C片', '100mg', '片', 100, 72, 20, '2027-09-01', '保健品', '每日1次，每次1片，增强免疫力', '44444444-4444-4444-4444-444444444444', NOW(), NOW()),
('06666666-6666-6666-6666-666666666666', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '钙尔奇D', '600mg', '片', 60, 35, 10, '2027-01-15', '保健品', '每日1次，每次1片，补钙。爷爷奶奶都在吃', '33333333-3333-3333-3333-333333333333', NOW(), NOW()),
('07777777-7777-7777-7777-777777777777', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '小儿氨酚黄那敏颗粒', '6g', '袋', 12, 3, 5, '2026-04-10', '非处方药', '小明感冒时用，每次1袋，每日3次', '44444444-4444-4444-4444-444444444444', NOW(), NOW()),
('08888888-8888-8888-8888-888888888888', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '云南白药气雾剂', '85g', '瓶', 2, 1, 1, '2026-11-20', '外用药', '跌打损伤外用，先喷保险液再喷红瓶', '33333333-3333-3333-3333-333333333333', NOW(), NOW()),
-- 即将过期的药品
('09999999-9999-9999-9999-999999999999', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '感冒灵颗粒', '10g', '袋', 10, 6, 3, '2026-03-05', '中药', '风寒感冒时服用，每次1袋，每日3次', '33333333-3333-3333-3333-333333333333', NOW(), NOW()),

-- 李家小屋的药品
('0a111111-1111-1111-1111-111111111111', 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', '复方甘草片', '0.3g', '片', 50, 42, 10, '2026-10-01', '中药', '止咳化痰，每次3片，每日3次', '44444444-4444-4444-4444-444444444444', NOW(), NOW()),
('0b222222-2222-2222-2222-222222222222', 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', '藿香正气水', '10ml', '支', 10, 7, 3, '2027-05-15', '中药', '中暑、肠胃不适时服用，每次1支', '44444444-4444-4444-4444-444444444444', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- ========== 查询验证 ==========
-- SELECT * FROM users;
-- SELECT * FROM families;
-- SELECT * FROM family_members;
-- SELECT * FROM medicines WHERE family_id = 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa';
