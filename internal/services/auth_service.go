package services

import (
	"errors"

	"company-share/internal/dto"
	"company-share/internal/models"
	"company-share/internal/repositories"
	"company-share/internal/utils"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

var (
	ErrEmailExists       = errors.New("邮箱已被注册")
	ErrInvalidCredential = errors.New("邮箱或密码错误")
	ErrUserNotFound      = errors.New("用户不存在")
)

// AuthService 负责用户注册、登录、资料编辑等认证业务。
type AuthService struct {
	users  *repositories.UserRepository
	jwt    *utils.JWTManager
	logger *zap.Logger
}

func NewAuthService(users *repositories.UserRepository, jwt *utils.JWTManager, logger *zap.Logger) *AuthService {
	return &AuthService{users: users, jwt: jwt, logger: logger}
}

// Register 注册新成员（首个用户之外默认为普通成员，首个用户由 seed 设为管理员）。
func (s *AuthService) Register(req dto.RegisterRequest) (*dto.LoginResponse, error) {
	// 规范化在格式校验之前进行，使本服务自身成为邮箱身份的单一来源——
	// 不依赖调用方是否已规范化。注册存储、查重、登录查询必须共用同一规范键，
	// 否则大小写/空白差异会让查重漏判、唯一索引抛原始数据库错误、或登录找不到账号。
	email := dto.NormalizeEmail(req.Email)
	if !utils.IsValidEmail(email) {
		return nil, errors.New("邮箱格式不正确")
	}
	if existing, err := s.users.FindByEmail(email); err == nil && existing != nil {
		return nil, ErrEmailExists
	}

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Email:        email,
		PasswordHash: hash,
		Name:         req.Name,
		Role:         models.RoleMember,
	}
	if err := s.users.Create(user); err != nil {
		// 并发场景下查重与写入之间存在 TOCTOU 窗口：唯一索引是最后一道防线。
		// 此处把唯一键冲突归一为 ErrEmailExists，避免原始数据库错误透出到客户端。
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrEmailExists
		}
		return nil, err
	}

	token, err := s.jwt.Generate(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}
	s.logger.Info("用户注册", zap.String("email", user.Email))
	return &dto.LoginResponse{Token: token, User: dto.ToUserDTO(user)}, nil
}

// Login 校验凭据并签发令牌。
func (s *AuthService) Login(req dto.LoginRequest) (*dto.LoginResponse, error) {
	user, err := s.users.FindByEmail(dto.NormalizeEmail(req.Email))
	if err != nil {
		return nil, ErrInvalidCredential
	}
	if !utils.CheckPassword(user.PasswordHash, req.Password) {
		return nil, ErrInvalidCredential
	}
	token, err := s.jwt.Generate(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}
	s.logger.Info("用户登录", zap.String("email", user.Email))
	return &dto.LoginResponse{Token: token, User: dto.ToUserDTO(user)}, nil
}

// GetByID 返回用户 DTO。
func (s *AuthService) GetByID(id string) (*dto.UserDTO, error) {
	user, err := s.users.FindByID(id)
	if err != nil {
		return nil, ErrUserNotFound
	}
	udto := dto.ToUserDTO(user)
	return &udto, nil
}

// UpdateProfile 更新昵称与头像。
func (s *AuthService) UpdateProfile(id string, req dto.UpdateProfileRequest) (*dto.UserDTO, error) {
	user, err := s.users.FindByID(id)
	if err != nil {
		return nil, ErrUserNotFound
	}
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	if err := s.users.Update(user); err != nil {
		return nil, err
	}
	udto := dto.ToUserDTO(user)
	return &udto, nil
}
