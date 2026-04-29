-- 添加唯一约束防止重复的服药记录
-- 同一个计划在同一时间只能有一条记录

-- 首先删除重复记录（保留最早创建的）
DELETE FROM medication_logs a
USING medication_logs b
WHERE a.schedule_id = b.schedule_id 
  AND a.scheduled_at = b.scheduled_at 
  AND a.created_at > b.created_at;

-- 添加唯一约束
ALTER TABLE medication_logs 
ADD CONSTRAINT unique_schedule_time 
UNIQUE (schedule_id, scheduled_at);
