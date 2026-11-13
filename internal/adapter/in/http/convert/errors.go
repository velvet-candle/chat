package convert

import "top1logic/api/chat/oapigen/server"

// MsgInternal: không lộ chi tiết lỗi ra ngoài, chi tiết nằm trong log.
const MsgInternal = "internal error"

func Error(msg string) server.Error { return server.Error{Error: msg} }

func ErrorResponse(msg string) server.ErrorJSONResponse { return server.ErrorJSONResponse{Error: msg} }
