package js

import (
	"encoding/json"
	"fmt"

	"github.com/rongchenglong21-lang/cdpgo/tab"
)

// Eval executes a JavaScript expression and returns the result as raw JSON.
// 若 t 绑定了 ExecutionContextID（同站 iframe 隔离世界），则在该上下文求值。
func Eval(t *tab.CdpTab, expression string) (json.RawMessage, error) {
	params := map[string]any{
		"expression":    expression,
		"returnByValue": true,
	}
	if id := t.ExecutionContextID(); id != 0 {
		params["contextId"] = id
	}
	result, err := t.Call("Runtime.evaluate", params)
	if err != nil {
		return nil, err
	}

	var evalResult struct {
		Result struct {
			Type  string          `json:"type"`
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		ExceptionDetails *exceptionDetails `json:"exceptionDetails,omitempty"`
	}
	if err := json.Unmarshal(result, &evalResult); err != nil {
		return nil, err
	}

	if evalResult.ExceptionDetails != nil {
		return nil, fmt.Errorf("js error: %s", evalResult.ExceptionDetails.message())
	}

	if evalResult.Result.Type == "undefined" || len(evalResult.Result.Value) == 0 {
		return json.RawMessage("null"), nil
	}

	return evalResult.Result.Value, nil
}

// EvalAs executes a JavaScript expression and unmarshals the result into type T.
func EvalAs[T any](t *tab.CdpTab, expression string) (T, error) {
	var zero T
	raw, err := Eval(t, expression)
	if err != nil {
		return zero, err
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return zero, err
	}
	return v, nil
}

// EvalAsync executes an async JavaScript expression (wraps with await).
func EvalAsync(t *tab.CdpTab, expression string) (json.RawMessage, error) {
	params := map[string]any{
		"expression":    expression,
		"returnByValue": true,
		"awaitPromise":  true,
	}
	if id := t.ExecutionContextID(); id != 0 {
		params["contextId"] = id
	}
	result, err := t.Call("Runtime.evaluate", params)
	if err != nil {
		return nil, err
	}

	var evalResult struct {
		Result struct {
			Type  string          `json:"type"`
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		ExceptionDetails *exceptionDetails `json:"exceptionDetails,omitempty"`
	}
	if err := json.Unmarshal(result, &evalResult); err != nil {
		return nil, err
	}

	if evalResult.ExceptionDetails != nil {
		return nil, fmt.Errorf("js error: %s", evalResult.ExceptionDetails.message())
	}

	if evalResult.Result.Type == "undefined" || len(evalResult.Result.Value) == 0 {
		return json.RawMessage("null"), nil
	}

	return evalResult.Result.Value, nil
}

type exceptionDetails struct {
	Text      string `json:"text"`
	Exception struct {
		Description string `json:"description"`
	} `json:"exception"`
}

func (e *exceptionDetails) message() string {
	if e.Exception.Description != "" {
		return e.Exception.Description
	}
	return e.Text
}
