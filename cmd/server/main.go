package main

import (
	"fmt"
	"log"

	"satchelcare-server/internal/config"
	"satchelcare-server/internal/handler"
	"satchelcare-server/internal/model"
	"satchelcare-server/internal/repository"
	"satchelcare-server/internal/router"
	"satchelcare-server/internal/service"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()

	// 连接数据库
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host, cfg.Database.Port,
		cfg.Database.User, cfg.Database.Password,
		cfg.Database.DBName, cfg.Database.SSLMode,
	)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// 自动迁移（开发阶段：如果表结构冲突则重建）
	allModels := []interface{}{
		&model.User{}, &model.Family{}, &model.FamilyMember{}, &model.FamilyInvite{}, &model.MemberRemark{},
		&model.Medicine{}, &model.Schedule{}, &model.MedicationLog{},
		&model.Reward{}, &model.RewardRedemption{}, &model.UserPoints{}, &model.UserAchievement{}, &model.PointsHistory{},
		&model.SmartBox{}, &model.BoxSlot{}, &model.BoxEvent{}, &model.BoxAlert{}, &model.ComplianceReport{},
	}
	if err := db.AutoMigrate(allModels...); err != nil {
		log.Printf("auto migrate failed, trying to recreate: %v", err)
		db.Exec("DROP TABLE IF EXISTS compliance_reports CASCADE")
		db.Exec("DROP TABLE IF EXISTS box_alerts CASCADE")
		db.Exec("DROP TABLE IF EXISTS box_events CASCADE")
		db.Exec("DROP TABLE IF EXISTS box_slots CASCADE")
		db.Exec("DROP TABLE IF EXISTS smart_boxes CASCADE")
		db.Exec("DROP TABLE IF EXISTS user_achievements CASCADE")
		db.Exec("DROP TABLE IF EXISTS points_histories CASCADE")
		db.Exec("DROP TABLE IF EXISTS reward_redemptions CASCADE")
		db.Exec("DROP TABLE IF EXISTS user_points CASCADE")
		db.Exec("DROP TABLE IF EXISTS rewards CASCADE")
		db.Exec("DROP TABLE IF EXISTS medication_logs CASCADE")
		db.Exec("DROP TABLE IF EXISTS schedules CASCADE")
		db.Exec("DROP TABLE IF EXISTS medicines CASCADE")
		db.Exec("DROP TABLE IF EXISTS member_remarks CASCADE")
		db.Exec("DROP TABLE IF EXISTS family_invites CASCADE")
		db.Exec("DROP TABLE IF EXISTS family_members CASCADE")
		db.Exec("DROP TABLE IF EXISTS families CASCADE")
		db.Exec("DROP TABLE IF EXISTS users CASCADE")
		if err := db.AutoMigrate(allModels...); err != nil {
			log.Fatalf("failed to migrate after recreate: %v", err)
		}
	}

	// 初始化各层
	userRepo := repository.NewUserRepo(db)
	familyRepo := repository.NewFamilyRepo(db)
	medicineRepo := repository.NewMedicineRepo(db)
	scheduleRepo := repository.NewScheduleRepo(db)
	rewardRepo := repository.NewRewardRepo(db)
	smartBoxRepo := repository.NewSmartBoxRepo(db)
	authSvc := service.NewAuthService(userRepo)
	familySvc := service.NewFamilyService(familyRepo)
	medicineSvc := service.NewMedicineService(medicineRepo, familyRepo)
	scheduleSvc := service.NewScheduleService(scheduleRepo, familyRepo, medicineRepo, rewardRepo)
	rewardSvc := service.NewRewardService(rewardRepo, familyRepo)
	smartBoxSvc := service.NewSmartBoxService(smartBoxRepo, familyRepo, scheduleRepo)
	authHandler := handler.NewAuthHandler(authSvc, cfg)
	familyHandler := handler.NewFamilyHandler(familySvc)
	medicineHandler := handler.NewMedicineHandler(medicineSvc)
	scheduleHandler := handler.NewScheduleHandler(scheduleSvc)
	rewardHandler := handler.NewRewardHandler(rewardSvc)
	smartBoxHandler := handler.NewSmartBoxHandler(smartBoxSvc)
	uploadHandler := handler.NewUploadHandler("./uploads", fmt.Sprintf("http://localhost:%d", cfg.Server.Port))
	aiHandler := handler.NewAIHandler(cfg)
	speechHandler := handler.NewSpeechHandler(cfg)

	// 启动路由
	r := router.Setup(cfg, authHandler, familyHandler, uploadHandler, medicineHandler, scheduleHandler, rewardHandler, aiHandler, speechHandler, smartBoxHandler)
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
