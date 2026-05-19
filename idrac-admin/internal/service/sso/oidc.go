package sso

import (
	"context"
	"errors"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type oidcInfo struct {
	Subject     string
	Username    string
	Email       string
	DisplayName string
}

func defaultScopes(s []string) []string {
	if len(s) > 0 {
		return s
	}
	return []string{oidc.ScopeOpenID, "profile", "email"}
}

func oidcAuthURL(ctx context.Context, cfg *OIDCConfig, state, nonce string) (string, error) {
	provider, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		return "", fmt.Errorf("加载 OIDC provider 失败: %w", err)
	}
	conf := &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURL,
		Endpoint:     provider.Endpoint(),
		Scopes:       defaultScopes(cfg.Scopes),
	}
	return conf.AuthCodeURL(state, oidc.Nonce(nonce)), nil
}

func oidcExchange(ctx context.Context, cfg *OIDCConfig, code, nonce string) (*oidcInfo, error) {
	provider, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("加载 OIDC provider 失败: %w", err)
	}
	conf := &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURL,
		Endpoint:     provider.Endpoint(),
		Scopes:       defaultScopes(cfg.Scopes),
	}
	tok, err := conf.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("交换 token 失败: %w", err)
	}
	rawID, ok := tok.Extra("id_token").(string)
	if !ok || rawID == "" {
		return nil, errors.New("响应中没有 id_token")
	}
	verifier := provider.Verifier(&oidc.Config{ClientID: cfg.ClientID})
	idTok, err := verifier.Verify(ctx, rawID)
	if err != nil {
		return nil, fmt.Errorf("校验 id_token 失败: %w", err)
	}
	if nonce != "" && idTok.Nonce != nonce {
		return nil, errors.New("nonce 不匹配")
	}
	var claims map[string]interface{}
	if err := idTok.Claims(&claims); err != nil {
		return nil, err
	}
	getStr := func(k, fb string) string {
		if v, ok := claims[k].(string); ok && v != "" {
			return v
		}
		if fb != "" {
			if v, ok := claims[fb].(string); ok && v != "" {
				return v
			}
		}
		return ""
	}
	uClaim := cfg.ClaimUser
	if uClaim == "" {
		uClaim = "preferred_username"
	}
	eClaim := cfg.ClaimEmail
	if eClaim == "" {
		eClaim = "email"
	}
	nClaim := cfg.ClaimName
	if nClaim == "" {
		nClaim = "name"
	}
	info := &oidcInfo{
		Subject:     idTok.Subject,
		Username:    getStr(uClaim, "sub"),
		Email:       getStr(eClaim, ""),
		DisplayName: getStr(nClaim, uClaim),
	}
	return info, nil
}
