package ticket

import (
	"errors"
	"net/http"
	"strings"
)

// BizError 带 HTTP 状态码的业务错误，Controller 据此返回 400/403/409。
type BizError struct {
	Code int
	Msg  string
}

func (e *BizError) Error() string {
	return e.Msg
}

func badRequest(msg string) error {
	return &BizError{Code: http.StatusBadRequest, Msg: msg}
}

func forbidden(msg string) error {
	return &BizError{Code: http.StatusForbidden, Msg: msg}
}

func conflict(msg string) error {
	return &BizError{Code: http.StatusConflict, Msg: msg}
}

// ErrTicketStateChanged 乐观锁（条件 UPDATE）未命中：工单已被处理或状态变化。
var ErrTicketStateChanged = &BizError{Code: http.StatusConflict, Msg: "工单已被处理或状态已变化，请刷新"}

// ErrDuplicateAction 幂等键冲突：同一动作已被处理（重复点击/并发请求）。
var ErrDuplicateAction = &BizError{Code: http.StatusConflict, Msg: "该操作已处理，请刷新"}

// StatusOf 把服务层错误映射为 HTTP 状态码与中文提示；未识别错误按 500 返回。
func StatusOf(err error) (int, string) {
	var bizErr *BizError
	if errors.As(err, &bizErr) {
		return bizErr.Code, bizErr.Msg
	}
	if isDuplicateKey(err) {
		return ErrDuplicateAction.Code, ErrDuplicateAction.Msg
	}
	return http.StatusInternalServerError, err.Error()
}

// isDuplicateKey 判断是否为唯一约束冲突（MySQL / PostgreSQL 兼容）。
func isDuplicateKey(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate entry") ||
		strings.Contains(msg, "duplicate key") ||
		strings.Contains(msg, "unique constraint") ||
		strings.Contains(msg, "23505") ||
		strings.Contains(msg, "1062")
}
