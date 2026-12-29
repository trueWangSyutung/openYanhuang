package model

import (
	"strings"

	"gorm.io/gorm"
)

// AutoMigrate 自动迁移数据库
func AutoMigrate(db *gorm.DB) error {
	dropLegacyUniqueIndex(db, "config_groups", "idx_project_group_code", "project_id")
	dropLegacyUniqueIndex(db, "config_items", "idx_project_key", "project_id")
	db.Exec("DROP INDEX IF EXISTS idx_item_version")

	models := []interface{}{
		&Project{},
		&ConfigGroup{},
		&ConfigItem{},
		&ConfigVersion{},
		&ReleaseStrategy{},
		&StrategyCondition{},
		&StrategyOverride{},
		&Whitelist{},
		&Experiment{},
		&Variant{},
		&ExperimentTargeting{},
		&ExperimentMetric{},
		&ApprovalTicket{},
		&ApprovalRecord{},
		&User{},
		&Role{},
		&Permission{},
		&AuditLog{},
		&App{},
		&Device{},
		&Environment{},
		&EnvironmentSyncRecord{},
		&IPGroup{},
		&IPAddress{},
		&ApprovalRule{},
		&ApprovalTemplate{},
		&AIModel{},
		&AIUsageLog{},
		&AIQuota{},
		&AIInspectionAlert{},
		&ApprovalRuleStep{},
		&NotificationChannel{},
		&ApprovalNotificationLog{},
	}

	if err := db.AutoMigrate(models...); err != nil {
		return err
	}
	// 部署补丁：补齐 user_roles 关联表缺少的列（GORM AutoMigrate 未覆盖）
	db.Exec("ALTER TABLE user_roles ADD COLUMN IF NOT EXISTS project_id uuid")
	db.Exec("ALTER TABLE user_roles ADD COLUMN IF NOT EXISTS deleted_at timestamptz")
	if err := ensureDeviceEventTable(db); err != nil {
		return err
	}
	return ensureExperimentMetricReportTable(db)
}

func ensureDeviceEventTable(db *gorm.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS device_events (
			id UUID NOT NULL DEFAULT gen_random_uuid(),
			event_id VARCHAR(128) NOT NULL,
			project_id UUID NOT NULL,
			app_id UUID NOT NULL,
			device_id VARCHAR(128) NOT NULL,
			environment VARCHAR(32) NOT NULL DEFAULT '',
			event_name VARCHAR(64) NOT NULL,
			event_time TIMESTAMPTZ NOT NULL,
			payload JSONB NOT NULL DEFAULT '{}'::jsonb,
			payload_bytes BIGINT NOT NULL DEFAULT 0,
			ingested_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			PRIMARY KEY (id, event_time)
		) PARTITION BY RANGE (event_time)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_device_events_event_id_time
			ON device_events (event_id, event_time)`,
		`CREATE INDEX IF NOT EXISTS idx_device_events_device_time
			ON device_events (project_id, environment, device_id, event_time DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_device_events_name_time
			ON device_events (project_id, environment, event_name, event_time DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_device_events_time
			ON device_events (event_time DESC)`,
	}
	return execStatements(db, statements)
}

func ensureExperimentMetricReportTable(db *gorm.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS experiment_metric_reports (
			id UUID NOT NULL DEFAULT gen_random_uuid(),
			report_id VARCHAR(128) NOT NULL,
			project_id UUID NOT NULL,
			experiment_id UUID NOT NULL,
			variant_id UUID NOT NULL,
			metric_name VARCHAR(64) NOT NULL,
			value DOUBLE PRECISION NOT NULL DEFAULT 0,
			count BIGINT NOT NULL DEFAULT 1,
			device_id VARCHAR(128) NOT NULL DEFAULT '',
			reported_at TIMESTAMPTZ NOT NULL,
			ingested_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
			PRIMARY KEY (id, reported_at)
		) PARTITION BY RANGE (reported_at)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_experiment_metric_reports_report_id_time
			ON experiment_metric_reports (report_id, reported_at)`,
		`CREATE INDEX IF NOT EXISTS idx_experiment_metric_reports_variant_time
			ON experiment_metric_reports (experiment_id, variant_id, metric_name, reported_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_experiment_metric_reports_project_time
			ON experiment_metric_reports (project_id, experiment_id, reported_at DESC)`,
	}
	return execStatements(db, statements)
}

func execStatements(db *gorm.DB, statements []string) error {
	for _, statement := range statements {
		if err := db.Exec(statement).Error; err != nil {
			return err
		}
	}
	return nil
}

func dropLegacyUniqueIndex(db *gorm.DB, table, indexName, compositeColumn string) {
	var indexDef string
	err := db.Raw(
		"SELECT indexdef FROM pg_indexes WHERE schemaname = current_schema() AND tablename = ? AND indexname = ?",
		table, indexName,
	).Scan(&indexDef).Error
	if err != nil || indexDef == "" {
		return
	}
	if !strings.Contains(indexDef, compositeColumn) {
		db.Exec("DROP INDEX IF EXISTS " + indexName)
	}
}
