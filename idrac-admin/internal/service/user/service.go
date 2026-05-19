package user

import (
	"errors"
	"time"

	"github.com/idrac/idrac-admin/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Service {
	return &Service{db: db}
}

// RecordLogin 记录最近登录时间与 IP
func (s *Service) RecordLogin(userID uint64, ip string) error {
	now := time.Now()
	return s.db.Model(&model.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"last_login_at": &now,
		"last_login_ip": ip,
	}).Error
}

// VerifyPassword 校验账号密码
func (s *Service) VerifyPassword(username, password string) (*model.User, error) {
	var u model.User
	if err := s.db.Where("username = ?", username).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, err
	}
	if u.Status != model.UserStatusEnabled {
		return nil, errors.New("用户已被禁用")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, errors.New("用户名或密码错误")
	}
	return &u, nil
}

// UpdateLoginInfo 更新登录信息
func (s *Service) UpdateLoginInfo(id uint64, ip string) error {
	now := time.Now()
	return s.db.Model(&model.User{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"last_login_at": &now,
			"last_login_ip": ip,
		}).Error
}

// GetByID 按 ID 获取
func (s *Service) GetByID(id uint64) (*model.User, error) {
	var u model.User
	if err := s.db.First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// List 列表（分页）
func (s *Service) List(page, size int, keyword string) ([]*model.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 200 {
		size = 20
	}
	q := s.db.Model(&model.User{})
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("username LIKE ? OR nickname LIKE ? OR email LIKE ?", like, like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*model.User
	if err := q.Order("id DESC").Limit(size).Offset((page - 1) * size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// CreateInput 创建用户参数
type CreateInput struct {
	Username string
	Password string
	Nickname string
	Email    string
	Phone    string
	Role     string
	Remark   string
}

// Create 创建用户
func (s *Service) Create(in *CreateInput) (*model.User, error) {
	if in.Username == "" || in.Password == "" {
		return nil, errors.New("用户名和密码不能为空")
	}
	if len(in.Password) < 8 {
		return nil, errors.New("密码长度不能少于 8 位")
	}
	if in.Role == "" {
		in.Role = model.RoleViewer
	}

	var cnt int64
	if err := s.db.Model(&model.User{}).Where("username = ?", in.Username).Count(&cnt).Error; err != nil {
		return nil, err
	}
	if cnt > 0 {
		return nil, errors.New("用户名已存在")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := &model.User{
		Username:      in.Username,
		PasswordHash:  string(hash),
		Nickname:      in.Nickname,
		Email:         in.Email,
		Phone:         in.Phone,
		Role:          in.Role,
		Status:        model.UserStatusEnabled,
		MustChangePwd: true,
		Remark:        in.Remark,
	}
	if err := s.db.Create(u).Error; err != nil {
		return nil, err
	}
	return u, nil
}

// UpdateInput 更新参数（不含密码）
type UpdateInput struct {
	Nickname string
	Email    string
	Phone    string
	Role     string
	Status   *int
	Remark   string
}

// Update 更新用户
func (s *Service) Update(id uint64, in *UpdateInput) error {
	fields := map[string]interface{}{}
	if in.Nickname != "" {
		fields["nickname"] = in.Nickname
	}
	if in.Email != "" {
		fields["email"] = in.Email
	}
	if in.Phone != "" {
		fields["phone"] = in.Phone
	}
	if in.Role != "" {
		fields["role"] = in.Role
	}
	if in.Status != nil {
		fields["status"] = *in.Status
	}
	fields["remark"] = in.Remark
	if len(fields) == 0 {
		return nil
	}
	return s.db.Model(&model.User{}).Where("id = ?", id).Updates(fields).Error
}

// ResetPassword 管理员重置密码
func (s *Service) ResetPassword(id uint64, newPassword string) error {
	if len(newPassword) < 8 {
		return errors.New("密码长度不能少于 8 位")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.db.Model(&model.User{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"password_hash":   string(hash),
			"must_change_pwd": true,
		}).Error
}

// ChangePassword 用户自己修改密码（需校验旧密码）
func (s *Service) ChangePassword(id uint64, oldPwd, newPwd string) error {
	if len(newPwd) < 8 {
		return errors.New("新密码长度不能少于 8 位")
	}
	var u model.User
	if err := s.db.First(&u, id).Error; err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(oldPwd)); err != nil {
		return errors.New("原密码错误")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPwd), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.db.Model(&model.User{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"password_hash":   string(hash),
			"must_change_pwd": false,
		}).Error
}

// Delete 删除用户（软删除）
func (s *Service) Delete(id uint64) error {
	if id == 1 {
		return errors.New("不能删除默认管理员")
	}
	return s.db.Delete(&model.User{}, id).Error
}
