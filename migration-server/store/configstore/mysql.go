package configstore

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/utils"
	mysqlDriver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

type taskRow struct {
	MigrationKey string    `gorm:"column:migration_key;type:varchar(64);primaryKey"`
	Status       int       `gorm:"column:status;not null;default:1"`
	Description  string    `gorm:"column:description;type:varchar(512)"`
	CreateTime   time.Time `gorm:"column:create_time;not null"`
	UpdateTime   time.Time `gorm:"column:update_time;not null"`
}

func (taskRow) TableName() string { return "migration_task" }

type grayRuleRow struct {
	RuleID       string    `gorm:"column:rule_id;type:varchar(64);primaryKey"`
	MigrationKey string    `gorm:"column:migration_key;type:varchar(64);not null;index:idx_gray_migration_key"`
	RuleType     string    `gorm:"column:rule_type;type:varchar(32);not null"`
	RuleValue    string    `gorm:"column:rule_value;type:text"`
	Enable       bool      `gorm:"column:enable;not null;default:1"`
	CreateTime   time.Time `gorm:"column:create_time;not null"`
	UpdateTime   time.Time `gorm:"column:update_time;not null"`
}

func (grayRuleRow) TableName() string { return "gray_rule" }

type diffRuleRow struct {
	RuleID       string    `gorm:"column:rule_id;type:varchar(64);primaryKey"`
	MigrationKey string    `gorm:"column:migration_key;type:varchar(64);not null;index:idx_diff_rule_migration_key"`
	RuleType     string    `gorm:"column:rule_type;type:varchar(32);not null"`
	FieldPath    string    `gorm:"column:field_path;type:varchar(256);not null"`
	RuleValue    string    `gorm:"column:rule_value;type:text"`
	Enable       bool      `gorm:"column:enable;not null;default:1"`
	Weight       int       `gorm:"column:weight;not null;default:0"`
	CreateTime   time.Time `gorm:"column:create_time;not null"`
	UpdateTime   time.Time `gorm:"column:update_time;not null"`
}

func (diffRuleRow) TableName() string { return "diff_rule" }

type alertRuleRow struct {
	RuleID        string    `gorm:"column:rule_id;type:varchar(64);primaryKey"`
	MigrationKey  string    `gorm:"column:migration_key;type:varchar(64);not null;index:idx_alert_rule_migration_key"`
	Name          string    `gorm:"column:name;type:varchar(128);not null"`
	Enable        bool      `gorm:"column:enable;not null;default:1"`
	Channel       string    `gorm:"column:channel;type:varchar(32);not null"`
	TemplateKey   string    `gorm:"column:template_key;type:varchar(64)"`
	ReceiversJSON string    `gorm:"column:receivers_json;type:text"`
	CreateTime    time.Time `gorm:"column:create_time;not null"`
	UpdateTime    time.Time `gorm:"column:update_time;not null"`
}

func (alertRuleRow) TableName() string { return "alert_rule" }

type alertTemplateRow struct {
	TemplateKey  string    `gorm:"column:template_key;type:varchar(64);primaryKey"`
	Name         string    `gorm:"column:name;type:varchar(128);not null"`
	Channel      string    `gorm:"column:channel;type:varchar(32);not null"`
	TemplateJSON string    `gorm:"column:template_json;type:mediumtext"`
	CreateTime   time.Time `gorm:"column:create_time;not null"`
	UpdateTime   time.Time `gorm:"column:update_time;not null"`
}

func (alertTemplateRow) TableName() string { return "alert_template" }

type sdkTokenRow struct {
	TokenID     string     `gorm:"column:token_id;type:varchar(64);primaryKey"`
	Name        string     `gorm:"column:name;type:varchar(128);not null"`
	Description string     `gorm:"column:description;type:varchar(512)"`
	TokenPrefix string     `gorm:"column:token_prefix;type:varchar(32);not null"`
	TokenHash   string     `gorm:"column:token_hash;type:varchar(128);not null;uniqueIndex:uk_sdk_token_hash"`
	Enable      bool       `gorm:"column:enable;not null;default:1"`
	ExpiresAt   *time.Time `gorm:"column:expires_at"`
	CreateTime  time.Time  `gorm:"column:create_time;not null"`
	UpdateTime  time.Time  `gorm:"column:update_time;not null"`
}

func (sdkTokenRow) TableName() string { return "sdk_token" }

// MySQLStore 通过 GORM 将迁移配置持久化到 MySQL。
type MySQLStore struct {
	db *gorm.DB
}

func NewMySQLStore(db *gorm.DB) (*MySQLStore, error) {
	if err := db.AutoMigrate(&taskRow{}, &grayRuleRow{}, &diffRuleRow{}, &alertRuleRow{}, &alertTemplateRow{}, &sdkTokenRow{}); err != nil {
		return nil, err
	}
	return &MySQLStore{db: db}, nil
}

func isDuplicateKey(err error) bool {
	var me *mysqlDriver.MySQLError
	if errors.As(err, &me) && me.Number == 1062 {
		return true
	}
	return errors.Is(err, gorm.ErrDuplicatedKey)
}

// --- 迁移任务 ---

func (s *MySQLStore) CreateTask(ctx context.Context, task *model.MigrationTask) error {
	now := time.Now()
	row := taskRow{
		MigrationKey: task.MigrationKey,
		Status:       int(task.Status),
		Description:  task.Description,
		CreateTime:   utils.CoalesceTime(task.CreateTime, now),
		UpdateTime:   utils.CoalesceTime(task.UpdateTime, now),
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		if isDuplicateKey(err) {
			return model.ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (s *MySQLStore) UpdateTask(ctx context.Context, task *model.MigrationTask) error {
	res := s.db.WithContext(ctx).Model(&taskRow{}).
		Where("migration_key = ?", task.MigrationKey).
		Updates(map[string]any{
			"status":      int(task.Status),
			"description": task.Description,
			"update_time": time.Now(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (s *MySQLStore) GetTask(ctx context.Context, migrationKey string) (*model.MigrationTask, error) {
	var row taskRow
	if err := s.db.WithContext(ctx).Where("migration_key = ?", migrationKey).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &model.MigrationTask{
		MigrationKey: row.MigrationKey,
		Status:       model.MigrationTaskStatus(row.Status),
		Description:  row.Description,
		CreateTime:   row.CreateTime,
		UpdateTime:   row.UpdateTime,
	}, nil
}

func (s *MySQLStore) ListTasks(ctx context.Context) ([]*model.MigrationTask, error) {
	var rows []taskRow
	if err := s.db.WithContext(ctx).Order("migration_key ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]*model.MigrationTask, 0, len(rows))
	for _, r := range rows {
		res = append(res, &model.MigrationTask{
			MigrationKey: r.MigrationKey,
			Status:       model.MigrationTaskStatus(r.Status),
			Description:  r.Description,
			CreateTime:   r.CreateTime,
			UpdateTime:   r.UpdateTime,
		})
	}
	return res, nil
}

func (s *MySQLStore) DeleteTask(ctx context.Context, migrationKey string) error {
	res := s.db.WithContext(ctx).Where("migration_key = ?", migrationKey).Delete(&taskRow{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}

// --- 灰度规则 ---

func (s *MySQLStore) CreateGrayRule(ctx context.Context, rule *model.GrayRule) error {
	now := time.Now()
	row := grayRuleRow{
		RuleID:       rule.RuleID,
		MigrationKey: rule.MigrationKey,
		RuleType:     string(rule.RuleType),
		RuleValue:    rule.RuleValue,
		Enable:       rule.Enable,
		CreateTime:   utils.CoalesceTime(rule.CreateTime, now),
		UpdateTime:   utils.CoalesceTime(rule.UpdateTime, now),
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		if isDuplicateKey(err) {
			return model.ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (s *MySQLStore) UpdateGrayRule(ctx context.Context, rule *model.GrayRule) error {
	res := s.db.WithContext(ctx).Model(&grayRuleRow{}).
		Where("rule_id = ? AND migration_key = ?", rule.RuleID, rule.MigrationKey).
		Updates(map[string]any{
			"rule_type":   string(rule.RuleType),
			"rule_value":  rule.RuleValue,
			"enable":      rule.Enable,
			"update_time": time.Now(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (s *MySQLStore) ListGrayRules(ctx context.Context, migrationKey string) ([]*model.GrayRule, error) {
	var rows []grayRuleRow
	if err := s.db.WithContext(ctx).
		Where("migration_key = ?", migrationKey).
		Order("rule_id ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]*model.GrayRule, 0, len(rows))
	for _, r := range rows {
		res = append(res, &model.GrayRule{
			RuleID:       r.RuleID,
			MigrationKey: r.MigrationKey,
			RuleType:     model.GrayRuleType(r.RuleType),
			RuleValue:    r.RuleValue,
			Enable:       r.Enable,
			CreateTime:   r.CreateTime,
			UpdateTime:   r.UpdateTime,
		})
	}
	return res, nil
}

func (s *MySQLStore) DeleteGrayRule(ctx context.Context, migrationKey, ruleID string) error {
	res := s.db.WithContext(ctx).
		Where("migration_key = ? AND rule_id = ?", migrationKey, ruleID).
		Delete(&grayRuleRow{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}

// --- Diff 规则 ---

func (s *MySQLStore) CreateDiffRule(ctx context.Context, rule *model.DiffRule) error {
	now := time.Now()
	row := diffRuleRow{
		RuleID:       rule.RuleID,
		MigrationKey: rule.MigrationKey,
		RuleType:     string(rule.RuleType),
		FieldPath:    rule.FieldPath,
		RuleValue:    rule.RuleValue,
		Enable:       rule.Enable,
		Weight:       rule.Weight,
		CreateTime:   utils.CoalesceTime(rule.CreateTime, now),
		UpdateTime:   utils.CoalesceTime(rule.UpdateTime, now),
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		if isDuplicateKey(err) {
			return model.ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (s *MySQLStore) UpdateDiffRule(ctx context.Context, rule *model.DiffRule) error {
	res := s.db.WithContext(ctx).Model(&diffRuleRow{}).
		Where("rule_id = ? AND migration_key = ?", rule.RuleID, rule.MigrationKey).
		Updates(map[string]any{
			"rule_type":   string(rule.RuleType),
			"field_path":  rule.FieldPath,
			"rule_value":  rule.RuleValue,
			"enable":      rule.Enable,
			"weight":      rule.Weight,
			"update_time": time.Now(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (s *MySQLStore) ListDiffRules(ctx context.Context, migrationKey string) ([]*model.DiffRule, error) {
	var rows []diffRuleRow
	if err := s.db.WithContext(ctx).
		Where("migration_key = ?", migrationKey).
		Order("weight DESC, rule_id ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]*model.DiffRule, 0, len(rows))
	for _, r := range rows {
		res = append(res, &model.DiffRule{
			RuleID:       r.RuleID,
			MigrationKey: r.MigrationKey,
			RuleType:     model.DiffRuleType(r.RuleType),
			FieldPath:    r.FieldPath,
			RuleValue:    r.RuleValue,
			Enable:       r.Enable,
			Weight:       r.Weight,
			CreateTime:   r.CreateTime,
			UpdateTime:   r.UpdateTime,
		})
	}
	return res, nil
}

func (s *MySQLStore) DeleteDiffRule(ctx context.Context, migrationKey, ruleID string) error {
	res := s.db.WithContext(ctx).
		Where("migration_key = ? AND rule_id = ?", migrationKey, ruleID).
		Delete(&diffRuleRow{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}

// --- 告警规则 ---

func (s *MySQLStore) CreateAlertRule(ctx context.Context, rule *model.AlertRule) error {
	now := time.Now()
	receivers, err := json.Marshal(utils.NonNilSlice(rule.Receivers))
	if err != nil {
		return err
	}
	row := alertRuleRow{
		RuleID:        rule.RuleID,
		MigrationKey:  rule.MigrationKey,
		Name:          rule.Name,
		Enable:        rule.Enable,
		Channel:       string(rule.Channel),
		TemplateKey:   rule.TemplateKey,
		ReceiversJSON: string(receivers),
		CreateTime:    utils.CoalesceTime(rule.CreateTime, now),
		UpdateTime:    utils.CoalesceTime(rule.UpdateTime, now),
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		if isDuplicateKey(err) {
			return model.ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (s *MySQLStore) UpdateAlertRule(ctx context.Context, rule *model.AlertRule) error {
	receivers, err := json.Marshal(utils.NonNilSlice(rule.Receivers))
	if err != nil {
		return err
	}
	res := s.db.WithContext(ctx).Model(&alertRuleRow{}).
		Where("rule_id = ? AND migration_key = ?", rule.RuleID, rule.MigrationKey).
		Updates(map[string]any{
			"name":           rule.Name,
			"enable":         rule.Enable,
			"channel":        string(rule.Channel),
			"template_key":   rule.TemplateKey,
			"receivers_json": string(receivers),
			"update_time":    time.Now(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (s *MySQLStore) ListAlertRules(ctx context.Context, migrationKey string) ([]*model.AlertRule, error) {
	var rows []alertRuleRow
	if err := s.db.WithContext(ctx).
		Where("migration_key = ?", migrationKey).
		Order("rule_id ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]*model.AlertRule, 0, len(rows))
	for _, r := range rows {
		var receivers []string
		if r.ReceiversJSON != "" {
			_ = json.Unmarshal([]byte(r.ReceiversJSON), &receivers)
		}
		if receivers == nil {
			receivers = []string{}
		}
		res = append(res, &model.AlertRule{
			RuleID:       r.RuleID,
			MigrationKey: r.MigrationKey,
			Name:         r.Name,
			Enable:       r.Enable,
			Channel:      model.AlertChannel(r.Channel),
			TemplateKey:  r.TemplateKey,
			Receivers:    receivers,
			CreateTime:   r.CreateTime,
			UpdateTime:   r.UpdateTime,
		})
	}
	return res, nil
}

func (s *MySQLStore) DeleteAlertRule(ctx context.Context, migrationKey, ruleID string) error {
	res := s.db.WithContext(ctx).
		Where("migration_key = ? AND rule_id = ?", migrationKey, ruleID).
		Delete(&alertRuleRow{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}

// --- 告警模板 ---

func (s *MySQLStore) CreateAlertTemplate(ctx context.Context, tpl *model.AlertTemplate) error {
	now := time.Now()
	row := alertTemplateRow{
		TemplateKey:  tpl.TemplateKey,
		Name:         tpl.Name,
		Channel:      string(tpl.Channel),
		TemplateJSON: tpl.Template,
		CreateTime:   utils.CoalesceTime(tpl.CreateTime, now),
		UpdateTime:   utils.CoalesceTime(tpl.UpdateTime, now),
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		if isDuplicateKey(err) {
			return model.ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (s *MySQLStore) UpdateAlertTemplate(ctx context.Context, tpl *model.AlertTemplate) error {
	res := s.db.WithContext(ctx).Model(&alertTemplateRow{}).
		Where("template_key = ?", tpl.TemplateKey).
		Updates(map[string]any{
			"name":          tpl.Name,
			"channel":       string(tpl.Channel),
			"template_json": tpl.Template,
			"update_time":   time.Now(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (s *MySQLStore) GetAlertTemplate(ctx context.Context, templateKey string) (*model.AlertTemplate, error) {
	var row alertTemplateRow
	if err := s.db.WithContext(ctx).Where("template_key = ?", templateKey).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &model.AlertTemplate{
		TemplateKey: row.TemplateKey,
		Name:        row.Name,
		Channel:     model.AlertChannel(row.Channel),
		Template:    row.TemplateJSON,
		CreateTime:  row.CreateTime,
		UpdateTime:  row.UpdateTime,
	}, nil
}

func (s *MySQLStore) ListAlertTemplates(ctx context.Context) ([]*model.AlertTemplate, error) {
	var rows []alertTemplateRow
	if err := s.db.WithContext(ctx).Order("template_key ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]*model.AlertTemplate, 0, len(rows))
	for _, r := range rows {
		res = append(res, &model.AlertTemplate{
			TemplateKey: r.TemplateKey,
			Name:        r.Name,
			Channel:     model.AlertChannel(r.Channel),
			Template:    r.TemplateJSON,
			CreateTime:  r.CreateTime,
			UpdateTime:  r.UpdateTime,
		})
	}
	return res, nil
}

// --- SDK 接入凭证 ---

func sdkTokenFromRow(r *sdkTokenRow) *model.SDKToken {
	return &model.SDKToken{
		TokenID:     r.TokenID,
		Name:        r.Name,
		Description: r.Description,
		TokenPrefix: r.TokenPrefix,
		TokenHash:   r.TokenHash,
		Enable:      r.Enable,
		ExpiresAt:   r.ExpiresAt,
		CreateTime:  r.CreateTime,
		UpdateTime:  r.UpdateTime,
	}
}

func (s *MySQLStore) CreateSDKToken(ctx context.Context, tok *model.SDKToken) error {
	now := time.Now()
	row := sdkTokenRow{
		TokenID:     tok.TokenID,
		Name:        tok.Name,
		Description: tok.Description,
		TokenPrefix: tok.TokenPrefix,
		TokenHash:   tok.TokenHash,
		Enable:      tok.Enable,
		ExpiresAt:   tok.ExpiresAt,
		CreateTime:  utils.CoalesceTime(tok.CreateTime, now),
		UpdateTime:  utils.CoalesceTime(tok.UpdateTime, now),
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		if isDuplicateKey(err) {
			return model.ErrAlreadyExists
		}
		return err
	}
	tok.CreateTime = row.CreateTime
	tok.UpdateTime = row.UpdateTime
	return nil
}

func (s *MySQLStore) GetSDKTokenByHash(ctx context.Context, tokenHash string) (*model.SDKToken, error) {
	var row sdkTokenRow
	if err := s.db.WithContext(ctx).Where("token_hash = ?", tokenHash).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return sdkTokenFromRow(&row), nil
}

func (s *MySQLStore) ListSDKTokens(ctx context.Context) ([]*model.SDKToken, error) {
	var rows []sdkTokenRow
	if err := s.db.WithContext(ctx).Order("create_time DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]*model.SDKToken, 0, len(rows))
	for i := range rows {
		res = append(res, sdkTokenFromRow(&rows[i]))
	}
	return res, nil
}

func (s *MySQLStore) UpdateSDKTokenEnable(ctx context.Context, tokenID string, enable bool) (*model.SDKToken, error) {
	res := s.db.WithContext(ctx).Model(&sdkTokenRow{}).
		Where("token_id = ?", tokenID).
		Updates(map[string]any{
			"enable":      enable,
			"update_time": time.Now(),
		})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, model.ErrNotFound
	}
	var row sdkTokenRow
	if err := s.db.WithContext(ctx).Where("token_id = ?", tokenID).First(&row).Error; err != nil {
		return nil, err
	}
	return sdkTokenFromRow(&row), nil
}

func (s *MySQLStore) DeleteSDKToken(ctx context.Context, tokenID string) error {
	res := s.db.WithContext(ctx).Where("token_id = ?", tokenID).Delete(&sdkTokenRow{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}
