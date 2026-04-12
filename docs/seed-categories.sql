-- ============================================================
-- 预设分类数据
-- 说明: 系统预设的收入/支出分类，图标使用 SF Symbols 名称
-- 执行: 在数据库初始化时执行此SQL文件
-- ============================================================

-- 清空已有预设分类（避免重复插入）
-- DELETE FROM `category` WHERE `is_default` = 1;

-- 预设支出分类（10个常用分类）
INSERT INTO `category` (`name`, `icon`, `type`, `sort_order`, `is_default`) VALUES
('餐饮',      'fork.knife',              'expense', 1, 1),
('交通',      'car.fill',                'expense', 2, 1),
('购物',      'bag.fill',                'expense', 3, 1),
('居住',      'house.fill',              'expense', 4, 1),
('娱乐',      'gamecontroller.fill',     'expense', 5, 1),
('医疗',      'cross.case.fill',         'expense', 6, 1),
('教育',      'book.fill',               'expense', 7, 1),
('通讯',      'phone.fill',              'expense', 8, 1),
('日用',      'cart.fill',               'expense', 9, 1),
('其他支出',  'ellipsis.circle',         'expense', 10, 1);

-- 预设收入分类（6个常用分类）
INSERT INTO `category` (`name`, `icon`, `type`, `sort_order`, `is_default`) VALUES
('工资',      'banknote.fill',           'income', 1, 1),
('兼职',      'briefcase.fill',          'income', 2, 1),
('理财',      'chart.line.uptrend.xyaxis', 'income', 3, 1),
('红包',      'gift.fill',               'income', 4, 1),
('退款',      'arrow.uturn.backward',    'income', 5, 1),
('其他收入',  'ellipsis.circle',         'income', 6, 1);
