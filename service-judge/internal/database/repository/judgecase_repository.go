package repository

import (
	"context"
	"fmt"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"service-judge/internal/database/model"
)

type JudgeCaseRepository interface {
	// 单个操作
	CreateJudgeCase(ctx context.Context, judgeCase *model.DataJudgeCase) error

	// 批量操作
	BatchCreateJudgeCases(judgeCases []*model.DataJudgeCase) error
}

type judgeCaseRepository struct {
	db *gorm.DB
}

func NewJudgeCaseRepository(db *gorm.DB) JudgeCaseRepository {
	return &judgeCaseRepository{
		db: db,
	}
}

var judgeCaseUpdateColumns = []string{
	"input_data",
	"output_data",
	"expected_output",
	"input_file_path",
	"input_file_size",
	"output_file_path",
	"output_file_size",
	"max_time",
	"max_memory",
	"is_sample",
	"score",
	"status",
	"message",
	"exit_code",
	"deleted",
	"update_time",
	"update_user",
}

func judgeCaseUpsert(tx *gorm.DB) *gorm.DB {
	return tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "submit_id"},
			{Name: "case_sign"},
		},
		DoUpdates: clause.AssignmentColumns(judgeCaseUpdateColumns),
	})
}

// CreateJudgeCase 按 (submit_id, case_sign) 幂等写入单个判题用例
func (r *judgeCaseRepository) CreateJudgeCase(ctx context.Context, judgeCase *model.DataJudgeCase) error {
	if r.db == nil {
		return fmt.Errorf("数据库未准备好")
	}

	logx.Infof("开始创建判题用例，问题ID: %s", judgeCase.SubmitID)

	err := judgeCaseUpsert(r.db.WithContext(ctx)).Create(judgeCase).Error
	if err != nil {
		logx.Errorf("创建判题用例失败: %v", err)
		return fmt.Errorf("创建判题用例失败: %v", err)
	}

	logx.Infof("成功创建判题用例，ID: %s", judgeCase.ID)
	return nil
}

// BatchCreateJudgeCases 按 (submit_id, case_sign) 在单事务内分批幂等写入
func (r *judgeCaseRepository) BatchCreateJudgeCases(judgeCases []*model.DataJudgeCase) error {
	if r.db == nil {
		return fmt.Errorf("数据库未准备好")
	}

	if len(judgeCases) == 0 {
		logx.Info("判题用例列表为空，跳过批量创建")
		return nil
	}

	submitID := ""
	if judgeCases[0] != nil {
		submitID = judgeCases[0].SubmitID
	}

	logx.Infof("开始批量写入判题用例，问题ID: %s，数量: %d", submitID, len(judgeCases))

	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := judgeCaseUpsert(tx).CreateInBatches(judgeCases, 100).Error; err != nil {
			return fmt.Errorf("批量写入判题用例失败: %v", err)
		}
		return nil
	})

	if err != nil {
		logx.Errorf("批量写入判题用例失败: %v", err)
		return err
	}

	logx.Infof("成功批量写入判题用例，问题ID: %s，数量: %d", submitID, len(judgeCases))
	return nil
}
