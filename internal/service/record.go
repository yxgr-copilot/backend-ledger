// internal/service/record.go
// 记录业务逻辑层
// 处理记账记录的增删改查和批量同步
package service

import (
	"errors"
	"time"

	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/repository"
)

// RecordService 记录服务
type RecordService struct {
	recordRepo   *repository.RecordRepository
	categoryRepo *repository.CategoryRepository
}

// NewRecordService 创建记录服务实例
func NewRecordService() *RecordService {
	return &RecordService{
		recordRepo:   repository.NewRecordRepository(),
		categoryRepo: repository.NewCategoryRepository(),
	}
}

// Create 创建记录
func (s *RecordService) Create(userID uint, req *model.RecordCreateReq) (*model.Record, error) {
	// 验证分类是否存在
	category, err := s.categoryRepo.FindByID(req.CategoryID)
	if err != nil {
		return nil, errors.New("分类不存在")
	}

	// 解析日期
	recordDate, err := time.Parse("2006-01-02", req.RecordDate)
	if err != nil {
		return nil, errors.New("日期格式错误，应为 YYYY-MM-DD")
	}

	// 构建记录
	now := time.Now()
	record := &model.Record{
		UUID:             req.UUID,
		UserID:           userID,
		CategoryID:       req.CategoryID,
		Title:            req.Title,
		Amount:           req.Amount,
		Type:             req.Type,
		Note:             req.Note,
		RecordDate:       recordDate,
		ClientCreatedAt:  &now,
		Status:           1,
	}

	if err := s.recordRepo.Create(record); err != nil {
		return nil, errors.New("创建记录失败")
	}

	// 填充分类信息
	record.CategoryName = category.Name
	record.CategoryIcon = category.Icon

	return record, nil
}

// Get 获取单条记录
func (s *RecordService) Get(userID, id uint) (*model.Record, error) {
	record, err := s.recordRepo.FindByID(userID, id)
	if err != nil {
		return nil, errors.New("记录不存在")
	}
	return record, nil
}

// List 获取记录列表
func (s *RecordService) List(userID uint, page, size int, recordType *string, categoryID *uint, startDate, endDate *string) ([]model.Record, int64, error) {
	// 解析日期范围
	var start, end *time.Time
	if startDate != nil {
		t, err := time.Parse("2006-01-02", *startDate)
		if err == nil {
			start = &t
		}
	}
	if endDate != nil {
		t, err := time.Parse("2006-01-02", *endDate)
		if err == nil {
			end = &t
		}
	}

	return s.recordRepo.List(userID, page, size, recordType, categoryID, start, end)
}

// Update 更新记录
func (s *RecordService) Update(userID, id uint, req *model.RecordUpdateReq) (*model.Record, error) {
	// 查找记录
	record, err := s.recordRepo.FindByID(userID, id)
	if err != nil {
		return nil, errors.New("记录不存在")
	}

	// 更新字段
	if req.CategoryID != nil {
		// 验证分类
		if _, err := s.categoryRepo.FindByID(*req.CategoryID); err != nil {
			return nil, errors.New("分类不存在")
		}
		record.CategoryID = *req.CategoryID
	}
	if req.Title != nil {
		record.Title = *req.Title
	}
	if req.Amount != nil {
		record.Amount = *req.Amount
	}
	if req.Type != nil {
		record.Type = *req.Type
	}
	if req.Note != nil {
		record.Note = *req.Note
	}
	if req.RecordDate != nil {
		t, err := time.Parse("2006-01-02", *req.RecordDate)
		if err != nil {
			return nil, errors.New("日期格式错误")
		}
		record.RecordDate = t
	}

	if err := s.recordRepo.Update(record); err != nil {
		return nil, errors.New("更新记录失败")
	}

	return record, nil
}

// Delete 删除记录（软删除）
func (s *RecordService) Delete(userID, id uint) error {
	return s.recordRepo.SoftDelete(userID, id)
}

// Sync 批量同步记录
// 根据UUID去重，已存在的跳过，新的插入
func (s *RecordService) Sync(userID uint, req *model.RecordSyncReq) (synced, duplicates, failed int, err error) {
	for _, item := range req.Records {
		// 检查UUID是否已存在
		existing, _ := s.recordRepo.FindByUUID(item.UUID)
		if existing != nil {
			duplicates++
			continue
		}

		// 创建记录
		_, err := s.Create(userID, &item)
		if err != nil {
			failed++
			continue
		}
		synced++
	}

	return
}
