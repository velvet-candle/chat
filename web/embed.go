// Package web: UI tạm để thử chat, nhúng vào binary và phục vụ ở GET /.
package web

import _ "embed"

//go:embed index.html
var Index []byte
