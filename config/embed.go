// Package config: file cấu hình nhúng vào binary (không phải cấu hình env, xem internal/platform/config).
package config

import _ "embed"

//go:embed models.yaml
var ModelsYAML []byte
