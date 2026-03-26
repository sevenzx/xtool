// xgv: Xtool Global Var

package xgv

import (
	"crypto/tls"

	"github.com/cloudwego/hertz/pkg/app/client"
	"github.com/cloudwego/hertz/pkg/app/client/retry"
	"github.com/cloudwego/hertz/pkg/network/standard"
)

const maxAttemptTimes = 3 // Hertz Client重试次数

// 全局变量
var (
	HttpClient  *client.Client // HTTP请求客户端
	HttpsClient *client.Client // HTTPS请求客户端
)

// InitXtoolGlobalVar 初始化xtool的全局变量
func InitXtoolGlobalVar() {
	initHertzClient()
}

// initHertzClient 初始化Hertz Client
func initHertzClient() {
	// HTTP Client
	HttpClient, _ = client.NewClient(
		client.WithRetryConfig(retry.WithMaxAttemptTimes(maxAttemptTimes)),
	)

	// HTTPS Client
	tlsCfg := &tls.Config{InsecureSkipVerify: true}
	HttpsClient, _ = client.NewClient(
		client.WithTLSConfig(tlsCfg),
		client.WithDialer(standard.NewDialer()),
		client.WithRetryConfig(retry.WithMaxAttemptTimes(maxAttemptTimes)),
	)
}
