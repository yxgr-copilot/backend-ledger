// internal/service/category.go
// 分类业务逻辑层
// 处理分类的查询、创建、更新、删除
package service

import (
	"errors"

	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/repository"
)

// CategoryService 分类服务
type CategoryService struct {
	categoryRepo *repository.CategoryRepository
}

// NewCategoryService 创建分类服务实例
func NewCategoryService() *CategoryService {
	return &CategoryService{
		categoryRepo: repository.NewCategoryRepository(),
	}
}

// GetAll 获取所有分类（预设+用户自定义），按类型分组返回
func (s *CategoryService) GetAll(userID uint, categoryType *string) (map[string][]model.Category, error) {
	defaultCats, userCats, err := s.categoryRepo.GetAllCategories(userID, categoryType)
	if err != nil {
		return nil, err
	}

	// 合并预设和自定义分类
	result := make(map[string][]model.Category)
	result["expense"] = []model.Category{}
	result["income"] = []model.Category{}

	// 添加预设分类
	for _, cat := range defaultCats {
		result[cat.Type] = append(result[cat.Type], cat)
	}

	// 添加用户自定义分类
	for _, cat := range userCats {
		result[cat.Type] = append(result[cat.Type], cat)
	}

	return result, nil
}

// Create 创建自定义分类
func (s *CategoryService) Create(userID uint, req *model.CategoryCreateReq) (*model.Category, error) {
	// 检查名称是否重复
	existing, _ := s.categoryRepo.GetUserCategories(userID, &req.Type)
	for _, cat := range existing {
		if cat.Name == req.Name {
			return nil, errors.New("分类名称已存在")
		}
	}

	category := &model.Category{
		UserID:    &userID,
		Name:      req.Name,
		Icon:      req.Icon,
		Type:      req.Type,
		SortOrder: 0,
		IsDefault: false,
		Status:    1,
	}

	if err := s.categoryRepo.Create(category); err != nil {
		return nil, errors.New("创建分类失败")
	}

	return category, nil
}

// Update 更新自定义分类
func (s *CategoryService) Update(userID, id uint, req *model.CategoryUpdateReq) error {
	fields := make(map[string]interface{})

	if req.Name != nil {
		fields["name"] = *req.Name
	}
	if req.Icon != nil {
		fields["icon"] = *req.Icon
	}

	if len(fields) == 0 {
		return errors.New("没有需要更新的字段")
	}

	return s.categoryRepo.Update(userID, id, fields)
}

// Delete 删除自定义分类
func (s *CategoryService) Delete(userID, id uint) error {
	return s.categoryRepo.Delete(userID, id)
}
