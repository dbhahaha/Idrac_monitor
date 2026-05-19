package sso

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/idrac/idrac-admin/internal/model"
	"gorm.io/gorm"
)

// Service 负责管理 SSO Provider 与登录交互
type Service struct {
	db *gorm.DB

	// 内存 state 缓存（OIDC 授权码流程）
	mu       sync.Mutex
	states   map[string]*oidcState
}

func New(db *gorm.DB) *Service {
	s := &Service{db: db, states: make(map[string]*oidcState)}
	go s.gcStates()
	return s
}

// LDAPConfig LDAP 配置 JSON
type LDAPConfig struct {
	URL             string `json:"url"`              // ldap://host:389 或 ldaps://host:636
	BindDN          string `json:"bind_dn"`          // 服务账号 DN
	BindPassword    string `json:"bind_password"`    // 服务账号密码
	BaseDN          string `json:"base_dn"`          // 搜索基础 DN
	UserFilter      string `json:"user_filter"`      // 例如 (sAMAccountName=%s) 或 (uid=%s)
	AttrUsername    string `json:"attr_username"`    // 用户名属性，默认 uid / sAMAccountName
	AttrEmail       string `json:"attr_email"`       // 邮箱属性，默认 mail
	AttrDisplayName string `json:"attr_display_name"`// 昵称属性，默认 displayName / cn
	StartTLS        bool   `json:"start_tls"`        // 是否 StartTLS
	InsecureSkipTLS bool   `json:"insecure_skip_tls"`// 是否跳过 TLS 证书校验
}

// OIDCConfig OIDC 配置 JSON
type OIDCConfig struct {
	Issuer       string   `json:"issuer"`        // 例如 https://login.example.com/realms/master
	ClientID     string   `json:"client_id"`
	ClientSecret string   `json:"client_secret"`
	RedirectURL  string   `json:"redirect_url"`  // 我们提供的回调 URL，例如 https://idrac.example.com/api/v1/sso/callback?provider=12
	Scopes       []string `json:"scopes"`        // 默认 ["openid","profile","email"]
	ClaimUser    string   `json:"claim_user"`    // 用户名 claim，默认 preferred_username
	ClaimEmail   string   `json:"claim_email"`   // 邮箱 claim，默认 email
	ClaimName    string   `json:"claim_name"`    // 显示名 claim，默认 name
}

type oidcState struct {
	ProviderID  uint64
	Redirect    string
	Nonce       string
	ExpiresAt   time.Time
}

// ListEnabled 列出已启用的 provider（公开接口给登录页用）
func (s *Service) ListEnabled() ([]*model.SSOProvider, error) {
	var list []*model.SSOProvider
	err := s.db.Where("enabled = ?", true).
		Select("id, name, type, default_role").
		Order("id ASC").Find(&list).Error
	return list, err
}

// List 列出全部
func (s *Service) List() ([]*model.SSOProvider, error) {
	var list []*model.SSOProvider
	err := s.db.Order("id ASC").Find(&list).Error
	return list, err
}

func (s *Service) Get(id uint64) (*model.SSOProvider, error) {
	var p model.SSOProvider
	err := s.db.First(&p, id).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// Save 创建或更新
func (s *Service) Save(p *model.SSOProvider) error {
	if err := s.validate(p); err != nil {
		return err
	}
	if p.ID == 0 {
		return s.db.Create(p).Error
	}
	return s.db.Save(p).Error
}

func (s *Service) Delete(id uint64) error {
	return s.db.Delete(&model.SSOProvider{}, id).Error
}

func (s *Service) validate(p *model.SSOProvider) error {
	if p.Name == "" {
		return errors.New("名称不能为空")
	}
	switch p.Type {
	case model.SSOTypeLDAP:
		var c LDAPConfig
		if err := json.Unmarshal([]byte(p.Config), &c); err != nil {
			return fmt.Errorf("config 非合法 JSON: %w", err)
		}
		if c.URL == "" || c.BaseDN == "" {
			return errors.New("LDAP url/base_dn 不能为空")
		}
	case model.SSOTypeOIDC:
		var c OIDCConfig
		if err := json.Unmarshal([]byte(p.Config), &c); err != nil {
			return fmt.Errorf("config 非合法 JSON: %w", err)
		}
		if c.Issuer == "" || c.ClientID == "" || c.RedirectURL == "" {
			return errors.New("OIDC issuer/client_id/redirect_url 不能为空")
		}
	default:
		return fmt.Errorf("不支持的 SSO 类型: %s", p.Type)
	}
	if p.DefaultRole == "" {
		p.DefaultRole = model.RoleViewer
	}
	return nil
}

// LoginLDAP 给定 provider + 用户名密码完成 LDAP 校验，返回（或自动创建）本地用户
func (s *Service) LoginLDAP(ctx context.Context, providerID uint64, username, password string) (*model.User, error) {
	if password == "" {
		return nil, errors.New("密码不能为空")
	}
	p, err := s.Get(providerID)
	if err != nil || !p.Enabled || p.Type != model.SSOTypeLDAP {
		return nil, errors.New("LDAP 源不可用")
	}
	var cfg LDAPConfig
	if err := json.Unmarshal([]byte(p.Config), &cfg); err != nil {
		return nil, fmt.Errorf("LDAP 配置非法: %w", err)
	}

	info, err := ldapAuthenticate(ctx, &cfg, username, password)
	if err != nil {
		return nil, err
	}
	return s.upsertExternalUser(p, info.DN, info.Username, info.Email, info.DisplayName)
}

// PrepareOIDCRedirect 生成跳转 URL（带 state + nonce）
func (s *Service) PrepareOIDCRedirect(ctx context.Context, providerID uint64, frontRedirect string) (string, error) {
	p, err := s.Get(providerID)
	if err != nil || !p.Enabled || p.Type != model.SSOTypeOIDC {
		return "", errors.New("OIDC 源不可用")
	}
	var cfg OIDCConfig
	if err := json.Unmarshal([]byte(p.Config), &cfg); err != nil {
		return "", fmt.Errorf("OIDC 配置非法: %w", err)
	}
	state := randomState(24)
	nonce := randomState(24)
	s.mu.Lock()
	s.states[state] = &oidcState{
		ProviderID: providerID,
		Redirect:   frontRedirect,
		Nonce:      nonce,
		ExpiresAt:  time.Now().Add(10 * time.Minute),
	}
	s.mu.Unlock()
	return oidcAuthURL(ctx, &cfg, state, nonce)
}

// HandleOIDCCallback 处理 OIDC 回调，返回本地用户与前端跳转地址
func (s *Service) HandleOIDCCallback(ctx context.Context, state, code string) (*model.User, string, error) {
	s.mu.Lock()
	st, ok := s.states[state]
	if ok {
		delete(s.states, state)
	}
	s.mu.Unlock()
	if !ok {
		return nil, "", errors.New("state 不存在或已过期")
	}
	if time.Now().After(st.ExpiresAt) {
		return nil, "", errors.New("state 已过期")
	}
	p, err := s.Get(st.ProviderID)
	if err != nil || !p.Enabled || p.Type != model.SSOTypeOIDC {
		return nil, "", errors.New("OIDC provider 不可用")
	}
	var cfg OIDCConfig
	if err := json.Unmarshal([]byte(p.Config), &cfg); err != nil {
		return nil, "", err
	}
	info, err := oidcExchange(ctx, &cfg, code, st.Nonce)
	if err != nil {
		return nil, "", err
	}
	u, err := s.upsertExternalUser(p, info.Subject, info.Username, info.Email, info.DisplayName)
	if err != nil {
		return nil, "", err
	}
	return u, st.Redirect, nil
}

type externalUser struct {
	ExternalID  string
	Username    string
	Email       string
	DisplayName string
}

func (s *Service) upsertExternalUser(p *model.SSOProvider, externalID, username, email, displayName string) (*model.User, error) {
	if externalID == "" || username == "" {
		return nil, errors.New("外部账号缺少 username 或 id")
	}
	authSrc := p.Type
	var u model.User
	// 先按 provider + external_id 找
	err := s.db.Where("auth_source = ? AND sso_provider = ? AND external_id = ?",
		authSrc, p.ID, externalID).First(&u).Error
	if err == nil {
		// 更新昵称邮箱
		updates := map[string]interface{}{
			"last_login_at": time.Now(),
		}
		if displayName != "" && displayName != u.Nickname {
			updates["nickname"] = displayName
		}
		if email != "" && email != u.Email {
			updates["email"] = email
		}
		_ = s.db.Model(&u).Updates(updates).Error
		return &u, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	// 不存在则创建
	u = model.User{
		Username:    username,
		Nickname:    displayName,
		Email:       email,
		Role:        p.DefaultRole,
		Status:      model.UserStatusEnabled,
		AuthSource:  authSrc,
		ExternalID:  externalID,
		SSOProvider: p.ID,
		TenantID:    p.DefaultTenantID,
		Remark:      fmt.Sprintf("由 SSO %s 自动创建", p.Name),
	}
	if u.Nickname == "" {
		u.Nickname = username
	}
	if err := s.db.Create(&u).Error; err != nil {
		// 用户名冲突时附加 provider 后缀
		var existed model.User
		if e := s.db.Where("username = ?", username).First(&existed).Error; e == nil {
			u.Username = fmt.Sprintf("%s@%s", username, p.Name)
			if err := s.db.Create(&u).Error; err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}
	return &u, nil
}

func (s *Service) gcStates() {
	for {
		time.Sleep(time.Minute)
		s.mu.Lock()
		for k, v := range s.states {
			if time.Now().After(v.ExpiresAt) {
				delete(s.states, k)
			}
		}
		s.mu.Unlock()
	}
}

func randomState(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
