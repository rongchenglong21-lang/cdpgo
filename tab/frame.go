package tab

import (
	"encoding/json"
	"fmt"
	"strings"
)

// FrameInfo 来自 Page.getFrameTree 的帧描述。
type FrameInfo struct {
	ID       string
	URL      string
	Name     string
	ParentID string
}

type frameTreeNode struct {
	Frame struct {
		ID       string `json:"id"`
		ParentID string `json:"parentId"`
		URL      string `json:"url"`
		Name     string `json:"name"`
	} `json:"frame"`
	ChildFrames []frameTreeNode `json:"childFrames"`
}

// GetFrameTree 返回当前 Target 文档树中所有帧（含同站跨域 iframe）。
func GetFrameTree(t *CdpTab) ([]FrameInfo, error) {
	if _, err := t.Call("Page.enable", nil); err != nil {
		return nil, fmt.Errorf("Page.enable: %w", err)
	}
	result, err := t.Call("Page.getFrameTree", nil)
	if err != nil {
		return nil, fmt.Errorf("Page.getFrameTree: %w", err)
	}
	var out struct {
		FrameTree frameTreeNode `json:"frameTree"`
	}
	if err := json.Unmarshal(result, &out); err != nil {
		return nil, err
	}
	var list []FrameInfo
	var walk func(frameTreeNode)
	walk = func(n frameTreeNode) {
		list = append(list, FrameInfo{
			ID:       n.Frame.ID,
			URL:      n.Frame.URL,
			Name:     n.Frame.Name,
			ParentID: n.Frame.ParentID,
		})
		for _, c := range n.ChildFrames {
			walk(c)
		}
	}
	walk(out.FrameTree)
	return list, nil
}

// FindFrame 在帧树中找 URL 同时包含所有 parts 的帧。
func FindFrame(t *CdpTab, parts ...string) (FrameInfo, bool, error) {
	frames, err := GetFrameTree(t)
	if err != nil {
		return FrameInfo{}, false, err
	}
	for _, f := range frames {
		if len(parts) == 0 {
			continue
		}
		ok := true
		for _, p := range parts {
			if !strings.Contains(f.URL, p) {
				ok = false
				break
			}
		}
		if ok {
			return f, true, nil
		}
	}
	return FrameInfo{}, false, nil
}

// FindFrameAny 帧 URL 包含 parts 中任意一个（用于 hs 探测）。
func FindFrameAny(t *CdpTab, parts ...string) (FrameInfo, bool, error) {
	frames, err := GetFrameTree(t)
	if err != nil {
		return FrameInfo{}, false, err
	}
	for _, f := range frames {
		for _, p := range parts {
			if p != "" && strings.Contains(f.URL, p) {
				return f, true, nil
			}
		}
	}
	return FrameInfo{}, false, nil
}

// CreateIsolatedWorld 在指定 frame 创建隔离世界并返回 executionContextId。
// grantUniveralAccess 为 Chromium CDP 历史拼写。
func CreateIsolatedWorld(t *CdpTab, frameID, worldName string) (int, error) {
	if worldName == "" {
		worldName = "qly_frame"
	}
	result, err := t.Call("Page.createIsolatedWorld", map[string]any{
		"frameId":             frameID,
		"worldName":           worldName,
		"grantUniveralAccess": true,
	})
	if err != nil {
		result, err = t.Call("Page.createIsolatedWorld", map[string]any{
			"frameId":   frameID,
			"worldName": worldName,
		})
	}
	if err != nil {
		return 0, fmt.Errorf("Page.createIsolatedWorld: %w", err)
	}
	var out struct {
		ExecutionContextID int `json:"executionContextId"`
	}
	if err := json.Unmarshal(result, &out); err != nil {
		return 0, err
	}
	if out.ExecutionContextID == 0 {
		return 0, fmt.Errorf("Page.createIsolatedWorld: empty executionContextId")
	}
	return out.ExecutionContextID, nil
}

// FrameOwnerOrigin 拥有该 frame 的 iframe 元素在页面视口中的左上角。
func FrameOwnerOrigin(t *CdpTab, frameID string) (x, y float64, err error) {
	if _, err := t.Call("DOM.enable", nil); err != nil {
		return 0, 0, err
	}
	result, err := t.Call("DOM.getFrameOwner", map[string]any{"frameId": frameID})
	if err != nil {
		return 0, 0, fmt.Errorf("DOM.getFrameOwner: %w", err)
	}
	var owner struct {
		BackendNodeID int `json:"backendNodeId"`
	}
	if err := json.Unmarshal(result, &owner); err != nil {
		return 0, 0, err
	}
	boxRaw, err := t.Call("DOM.getBoxModel", map[string]any{"backendNodeId": owner.BackendNodeID})
	if err != nil {
		return 0, 0, fmt.Errorf("DOM.getBoxModel: %w", err)
	}
	var box struct {
		Model struct {
			Content []float64 `json:"content"`
		} `json:"model"`
	}
	if err := json.Unmarshal(boxRaw, &box); err != nil {
		return 0, 0, err
	}
	if len(box.Model.Content) < 2 {
		return 0, 0, fmt.Errorf("DOM.getBoxModel: empty content quad")
	}
	return box.Model.Content[0], box.Model.Content[1], nil
}

// DumpFrames 调试用短摘要。
func DumpFrames(t *CdpTab) string {
	frames, err := GetFrameTree(t)
	if err != nil {
		return err.Error()
	}
	parts := make([]string, 0, len(frames))
	for _, f := range frames {
		id := f.ID
		if len(id) > 8 {
			id = id[:8]
		}
		parts = append(parts, fmt.Sprintf("%s|%s", id, f.URL))
	}
	if len(parts) == 0 {
		return "(none)"
	}
	return strings.Join(parts, "; ")
}
