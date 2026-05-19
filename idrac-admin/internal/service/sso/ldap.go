package sso

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"

	"github.com/go-ldap/ldap/v3"
)

type ldapInfo struct {
	DN          string
	Username    string
	Email       string
	DisplayName string
}

func ldapAuthenticate(_ context.Context, cfg *LDAPConfig, username, password string) (*ldapInfo, error) {
	conn, err := ldap.DialURL(cfg.URL, ldap.DialWithTLSConfig(&tls.Config{
		InsecureSkipVerify: cfg.InsecureSkipTLS,
	}))
	if err != nil {
		return nil, fmt.Errorf("连接 LDAP 失败: %w", err)
	}
	defer conn.Close()

	if cfg.StartTLS {
		if err := conn.StartTLS(&tls.Config{InsecureSkipVerify: cfg.InsecureSkipTLS}); err != nil {
			return nil, fmt.Errorf("StartTLS 失败: %w", err)
		}
	}

	if cfg.BindDN != "" {
		if err := conn.Bind(cfg.BindDN, cfg.BindPassword); err != nil {
			return nil, fmt.Errorf("服务账号绑定失败: %w", err)
		}
	}

	attrUser := cfg.AttrUsername
	if attrUser == "" {
		attrUser = "uid"
	}
	attrEmail := cfg.AttrEmail
	if attrEmail == "" {
		attrEmail = "mail"
	}
	attrName := cfg.AttrDisplayName
	if attrName == "" {
		attrName = "displayName"
	}

	filter := cfg.UserFilter
	if filter == "" {
		filter = fmt.Sprintf("(%s=%%s)", attrUser)
	}
	filter = fmt.Sprintf(filter, ldap.EscapeFilter(username))

	sr := ldap.NewSearchRequest(
		cfg.BaseDN,
		ldap.ScopeWholeSubtree, ldap.NeverDerefAliases,
		2, 10, false,
		filter,
		[]string{attrUser, attrEmail, attrName, "cn"},
		nil,
	)
	resp, err := conn.Search(sr)
	if err != nil {
		return nil, fmt.Errorf("LDAP 搜索失败: %w", err)
	}
	if len(resp.Entries) == 0 {
		return nil, errors.New("用户不存在")
	}
	if len(resp.Entries) > 1 {
		return nil, errors.New("用户匹配多条记录")
	}
	entry := resp.Entries[0]

	// 用用户 DN 重新绑定校验密码
	if err := conn.Bind(entry.DN, password); err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	info := &ldapInfo{
		DN:          entry.DN,
		Username:    entry.GetAttributeValue(attrUser),
		Email:       entry.GetAttributeValue(attrEmail),
		DisplayName: entry.GetAttributeValue(attrName),
	}
	if info.Username == "" {
		info.Username = username
	}
	if info.DisplayName == "" {
		info.DisplayName = entry.GetAttributeValue("cn")
	}
	return info, nil
}
