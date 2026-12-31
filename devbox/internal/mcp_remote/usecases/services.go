package usecases

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"os/signal"
	"syscall"

	config "github.com/landmaster135/devbox/internal/mcp_remote/config"
	"github.com/landmaster135/devbox/internal/mcp_remote/infrastructure/transport"
)

type Config = config.Config

type ProxyTransport interface {
	Start(context.Context) error
	Stop() error
	Wait() error
}

// ProxyService はMCPプロキシサービスを提供する
type ProxyService struct {
	logger         *log.Logger
	newTransport   func(*Config) ProxyTransport
	proxyTransport ProxyTransport
}

// NewProxyService は新しいProxyServiceを作成する
func NewProxyService() *ProxyService {
	return &ProxyService{
		logger: log.New(os.Stderr, "[mcp-remote] ", log.LstdFlags),
		newTransport: func(cfg *Config) ProxyTransport {
			return transport.NewProxyTransport(transport.Options{
				ServerURL:         cfg.ServerURL,
				Headers:           cfg.Headers,
				TransportStrategy: string(cfg.TransportStrategy),
			})
		},
	}
}

// RunProxy はプロキシを実行する
func (s *ProxyService) RunProxy(cfg *config.Config) error {
	if cfg.CallbackPort != 0 || (cfg.Host != "" && cfg.Host != "localhost") || cfg.AuthorizeResource != "" || cfg.StaticOAuthClientMetadata != nil || cfg.StaticOAuthClientInfo != nil {
		return fmt.Errorf("OAuth options are not supported")
	}
	s.logger.Printf("MCP Remote Proxy を開始します")
	s.logger.Printf("トランスポート戦略: %s", cfg.TransportStrategy)

	if cfg.Debug {
		s.logger.Printf("デバッグモードが有効です")
	}

	// URL検証
	if err := s.validateServerURL(cfg); err != nil {
		return fmt.Errorf("サーバーURL検証エラー: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// プロキシの初期化と実行
	if err := s.initializeProxy(ctx, cfg); err != nil {
		return fmt.Errorf("プロキシ初期化エラー: %v", err)
	}

	s.logger.Printf("プロキシが正常に開始されました。終了するにはCtrl+Cを押してください")

	done := make(chan error, 1)
	go func() { done <- s.proxyTransport.Wait() }()
	var runErr error
	select {
	case <-ctx.Done():
		s.logger.Printf("シャットダウンシグナルを受信しました")
	case runErr = <-done:
	}

	// クリーンアップ
	if err := s.cleanup(); err != nil {
		s.logger.Printf("クリーンアップ中にエラーが発生しました: %v", err)
	}

	s.logger.Printf("プロキシを正常に終了しました")
	return runErr
}

// validateServerURL はサーバーURLを検証する
func (s *ProxyService) validateServerURL(cfg *config.Config) error {
	u, err := url.Parse(cfg.ServerURL)
	if err != nil || u.Host == "" || u.User != nil {
		return fmt.Errorf("invalid server URL")
	}
	if u.Scheme == "https" {
		return nil
	}
	if u.Scheme != "http" {
		return fmt.Errorf("unsupported URL scheme")
	}
	ip := net.ParseIP(u.Hostname())
	if cfg.AllowHTTP || u.Hostname() == "localhost" || (ip != nil && ip.IsLoopback()) {
		return nil
	}
	return fmt.Errorf("HTTP requires --allow-http")
}

// initializeProxy はプロキシを初期化する
func (s *ProxyService) initializeProxy(ctx context.Context, cfg *Config) error {
	s.logger.Printf("プロキシを初期化中...")

	if s.newTransport == nil {
		return fmt.Errorf("プロキシトランスポートの生成関数が指定されていません")
	}
	s.proxyTransport = s.newTransport(cfg)
	if s.proxyTransport == nil {
		return fmt.Errorf("プロキシトランスポートが指定されていません")
	}

	// プロキシを開始
	if err := s.proxyTransport.Start(ctx); err != nil {
		return fmt.Errorf("プロキシトランスポートの開始に失敗しました: %v", err)
	}

	return nil
}

// cleanup はリソースのクリーンアップを行う
func (s *ProxyService) cleanup() error {
	s.logger.Printf("リソースをクリーンアップ中...")

	if s.proxyTransport != nil {
		if err := s.proxyTransport.Stop(); err != nil {
			return fmt.Errorf("プロキシトランスポートの停止に失敗しました: %v", err)
		}
	}

	return nil
}

// AuthService はOAuth認証サービスを提供する
type AuthService struct {
	logger *log.Logger
}

// NewAuthService は新しいAuthServiceを作成する
func NewAuthService() *AuthService {
	return &AuthService{
		logger: log.New(os.Stderr, "[auth] ", log.LstdFlags),
	}
}

// InitializeAuth はOAuth認証を初期化する
func (s *AuthService) InitializeAuth(cfg *config.Config) error {
	// TODO: OAuth認証初期化の実装
	s.logger.Printf("OAuth認証を初期化中...")
	return nil
}

// TransportService はトランスポート管理サービスを提供する
type TransportService struct {
	logger *log.Logger
}

// NewTransportService は新しいTransportServiceを作成する
func NewTransportService() *TransportService {
	return &TransportService{
		logger: log.New(os.Stderr, "[transport] ", log.LstdFlags),
	}
}

// CreateTransport はトランスポートを作成する
func (s *TransportService) CreateTransport(cfg *config.Config) error {
	// TODO: トランスポート作成の実装
	s.logger.Printf("トランスポートを作成中: %s", cfg.TransportStrategy)
	return nil
}
