package router

import (
	"github.com/gin-gonic/gin"
	"satchelcare-server/internal/config"
	"satchelcare-server/internal/handler"
	"satchelcare-server/internal/middleware"
)

func Setup(cfg *config.Config, authHandler *handler.AuthHandler, familyHandler *handler.FamilyHandler, uploadHandler *handler.UploadHandler, medicineHandler *handler.MedicineHandler, scheduleHandler *handler.ScheduleHandler, rewardHandler *handler.RewardHandler, aiHandler *handler.AIHandler, speechHandler *handler.SpeechHandler, smartBoxHandler *handler.SmartBoxHandler) *gin.Engine {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// CORS
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// 静态文件服务（上传的文件）
	r.Static("/uploads", "./uploads")

	v1 := r.Group("/api/v1")
	{
		// 公开接口
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
		}

		// 语音服务（公开，无需鉴权）
		speech := v1.Group("/speech")
		{
			speech.POST("/asr", speechHandler.ASR)  // 语音识别
			speech.GET("/tts", speechHandler.TTS)   // 语音合成
		}

		// 需要鉴权的接口
		protected := v1.Group("")
		protected.Use(middleware.JWTAuth(cfg.JWT.Secret))
		{
			// 用户
			protected.GET("/auth/profile", authHandler.GetProfile)
			protected.PUT("/auth/profile", authHandler.UpdateProfile)
			protected.PUT("/auth/role", authHandler.SetRole)

			// 文件上传
			protected.POST("/upload/image", uploadHandler.UploadImage)
			protected.POST("/upload/file", uploadHandler.UploadFile)

			// 家庭
			family := protected.Group("/family")
			{
				family.POST("", familyHandler.CreateFamily)           // 创建家庭
				family.GET("", familyHandler.GetMyFamilies)           // 获取我的家庭列表
				family.PUT("/:id", familyHandler.UpdateFamily)        // 修改家庭名称
				family.DELETE("/:id", familyHandler.DeleteFamily)     // 解散家庭

				family.POST("/:id/invite", familyHandler.GenerateInviteCode) // 生成邀请码
				family.POST("/join", familyHandler.JoinByCode)               // 通过邀请码加入

				family.GET("/:id/members/:userId", familyHandler.GetMemberDetail)     // 获取成员详情
				family.DELETE("/:id/members/:userId", familyHandler.RemoveMember)     // 移除成员/退出
				family.PUT("/:id/members/:userId/role", familyHandler.SetMemberRole)  // 设置成员角色
				family.PUT("/:id/members/:userId/remark", familyHandler.SetMemberRemark) // 设置成员备注
			}

			// 药品管理
			medicine := protected.Group("/medicine")
			{
				medicine.POST("", medicineHandler.Create)                              // 创建药品
				medicine.GET("/:id", medicineHandler.GetByID)                          // 获取药品详情
				medicine.PUT("/:id", medicineHandler.Update)                           // 更新药品
				medicine.DELETE("/:id", medicineHandler.Delete)                        // 删除药品
				medicine.PUT("/:id/stock", medicineHandler.UpdateStock)                // 更新库存
				medicine.GET("/family/:familyId", medicineHandler.GetByFamily)         // 获取家庭药品列表
				medicine.GET("/family/:familyId/search", medicineHandler.Search)       // 搜索药品
				medicine.DELETE("/family/:familyId/batch", medicineHandler.BatchDelete)       // 批量删除
				medicine.PUT("/family/:familyId/batch-stock", medicineHandler.BatchUpdateStock) // 批量更新库存
				medicine.GET("/family/:familyId/alerts", medicineHandler.GetAlerts)    // 获取预警（支持expire_days参数）
			}

			// 用药计划
			schedule := protected.Group("/schedule")
			{
				schedule.POST("", scheduleHandler.Create)                          // 创建计划
				schedule.GET("/:id", scheduleHandler.GetByID)                      // 获取计划详情
				schedule.PUT("/:id", scheduleHandler.Update)                       // 更新计划
				schedule.DELETE("/:id", scheduleHandler.Delete)                    // 删除计划
				schedule.PUT("/:id/active", scheduleHandler.SetActive)             // 启用/停用
				schedule.GET("/my", scheduleHandler.GetMySchedules)                // 我的计划
				schedule.GET("/family/:familyId", scheduleHandler.GetByFamily)     // 家庭计划
			}

			// 服药记录
			medication := protected.Group("/medication")
			{
				medication.GET("/today", scheduleHandler.GetTodayLogs)                    // 今日记录
				medication.GET("/family/:familyId/today", scheduleHandler.GetFamilyTodayLogs) // 家庭今日
				medication.GET("/family/:familyId/date", scheduleHandler.GetFamilyLogsByDate) // 家庭指定日期
				medication.GET("/family/:familyId/range", scheduleHandler.GetFamilyLogsDateRange) // 家庭日期范围
				medication.GET("/family/:familyId/member-stats", scheduleHandler.GetFamilyMemberStats) // 家庭成员统计
				medication.POST("/:logId/take", scheduleHandler.TakeMedication)           // 服药打卡（支持补打卡）
				medication.POST("/:logId/skip", scheduleHandler.SkipMedication)           // 跳过
				medication.GET("/stats", scheduleHandler.GetStats)                        // 统计
				medication.POST("/update-missed", scheduleHandler.UpdateMissedLogs)       // 更新漏服状态
			}

			// 奖励系统
			reward := protected.Group("/reward")
			{
				reward.POST("", rewardHandler.CreateReward)                              // 创建奖励
				reward.GET("/family/:familyId", rewardHandler.GetFamilyRewards)          // 获取家庭奖励列表
				reward.PUT("/:id", rewardHandler.UpdateReward)                           // 更新奖励
				reward.DELETE("/:id", rewardHandler.DeleteReward)                        // 删除奖励
				reward.GET("/icons", rewardHandler.GetValidIcons)                        // 获取有效图标列表
				reward.GET("/points", rewardHandler.GetMyPoints)                         // 获取我的积分
				reward.GET("/points/history", rewardHandler.GetPointsHistory)            // 获取积分历史
				reward.GET("/family/:familyId/ranking", rewardHandler.GetFamilyRanking)  // 积分排行
				reward.POST("/redeem", rewardHandler.RedeemReward)                       // 兑换奖励
				reward.GET("/redemptions", rewardHandler.GetMyRedemptions)               // 我的兑换记录
				reward.GET("/family/:familyId/redemptions", rewardHandler.GetFamilyRedemptions) // 家庭兑换记录
				reward.GET("/family/:familyId/pending", rewardHandler.GetPendingRedemptions)    // 待审批兑换
				reward.PUT("/redemption/:id", rewardHandler.HandleRedemption)            // 处理兑换（批准/拒绝/使用）
				reward.GET("/achievements", rewardHandler.GetUserAchievements)           // 获取成就列表
				reward.GET("/family/:familyId/game-stats", rewardHandler.GetUserGameStats) // 获取游戏化统计
			}

			// AI 服务
			ai := protected.Group("/ai")
			{
				ai.POST("/ocr", aiHandler.OCRRecognize)                    // OCR 文字识别
				ai.POST("/medicine/recognize", aiHandler.RecognizeMedicine) // 药物识别
				ai.POST("/prescription", aiHandler.RecognizePrescription)  // 处方单识别
				ai.POST("/interaction", aiHandler.CheckInteraction)        // 药物相互作用检测
				ai.POST("/chat", aiHandler.Chat)                           // AI 聊天
				ai.POST("/barcode", aiHandler.LookupBarcode)               // 条形码查询
			}

			// 智能药盒
			smartBox := protected.Group("/smart-box")
			{
				smartBox.POST("/bind", smartBoxHandler.BindBox)                          // 绑定药盒
				smartBox.GET("/my", smartBoxHandler.GetMyBoxes)                           // 我的药盒
				smartBox.GET("/family/:familyId", smartBoxHandler.GetFamilyBoxes)         // 家庭药盒
				smartBox.GET("/:id", smartBoxHandler.GetBoxDetail)                        // 药盒详情
				smartBox.DELETE("/:id", smartBoxHandler.UnbindBox)                        // 解绑药盒
				smartBox.PUT("/:id/settings", smartBoxHandler.UpdateBoxSettings)          // 更新设置
				smartBox.PUT("/:id/slot", smartBoxHandler.ConfigureSlot)                  // 配置药格
				smartBox.POST("/:id/slot/refill", smartBoxHandler.RefillSlot)             // 装药（从库存扣除）
				smartBox.POST("/:id/slot/remove", smartBoxHandler.RemoveFromSlot)         // 取出药品
				smartBox.DELETE("/:id/slot/:slotIndex", smartBoxHandler.ClearSlot)        // 清空药格
				smartBox.POST("/:id/slot/assign", smartBoxHandler.AssignSlotToUser)       // 分配药格给用户
				smartBox.PUT("/:id/slot/schedule", smartBoxHandler.UpdateSlotSchedule)    // 更新药格调度设置
				smartBox.GET("/:id/slots", smartBoxHandler.GetSlots)                      // 获取药格
				smartBox.GET("/:id/events", smartBoxHandler.GetBoxEvents)                 // 获取事件
				smartBox.POST("/event/take", smartBoxHandler.RecordTakeEvent)             // 记录取药（模拟传感器）
				smartBox.POST("/event/lid", smartBoxHandler.RecordLidEvent)               // 记录开盖/关盖
				smartBox.POST("/status", smartBoxHandler.UpdateBoxStatus)                 // 更新状态（模拟蓝牙）
				smartBox.POST("/sensor", smartBoxHandler.UpdateSensorData)                // 更新传感器数据
				smartBox.POST("/location", smartBoxHandler.UpdateLocation)                // 更新位置
				// 智能提醒
				smartBox.POST("/:id/remind", smartBoxHandler.TriggerReminder)             // 触发提醒
				smartBox.GET("/:id/alerts", smartBoxHandler.GetAlerts)                    // 获取预警
				smartBox.PUT("/alert/:alertId/read", smartBoxHandler.MarkAlertRead)       // 标记已读
				smartBox.POST("/:id/notify-family", smartBoxHandler.NotifyFamily)         // 通知家人
				// 家庭协作
				smartBox.GET("/:id/family-status", smartBoxHandler.GetFamilyMemberStatus) // 家庭成员状态
				// 用药安全
				smartBox.PUT("/:id/child-lock", smartBoxHandler.SetChildLock)             // 设置儿童锁
				smartBox.POST("/:id/verify-lock", smartBoxHandler.VerifyChildLock)        // 验证儿童锁
				smartBox.GET("/:id/duplicate-check", smartBoxHandler.CheckDuplicateTake)  // 检查重复取药
				smartBox.GET("/:id/expire-warnings", smartBoxHandler.GetExpireWarnings)   // 过期预警
			}

			// 依从性报告
			compliance := protected.Group("/compliance")
			{
				compliance.GET("/report", smartBoxHandler.GetComplianceReport)                    // 个人报告
				compliance.GET("/family/:familyId", smartBoxHandler.GetFamilyComplianceReport)    // 家庭报告
				compliance.POST("/generate", smartBoxHandler.GenerateReport)                      // 生成报告
			}
		}
	}

	return r
}
