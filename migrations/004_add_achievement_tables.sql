-- 添加用户积分表的新字段
ALTER TABLE user_points ADD COLUMN IF NOT EXISTS total_taken INTEGER DEFAULT 0;
ALTER TABLE user_points ADD COLUMN IF NOT EXISTS max_streak INTEGER DEFAULT 0;

-- 创建用户成就表
CREATE TABLE IF NOT EXISTS user_achievements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    achievement_id VARCHAR(32) NOT NULL,
    unlocked_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, achievement_id)
);

CREATE INDEX IF NOT EXISTS idx_user_achievements_user_id ON user_achievements(user_id);
