package logs

import "go.uber.org/zap"

func New() (*zap.Logger, error) {
	config := zap.NewProductionConfig()
	config.Encoding = "json"
	return config.Build()
}
