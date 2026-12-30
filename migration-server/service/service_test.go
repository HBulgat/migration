package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/service"
	"github.com/HBulgat/migration-server/store/configstore"
)

type stubCELValidator struct {
	err error
}

func (s stubCELValidator) ValidateCEL(expr string) error {
	return s.err
}

func TestTaskService_LifecycleAndValidation(t *testing.T) {
	ctx := context.Background()
	store := configstore.NewMemoryStore()
	svc := service.NewTaskService(store)

	// 默认状态为 1 (OLD)
	created, err := svc.Create(ctx, " order-create ", 0, "initial")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if created.MigrationKey != "order-create" || created.Status != model.StatusOld {
		t.Fatalf("unexpected created task: %+v", created)
	}

	// 非法阶段返回 ErrInvalidParam
	if _, err := svc.Create(ctx, "bad-task", 99, ""); !errors.Is(err, model.ErrInvalidParam) {
		t.Fatalf("expected ErrInvalidParam for invalid status, got %v", err)
	}

	// 部分更新：仅改 status 时保留原 description
	st := model.StatusValidationGray
	updated, err := svc.Update(ctx, "order-create", &st, nil)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated.Status != model.StatusValidationGray || updated.Description != "initial" {
		t.Fatalf("expected description preserved on partial update, got %+v", updated)
	}

	// 关键词过滤
	_, _ = svc.Create(ctx, "user-profile", model.StatusOld, "user")
	list, err := svc.ListFiltered(ctx, "order")
	if err != nil || len(list) != 1 || list[0].MigrationKey != "order-create" {
		t.Fatalf("unexpected filtered tasks: %+v err=%v", list, err)
	}
}

func TestRuleService_DiffRuleCELValidationAndEnableToggle(t *testing.T) {
	ctx := context.Background()
	store := configstore.NewMemoryStore()

	// 校验器返回错误时，SCRIPT 规则应拒绝创建并返回 ErrInvalidParam
	badSvc := service.NewRuleService(store, stubCELValidator{err: errors.New("syntax error")})
	_, err := badSvc.CreateDiffRule(ctx, &model.DiffRule{
		MigrationKey: "k1",
		RuleType:     model.DiffRuleScript,
		FieldPath:    "$.price",
		RuleValue:    "bad(((",
	})
	if !errors.Is(err, model.ErrInvalidParam) {
		t.Fatalf("expected ErrInvalidParam on bad CEL, got %v", err)
	}

	// 校验通过时自动生成 ID，并支持启停切换
	okSvc := service.NewRuleService(store, stubCELValidator{})
	created, err := okSvc.CreateDiffRule(ctx, &model.DiffRule{
		MigrationKey: "k1",
		RuleType:     model.DiffRuleIgnore,
		FieldPath:    "$.timestamp",
		Enable:       true,
	})
	if err != nil || created.RuleID == "" {
		t.Fatalf("CreateDiffRule failed: rule=%+v err=%v", created, err)
	}

	toggled, err := okSvc.UpdateDiffRuleEnable(ctx, "k1", created.RuleID, false)
	if err != nil || toggled.Enable {
		t.Fatalf("UpdateDiffRuleEnable failed: rule=%+v err=%v", toggled, err)
	}

	if _, err := okSvc.UpdateDiffRuleEnable(ctx, "k1", "non-existent", true); !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for missing diff rule, got %v", err)
	}

	// GrayRule 启停切换
	gr, err := okSvc.CreateGrayRule(ctx, &model.GrayRule{
		MigrationKey: "k1",
		RuleType:     model.GrayRulePercentage,
		RuleValue:    "20",
		Enable:       true,
	})
	if err != nil || gr.RuleID == "" {
		t.Fatalf("CreateGrayRule failed: rule=%+v err=%v", gr, err)
	}
	grToggled, err := okSvc.UpdateGrayRuleEnable(ctx, "k1", gr.RuleID, false)
	if err != nil || grToggled.Enable {
		t.Fatalf("UpdateGrayRuleEnable failed: rule=%+v err=%v", grToggled, err)
	}
}

func TestAlertService_DefaultsAndToggle(t *testing.T) {
	ctx := context.Background()
	store := configstore.NewMemoryStore()
	svc := service.NewAlertService(store)

	// 渠道留空时默认填充 FEISHU，并自动生成 RuleID
	rule, err := svc.CreateAlertRule(ctx, &model.AlertRule{
		MigrationKey: "k1",
		Name:         "default-feishu",
		Enable:       true,
	})
	if err != nil {
		t.Fatalf("CreateAlertRule failed: %v", err)
	}
	if rule.RuleID == "" || rule.Channel != model.AlertChannelFeishu {
		t.Fatalf("unexpected alert rule defaults: %+v", rule)
	}

	toggled, err := svc.UpdateAlertRuleEnable(ctx, "k1", rule.RuleID, false)
	if err != nil || toggled.Enable {
		t.Fatalf("UpdateAlertRuleEnable failed: rule=%+v err=%v", toggled, err)
	}

	// 模板创建与部分更新
	tpl, err := svc.CreateAlertTemplate(ctx, &model.AlertTemplate{
		TemplateKey: "tpl-1",
		Name:        "Feishu Tpl",
		Template:    `{"msg":"hi"}`,
	})
	if err != nil || tpl.Channel != model.AlertChannelFeishu {
		t.Fatalf("CreateAlertTemplate failed: tpl=%+v err=%v", tpl, err)
	}
	newName := "Updated Name"
	updatedTpl, err := svc.PatchAlertTemplate(ctx, "tpl-1", &newName, nil, nil)
	if err != nil || updatedTpl.Name != "Updated Name" || updatedTpl.Template != `{"msg":"hi"}` {
		t.Fatalf("PatchAlertTemplate failed: tpl=%+v err=%v", updatedTpl, err)
	}
}
