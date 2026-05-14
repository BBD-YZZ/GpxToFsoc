package utils

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
)

// Error 错误接口
type Error interface {
	error
	Code() int
	Message() string
}

// CustomError 自定义错误
type CustomError struct {
	code    int
	message string
	stack   string
}

// NewError 创建新的错误
func NewError(code int, message string) *CustomError {
	return &CustomError{
		code:    code,
		message: message,
		stack:   getStackTrace(),
	}
}

// Error 实现error接口
func (e *CustomError) Error() string {
	return fmt.Sprintf("[%d] %s", e.code, e.message)
}

// Code 获取错误码
func (e *CustomError) Code() int {
	return e.code
}

// Message 获取错误消息
func (e *CustomError) Message() string {
	return e.message
}

// Stack 获取堆栈信息
func (e *CustomError) Stack() string {
	return e.stack
}

// Wrap 包装错误
func Wrap(err error, message string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", message, err)
}

// Wrapf 包装错误并格式化消息
func Wrapf(err error, format string, args ...interface{}) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), err)
}

// Is 检查错误是否匹配
func Is(err, target error) bool {
	return errors.Is(err, target)
}

// As 查找错误链中匹配的错误
func As(err error, target interface{}) bool {
	return errors.As(err, target)
}

// getStackTrace 获取堆栈信息
func getStackTrace() string {
	buf := make([]byte, 4096)
	n := runtime.Stack(buf, false)
	return string(buf[:n])
}

// JoinErrors 连接多个错误
func JoinErrors(errs []error) error {
	if len(errs) == 0 {
		return nil
	}
	
	var messages []string
	for _, err := range errs {
		if err != nil {
			messages = append(messages, err.Error())
		}
	}
	
	if len(messages) == 0 {
		return nil
	}
	
	return fmt.Errorf("multiple errors: %s", strings.Join(messages, "; "))
}
